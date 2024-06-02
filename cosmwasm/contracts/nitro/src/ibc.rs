use cosmwasm_std::{
    DepsMut, Env, Event, Response, Coin, BankMsg,
};

use ibc_tracking::IbcTrackingError;
use crate::state::{load_and_remove_awaiting_ibc_transfer, load_awaiting_ibc_transfer, remove_awaiting_ibc_transfer};

pub const IBC_APP_VERSION: &str = "router-ibc-v1";

pub fn receive_ack(
    deps: DepsMut,
    _env: Env,
    source_channel: String,
    sequence: u64,
    success: bool,
) -> Result<Response, IbcTrackingError> {
    let ibc_transfer_state = load_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;
    if success {
        // need to load awaiting transfer in order to remove it
        remove_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;
        return Ok(Response::new());
    }

    // if the packet was for transferring funds to other chains, we should refund this
    if ibc_transfer_state.packet.is_none() {
        send_funds_to_fallback_address(deps, source_channel.clone(), sequence)?;
    }

    return Ok(Response::new()
        .add_event(Event::new("Failed IBC requests")
        .add_attribute("channel", source_channel)
        .add_attribute("sequence", sequence.to_string())
    ));
}

pub fn receive_timeout(
    deps: DepsMut,
    _env: Env,
    source_channel: String,
    sequence: u64,
) -> Result<Response, IbcTrackingError> {
    let ibc_transfer_state = load_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;

    // if the packet was for transferring funds to other chains, we should refund this
    if ibc_transfer_state.packet.is_none() {
        send_funds_to_fallback_address(deps, source_channel.clone(), sequence)?;
    }

    return Ok(Response::new()
        .add_event(Event::new("Failed IBC requests")
        .add_attribute("channel", source_channel)
        .add_attribute("sequence", sequence.to_string())
    ));
}

fn send_funds_to_fallback_address(
    deps: DepsMut,
    source_channel: String,
    sequence: u64,
) -> Result<Response, IbcTrackingError> {
    let ibc_transfer_info = load_and_remove_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;

    Ok(Response::new().add_message(BankMsg::Send {
        to_address: ibc_transfer_info.local_fallback_address,
        amount: vec![Coin {
            denom: ibc_transfer_info.denom,
            amount: ibc_transfer_info.amount,
        }],
    }))
}
