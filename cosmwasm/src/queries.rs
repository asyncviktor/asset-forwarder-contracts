use cosmwasm_std::{Binary, Addr, StdResult, Deps, to_json_binary};

use crate::msg::QueryMsg;

pub fn handle_query_msg(
    deps: Deps,
    msg: QueryMsg,
) -> StdResult<Binary> {
    match msg {
        QueryMsg::Ownership {} => to_json_binary(&ownership(deps)?),
    }
}

fn ownership(deps: Deps) -> StdResult<cw_ownable::Ownership<Addr>> {
    cw_ownable::get_ownership(deps.storage)
}

