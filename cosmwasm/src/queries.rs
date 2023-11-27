use cosmwasm_std::{Binary, Addr, StdResult, Deps, to_json_binary, IbcEndpoint};

use crate::msg::QueryMsg;
use crate::state::{
    ALLOWED_COUNTERPARTY_ENDPOINT, CHANNEL_INFO, EXECUTE_RECORD,
};
use hex;

pub fn handle_query_msg(
    deps: Deps,
    msg: QueryMsg,
) -> StdResult<Binary> {
    match msg {
        QueryMsg::Ownership {} => to_json_binary(&ownership(deps)?),
        QueryMsg::AllowedCounterpartyEndpoint {} => to_json_binary(&get_allowed_counterparty_endpoint(deps)?),
        QueryMsg::Channel {} => to_json_binary(&get_channel_info(deps)?),
        QueryMsg::IsExecuted {
            message_hash
        } => to_json_binary(&is_executed(deps, message_hash)?),
    }
}

fn ownership(deps: Deps) -> StdResult<cw_ownable::Ownership<Addr>> {
    cw_ownable::get_ownership(deps.storage)
}

fn get_allowed_counterparty_endpoint(deps: Deps) -> StdResult<IbcEndpoint> {
    let allowed_counterparty_endpoin = ALLOWED_COUNTERPARTY_ENDPOINT.load(deps.storage)?;
    Ok(allowed_counterparty_endpoin)
}

fn get_channel_info(deps: Deps) -> StdResult<IbcEndpoint> {
    let channel_info = CHANNEL_INFO.load(deps.storage)?;
    Ok(channel_info)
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

