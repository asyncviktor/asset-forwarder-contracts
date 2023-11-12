use cosmwasm_std::{
    entry_point, DepsMut, Env, Ibc3ChannelOpenResponse, IbcBasicResponse, IbcChannelCloseMsg,
    IbcChannelConnectMsg, IbcChannelOpenMsg, IbcChannelOpenResponse, IbcOrder, IbcPacketAckMsg,
    IbcPacketReceiveMsg, IbcPacketTimeoutMsg, IbcReceiveResponse, Never, StdError, StdResult,
};

use crate::state::{
    ALLOWED_COUNTERPARTY_ENDPOINT, CHANNEL_ID, CHANNEL_INFO,
};

pub const IBC_APP_VERSION: &str = "router-ibc-v1";

#[entry_point]
/// enforces ordering and versioing constraints
pub fn ibc_channel_open(
    deps: DepsMut,
    _env: Env,
    msg: IbcChannelOpenMsg,
) -> StdResult<IbcChannelOpenResponse> {
    let channel: &cosmwasm_std::IbcChannel = msg.channel();

    CHANNEL_INFO.save(deps.storage, &channel.counterparty_endpoint)?;

    if channel.order != IbcOrder::Unordered {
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
    deps: DepsMut,
    _env: Env,
    msg: IbcChannelConnectMsg,
) -> StdResult<IbcBasicResponse> {
    let channel = msg.channel();

    let allowed_counterparty_endpoint = ALLOWED_COUNTERPARTY_ENDPOINT.load(deps.storage)?;
    if channel.counterparty_endpoint.channel_id != allowed_counterparty_endpoint.channel_id || channel.counterparty_endpoint.port_id != allowed_counterparty_endpoint.port_id {
        return Err(StdError::generic_err("Only allow the connection from the specific counterparty endpoint"));
    }

    let chan_id = &channel.endpoint.channel_id;
    CHANNEL_ID.save(deps.storage, &chan_id)?;

    let response = IbcBasicResponse::new()
        .add_attribute("action", "ibc_connect")
        .add_attribute("channel_id", chan_id);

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
    let response = IbcBasicResponse::new().add_attribute("action", "ibc_packet_timeout");
    Ok(response)
}