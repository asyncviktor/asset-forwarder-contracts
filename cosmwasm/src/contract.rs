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
    CHAIN_ID, WRAPPED_NATIVE_TOKEN_ADDRESS, GATEWAY_CONTRACT, ROUTER_MIDDLEWARE_BASE, DEPOSIT_ID, ALLOWED_COUNTERPARTY_ENDPOINT,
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

    // Set the counterparty endpoint from which the packet is allowed
    ALLOWED_COUNTERPARTY_ENDPOINT.save(deps.storage, &msg.allowed_counterparty_endpoint)?;

    let wrapped_native_token_addr = deps.api.addr_validate(&msg.wrapped_native_token_address)?;
    WRAPPED_NATIVE_TOKEN_ADDRESS.save(deps.storage, &wrapped_native_token_addr.to_string())?;

    let gateway_contract = deps.api.addr_validate(&msg.gateway_contract)?;
    GATEWAY_CONTRACT.save(deps.storage, &gateway_contract.to_string())?;

    ROUTER_MIDDLEWARE_BASE.save(deps.storage, &msg.router_middleware_base)?;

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
