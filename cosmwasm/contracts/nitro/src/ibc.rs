use cosmwasm_std::{
    entry_point, DepsMut, Env, Event, Ibc3ChannelOpenResponse, IbcBasicResponse, IbcChannelCloseMsg, IbcChannelConnectMsg, IbcChannelOpenMsg, IbcPacketReceiveMsg,
    IbcChannelOpenResponse, IbcOrder, IbcPacketAckMsg, IbcPacketTimeoutMsg, IbcReceiveResponse, Never, Response, StdError, StdResult, Coin, BankMsg,
};

use ibc_tracking::IbcTrackingError;
use crate::state::{load_and_remove_awaiting_ibc_transfer, load_awaiting_ibc_transfer, remove_awaiting_ibc_transfer};

pub const IBC_APP_VERSION: &str = "router-ibc-v1";


#[entry_point]
/// enforces ordering and versioing constraints
pub fn ibc_channel_open(
    _deps: DepsMut,
    _env: Env,
    msg: IbcChannelOpenMsg,
) -> StdResult<IbcChannelOpenResponse> {
    let channel: &cosmwasm_std::IbcChannel = msg.channel();

    if channel.order != IbcOrder::Ordered {
        return Err(StdError::generic_err("Only supports ordered channels"));
    }

    // In ibcv3 we don't check the version string passed in the message
    // and only check the counterparty version.
    if let Some(counter_version) = msg.counterparty_version() {
        if counter_version != IBC_APP_VERSION {
            return Err(StdError::generic_err(format!(
                "Counterparty version must be `{}`",
                IBC_APP_VERSION
            )));
        }
    }

    // We return the version we need (which could be different than the counterparty version)
    Ok(Some(Ibc3ChannelOpenResponse {
        version: IBC_APP_VERSION.to_string(),
    }))
}

#[entry_point]
pub fn ibc_channel_connect(
    _deps: DepsMut,
    _env: Env,
    _msg: IbcChannelConnectMsg,
) -> StdResult<IbcBasicResponse> {
    let response = IbcBasicResponse::new()
        .add_attribute("action", "ibc_connect");

    Ok(response)
}

#[entry_point]
pub fn ibc_channel_close(
    _deps: DepsMut,
    _env: Env,
    msg: IbcChannelCloseMsg,
) -> StdResult<IbcBasicResponse> {
    let channel = msg.channel();

    let channel_id = channel.endpoint.channel_id.as_str();
    let response = IbcBasicResponse::new()
        .add_attribute("action", "ibc_close")
        .add_attribute("channel_id", channel_id);

    Ok(response)
}

#[entry_point]
pub fn ibc_packet_receive(
    _deps: DepsMut,
    _env: Env,
    _msg: IbcPacketReceiveMsg,
) -> Result<IbcReceiveResponse, Never> {
    Ok(IbcReceiveResponse::new())
}

#[entry_point]
pub fn ibc_packet_ack(
    _deps: DepsMut,
    _env: Env,
    _msg: IbcPacketAckMsg,
) -> StdResult<IbcBasicResponse> {
    let response = IbcBasicResponse::new().add_attribute("action", "ibc_packet_ack");
    Ok(response)
}

#[entry_point]
pub fn ibc_packet_timeout(
    _deps: DepsMut,
    _env: Env,
    _msg: IbcPacketTimeoutMsg,
) -> StdResult<IbcBasicResponse> {
    let response = IbcBasicResponse::new()
        .add_attribute("action", "ibc_packet_timeout");

    Ok(response)
}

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
