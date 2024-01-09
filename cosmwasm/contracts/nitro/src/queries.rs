use cosmwasm_std::{Binary, StdResult, Deps, to_json_binary, Order};

use crate::state::{
    EXECUTE_RECORD, PAUSE, CHANNEL_ID, NATIVE_TOKEN_INFO_MP,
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
        QueryMsg::WrappedAddress { token } => to_json_binary(&wrapped_address(deps, &token)?)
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

