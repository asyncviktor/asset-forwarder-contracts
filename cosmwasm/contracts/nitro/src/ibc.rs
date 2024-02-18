use cosmwasm_std::{
    entry_point, DepsMut, Env, Event, Ibc3ChannelOpenResponse, IbcBasicResponse, IbcChannelCloseMsg, IbcChannelConnectMsg, IbcChannelOpenMsg, IbcPacketReceiveMsg,
    IbcChannelOpenResponse, IbcOrder, IbcPacketAckMsg, IbcPacketTimeoutMsg, IbcReceiveResponse, Never, Response, StdError, StdResult,
};

use ibc_tracking::IbcTrackingError;
use crate::state::load_and_remove_awaiting_ibc_transfer;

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
    if success {
        // need to load awaiting transfer in order to remove it
        let _ = load_and_remove_awaiting_ibc_transfer(deps.storage, &source_channel, sequence)?;
        return Ok(Response::new());
    }

    return Ok(Response::new()
        .add_event(Event::new("Failed IBC requests")
        .add_attribute("channel", source_channel)
        .add_attribute("sequence", sequence.to_string())
    ));
}

pub fn receive_timeout(
    _deps: DepsMut,
    _env: Env,
    source_channel: String,
    sequence: u64,
) -> Result<Response, IbcTrackingError> {
    return Ok(Response::new()
        .add_event(Event::new("Failed IBC requests")
        .add_attribute("channel", source_channel)
        .add_attribute("sequence", sequence.to_string())
    ));
}
