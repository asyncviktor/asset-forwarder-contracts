use cosmwasm_std::{
    DepsMut, Env, Event, Response, Coin, BankMsg, SubMsg, Storage, Uint128,
};

use ibc_tracking::{
    IbcTrackingError,
    msg::MsgTransfer
};
use asset_forwarder_package::asset_nitro::EventPacket;
use crate::state::{load_awaiting_ibc_transfer, remove_awaiting_ibc_transfer, 
    store_ibc_transfer_reply_state, IbcTransferState, PAID_INFO,
    PACKET_STATUS, PacketInfo, PacketStatus, CONFIG};
use crate::reply::MsgReplyId;
use crate::contract::{TRANSFER_PORT, ROUTER_PREFIX};
use crate::queries::get_channel;
use crate::execution::include_callback_inside_memo;

pub fn receive_ack(
    deps: DepsMut,
    env: Env,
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
        return apply_fallback_logic(deps.storage, *event_nonce, &source_channel, sequence, ibc_transfer_state.local_fallback_address, ibc_transfer_state.denom, ibc_transfer_state.amount, false, ibc_transfer_state.is_event_packet)
    }

    if !ibc_transfer_state.is_event_packet {
        if let EventPacket::FundPaidEventPacket {
            src_chain_id,
            message_hash,
            forwarder,
            forwarder_router_address,
            event_nonce,
            ..
        } = ibc_transfer_state.packet.clone() {
            let message_hash_hex_str = hex::encode(message_hash);
            let paid_info = PAID_INFO.load(deps.storage, &message_hash_hex_str)?;

            let channel = get_channel(deps.as_ref(), ROUTER_PREFIX.to_string())?;
            let config = CONFIG.load(deps.storage)?;
            let receiver = config.voyager_module_account;
            let memo = include_callback_inside_memo(&ibc_transfer_state.packet, &env, true).unwrap();

            let ibc_transfer = MsgTransfer {
                source_port: TRANSFER_PORT.to_owned(),
                source_channel: channel.clone(),
                token: Some(Coin { denom: paid_info.denom.clone(), amount: paid_info.incentive}.into()),
                sender: env.contract.address.to_string(),
                receiver,
                timeout_height: None,
                timeout_timestamp: Some(env.block.time.plus_seconds(config.packet_lifetime).nanos()),
                memo,
            };
        
            store_ibc_transfer_reply_state(
                deps.storage,
                &IbcTransferState {
                    packet: ibc_transfer_state.packet,
                    channel,
                    denom: paid_info.denom,
                    amount: paid_info.incentive,
                    local_fallback_address: forwarder.clone(),
                    is_event_packet: true,
                },
            )?;

            PACKET_STATUS.save(deps.storage, event_nonce, &PacketInfo{
                status: PacketStatus::Pending,
                channel: None,
                sequence: None,
            })?;

            PAID_INFO.remove(deps.storage, &message_hash_hex_str);

            let msg = SubMsg::reply_on_success(ibc_transfer, MsgReplyId::IbcTransfer.repr());
            remove_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;

            return Ok(Response::new()
                .add_submessage(msg)
                .add_event(
                    Event::new("FundsPaid")
                        .add_attribute("message_hash", &message_hash_hex_str)
                        .add_attribute("forwarder_router_address", forwarder_router_address)
                        .add_attribute("forwarder", forwarder)
                        .add_attribute("nonce", event_nonce.to_string())
                        .add_attribute("deposit_id", paid_info.deposit_id.to_string())
                        .add_attribute("src_chain_id", src_chain_id)
                        .add_attribute("dest_token", paid_info.dest_token)      
                        .add_attribute("dest_amount", paid_info.dest_amount)
                        .add_attribute("recipient_address", paid_info.recipient)
                ));
        } else {
            return Err(IbcTrackingError::FailedIBCTransfer { msg: "invalid packet".to_string() });
        }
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

    apply_fallback_logic(deps.storage, *event_nonce, &source_channel, sequence, ibc_transfer_state.local_fallback_address, ibc_transfer_state.denom, ibc_transfer_state.amount, true, ibc_transfer_state.is_event_packet)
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
    is_event_packet: bool,
) -> Result<Response, IbcTrackingError> {
    let msg = BankMsg::Send {
        to_address: local_fallback_address,
        amount: vec![Coin {
            denom,
            amount,
        }],
    };

    if !is_event_packet {
        remove_awaiting_ibc_transfer(storage, source_channel, sequence)?;
    } else {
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
    }

    Ok(Response::new()
        .add_submessage(SubMsg::new(msg))
        .add_event(
            Event::new("IBCTransferFailed")
                .add_attribute("channel", source_channel)
                .add_attribute("sequence", sequence.to_string())
                .add_attribute("nonce", event_nonce.to_string())
        ))
}