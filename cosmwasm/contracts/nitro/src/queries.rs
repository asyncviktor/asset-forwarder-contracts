use cosmwasm_std::{Binary, StdResult, Deps, to_json_binary, Uint128};

use crate::state::{
    CHANNEL_ID, EXECUTE_RECORD, IS_PAUSED, PAUSE_STAKE_AMOUNT_MIN, PAUSE_STAKE_AMOUNT_MAX, IBC_RELAYER_INCENTIVE, 
    ROUTER_MIDDLEWARE_BASE, TOTAL_STAKE_AMOUNT, TOKEN_TRANSFER_CHANNELS, IS_COMMUNITY_PAUSED_ENABLED,
    PACKET_STATUS, PacketInfo,
};
use crate::execution::DEFAULT_INCENTIVE;
use hex;
use access_control::contract::ac_query;
use asset_forwarder_package::asset_nitro::QueryMsg;

pub fn handle_query_msg(
    deps: Deps,
    msg: QueryMsg,
) -> StdResult<Binary> {
    match msg {
        QueryMsg::Channel {} => to_json_binary(&get_channel_info(deps)?),
        QueryMsg::IsExecuted {
            message_hash
        } => to_json_binary(&is_executed(deps, message_hash)?),
        QueryMsg::AccessControl(ac_msg) => ac_query(deps, ac_msg),
        QueryMsg::IsPaused { } => to_json_binary(&is_paused(deps)),
        QueryMsg::IsCommunityPausedEnabled {} => to_json_binary(&is_community_paused_enabled(deps)),
        QueryMsg::RelayerIncentive { denom } => to_json_binary(&relayer_incentive(deps, denom)?),
        QueryMsg::Middleware { } => to_json_binary(&get_middleware_contract(deps)?),
        QueryMsg::PauseStakeAmountConfig {} => to_json_binary(&get_pause_stake_amount_config(deps)?),
        QueryMsg::TotalStakeAmount {} => to_json_binary(&get_total_stake_amount(deps)?),
        QueryMsg::TransferChannel { prefix } => to_json_binary(&get_channel(deps, prefix)?),
        QueryMsg::PacketStatus { nonce } => to_json_binary(&get_packet_status(deps, nonce)?),
    }
}

fn get_channel_info(deps: Deps) -> StdResult<String> {
    let channel_id = CHANNEL_ID.load(deps.storage)?;
    Ok(channel_id)
}

fn is_executed(
    deps: Deps,
    message_hash: Binary,
) -> StdResult<bool> {
    let message_hash_hex_str: String = hex::encode(message_hash);
    let executed = EXECUTE_RECORD.may_load(deps.storage, &message_hash_hex_str)?;
    if executed == Some(true) {
        return Ok(true)
    }

    Ok(false)
}

pub fn is_paused(deps: Deps) -> bool {
    return IS_PAUSED.load(deps.storage).unwrap_or(false);
}

pub fn is_community_paused_enabled(deps: Deps) -> bool {
    return IS_COMMUNITY_PAUSED_ENABLED.load(deps.storage).unwrap_or(false);
}

pub fn relayer_incentive(deps: Deps, denom: String) -> StdResult<Uint128> {
    let incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, denom.as_str()).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));

    Ok(incentive)
}

pub fn get_middleware_contract(deps: Deps) -> StdResult<String> {
    let middleware_contract = ROUTER_MIDDLEWARE_BASE.load(deps.storage)?;

    Ok(middleware_contract)
}

pub fn get_pause_stake_amount_config(deps: Deps)  -> StdResult<(Uint128, Uint128)> {
    let pause_stake_amount_min = PAUSE_STAKE_AMOUNT_MIN.load(deps.storage)?;
    let pause_stake_amount_max = PAUSE_STAKE_AMOUNT_MAX.load(deps.storage)?;

    Ok((pause_stake_amount_min, pause_stake_amount_max))
}

pub fn get_total_stake_amount(deps: Deps) -> StdResult<Uint128> {
    TOTAL_STAKE_AMOUNT.load(deps.storage)
}

pub fn get_channel(deps: Deps, prefix: String) -> StdResult<String> {
    let channel = TOKEN_TRANSFER_CHANNELS.load(deps.storage, &prefix)?;

    Ok(channel)
}

pub fn get_packet_status(deps: Deps, nonce: u64) -> StdResult<PacketInfo> {
    let packet_info = PACKET_STATUS.load(deps.storage, nonce)?;

    Ok(packet_info)
}