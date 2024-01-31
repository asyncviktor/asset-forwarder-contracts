use cosmwasm_std::{Binary, StdResult, Deps, to_json_binary, Order, Uint128};

use crate::state::{
    EXECUTE_RECORD, PAUSE, CHANNEL_ID, NATIVE_TOKEN_INFO_MP, RELAYER_INCENTIVE, DENOM_MP, ROUTER_MIDDLEWARE_BASE,
};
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
        QueryMsg::IsPaused { chain_id } => to_json_binary(&is_paused(deps, &chain_id)),
        QueryMsg::PausedInfo {} => to_json_binary(&all_pause_info(deps)?),
        QueryMsg::WrappedAddress { token } => to_json_binary(&wrapped_address(deps, &token)?),
        QueryMsg::RelayerIncentive {} => to_json_binary(&relayer_incentive(deps)?),
        QueryMsg::TokenDenom { token_addr } => to_json_binary(&get_denom(deps, token_addr)?),
        QueryMsg::Middleware { } => to_json_binary(&get_middleware_contract(deps)?),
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

pub fn is_paused(deps: Deps, chain_id: &str) -> bool {
    return PAUSE.load(deps.storage, chain_id).unwrap_or(false);
}

pub fn all_pause_info(deps: Deps) -> StdResult<Vec<(String, bool)>> {
    let pause_info: Vec<(String, bool)> = match PAUSE
        .range(deps.storage, None, None, Order::Ascending)
        .collect()
    {
        Ok(data) => data,
        Err(err) => return Err(err),
    };
    return Ok(pause_info);
}

pub fn wrapped_address(deps: Deps, token: &str) -> StdResult<(String, String)> {
    let wrapped_address = NATIVE_TOKEN_INFO_MP.load(deps.storage, token)?;

    Ok(wrapped_address)
}

pub fn relayer_incentive(deps: Deps) -> StdResult<Uint128> {
    let incentive = RELAYER_INCENTIVE.may_load(deps.storage)?;

    if let Some(incentive_val) = incentive {
        return Ok(incentive_val)
    } else {
        Ok(Uint128::zero())
    }
}

pub fn get_denom(deps: Deps, token_addr: String) -> StdResult<String> {
    let denom = DENOM_MP.load(deps.storage, token_addr.as_str())?;

    Ok(denom)
}

pub fn get_middleware_contract(deps: Deps) -> StdResult<String> {
    let middleware_contract = ROUTER_MIDDLEWARE_BASE.load(deps.storage)?;

    Ok(middleware_contract)
}