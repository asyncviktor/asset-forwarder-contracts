use crate::execution::handle_exec_msg;
use crate::queries::handle_query_msg;
use cosmwasm_std::{
    entry_point, Binary, Deps, DepsMut, Env, MessageInfo, Response, StdResult,
};
use cw_ownable::{assert_owner, initialize_owner};
use crate::error::ContractError;

use crate::msg::{
    ExecuteMsg, InstantiateMsg, QueryMsg,
};
use crate::state::{
    CHAIN_ID, WRAPPED_NATIVE_TOKEN_ADDRESS, GATEWAY_CONTRACT, ROUTER_MIDDLEWARE_BASE, DEPOSIT_ID,
};

pub const IBC_APP_VERSION: &str = "router-ibc-v1";

#[entry_point]
pub fn instantiate(
    deps: DepsMut,
    _env: Env,
    _info: MessageInfo,
    msg: InstantiateMsg,
) -> StdResult<Response> {
    initialize_owner(deps.storage, deps.api, Some(&msg.owner))?;

    CHAIN_ID.save(deps.storage, &msg.chain_id)?;

    let wrapped_native_token_addr = deps.api.addr_validate(&msg.wrapped_native_token_address)?;
    WRAPPED_NATIVE_TOKEN_ADDRESS.save(deps.storage, &wrapped_native_token_addr.to_string())?;

    let gateway_contract = deps.api.addr_validate(&msg.gateway_contract)?;
    GATEWAY_CONTRACT.save(deps.storage, &gateway_contract.to_string())?;

    let router_middleware_base = deps.api.addr_validate(&msg.router_middleware_base)?;
    ROUTER_MIDDLEWARE_BASE.save(deps.storage, &router_middleware_base.to_string())?;

    DEPOSIT_ID.save(deps.storage, &1)?;
    
    Ok(Response::new().add_attribute("action", "Asset Forwarder instantiated"))
}

#[entry_point]
pub fn execute(
    deps: DepsMut,
    env: Env,
    info: MessageInfo,
    msg: ExecuteMsg,
) -> Result<Response, ContractError> {
    handle_exec_msg(deps, env, info, msg)
}

#[entry_point]
pub fn query(deps: Deps, _env: Env, msg: QueryMsg) -> StdResult<Binary> {
    handle_query_msg(deps, msg)
}
