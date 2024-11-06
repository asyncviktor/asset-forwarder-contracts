use cosmwasm_std::{
    DepsMut, Env, Event, Response, Coin, BankMsg, SubMsg, Storage, Uint128,
};

use ibc_tracking::{
    IbcTrackingError,
};
use asset_forwarder_package::asset_nitro::EventPacket;
use crate::state::{load_awaiting_ibc_transfer, remove_awaiting_ibc_transfer, 
    PACKET_STATUS, PacketInfo, PacketStatus};

pub fn receive_ack(
    deps: DepsMut,
    _env: Env,
    source_channel: String,
    sequence: u64,
    success: bool,
) -> Result<Response, IbcTrackingError> {
    let ibc_transfer_state = load_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;

    let event_nonce = match &ibc_transfer_state.packet {
        EventPacket::FundPaidEventPacket {
            event_nonce,
            ..
        } | EventPacket::DepositInfoUpdateEventPacket {
            event_nonce,
            ..
        } => event_nonce,
        EventPacket::FundDepositEventPacket {
            deposit_id,
            ..
        } => deposit_id
    };

    if !success {
        return apply_fallback_logic(deps.storage, *event_nonce, &source_channel, sequence, ibc_transfer_state.local_fallback_address, ibc_transfer_state.denom, ibc_transfer_state.amount, false)
    }

    PACKET_STATUS.remove(deps.storage, *event_nonce);
    remove_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;

    Ok(Response::new()
        .add_event(
            Event::new("IBC transfer success")))
}

pub fn receive_timeout(
    deps: DepsMut,
    _env: Env,
    source_channel: String,
    sequence: u64,
) -> Result<Response, IbcTrackingError> {
    let ibc_transfer_state = load_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;

    let event_nonce = match &ibc_transfer_state.packet {
        EventPacket::FundPaidEventPacket {
            event_nonce,
            ..
        } | EventPacket::DepositInfoUpdateEventPacket {
            event_nonce,
            ..
        } => event_nonce,
        EventPacket::FundDepositEventPacket {
            deposit_id,
            ..
        } => deposit_id
    };

    apply_fallback_logic(deps.storage, *event_nonce, &source_channel, sequence, ibc_transfer_state.local_fallback_address, ibc_transfer_state.denom, ibc_transfer_state.amount, true)
}

#[allow(clippy::too_many_arguments)]
fn apply_fallback_logic(
    storage: &mut dyn Storage,
    event_nonce: u64,
    source_channel: &String,
    sequence: u64,
    local_fallback_address: String,
    denom: String,
    amount: Uint128,
    is_expired: bool,
) -> Result<Response, IbcTrackingError> {
    let msg = BankMsg::Send {
        to_address: local_fallback_address,
        amount: vec![Coin {
            denom,
            amount,
        }],
    };

    let status = if is_expired {
        PacketStatus::Expired
    } else {
        PacketStatus::AckFailed
    };

    PACKET_STATUS.save(storage, event_nonce, &PacketInfo{
        status,
        channel: Some(source_channel.clone()),
        sequence: Some(sequence),
    })?;

    Ok(Response::new()
        .add_submessage(SubMsg::new(msg))
        .add_event(
            Event::new("IBCTransferFailed")
                .add_attribute("channel", source_channel)
                .add_attribute("sequence", sequence.to_string())
                .add_attribute("nonce", event_nonce.to_string())
        ))
}