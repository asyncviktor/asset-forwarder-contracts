use cosmwasm_std::{Binary, Addr, StdResult, Deps, to_json_binary, IbcEndpoint};

use crate::msg::QueryMsg;
use crate::state::{
    ALLOWED_COUNTERPARTY_ENDPOINT, CHANNEL_INFO,
};

pub fn handle_query_msg(
    deps: Deps,
    msg: QueryMsg,
) -> StdResult<Binary> {
    match msg {
        QueryMsg::Ownership {} => to_json_binary(&ownership(deps)?),
        QueryMsg::AllowedCounterpartyEndpoint {} => to_json_binary(&get_allowed_counterparty_endpoint(deps)?),
        QueryMsg::Channel {} => to_json_binary(&get_channel_info(deps)?),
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

