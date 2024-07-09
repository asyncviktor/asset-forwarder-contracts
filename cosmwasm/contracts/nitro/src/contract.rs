use cosmwasm_std::{
    entry_point, Binary, Deps, DepsMut, Env, MessageInfo, Reply, Response, StdError, StdResult, Uint128
};
use crate::error::ContractError;
use asset_forwarder_package::common::{DEFAULT_ADMIN_ROLE, PAUSER_ROLE, RESOURCE_SETTER_ROLE};
use asset_forwarder_package::access_control::InstantiateMsg as AcInstantiateMsg;
use asset_forwarder_package::asset_nitro::{ExecuteMsg, InstantiateMsg, QueryMsg, MigrateMsg, SudoMsg};

use access_control::contract::{init_access_control, set_up_role};

use cw2::set_contract_version;
use ibc_tracking::msg::IBCLifecycleComplete;

use crate::state::{
    CHAIN_ID, DEPOSIT_NONCE, GATEWAY_CONTRACT, IS_COMMUNITY_PAUSED_ENABLED, PAUSE_STAKE_AMOUNT_MAX, 
    PAUSE_STAKE_AMOUNT_MIN, ROUTER_MIDDLEWARE_BASE, TOTAL_STAKE_AMOUNT, VOYAGER_MODULE_ACCOUNT, TOKEN_TRANSFER_CHANNELS,
}; 

use crate::execution::handle_exec_msg;
use crate::queries::handle_query_msg;
use crate::reply::handle_reply;
use crate::ibc::{receive_timeout, receive_ack};

pub const CONTRACT_NAME: &str = env!("CARGO_PKG_NAME");
pub const CONTRACT_VERSION: &str = env!("CARGO_PKG_VERSION");

pub const IBC_APP_VERSION: &str = "router-ibc-v1";
pub const PACKET_LIFETIME: u64 = 60;
pub const TRANSFER_PORT: &str = "transfer";

pub const MAX_TRANSFER_SIZE: u128 = 2 << 119;
pub const NATIVE_DENOM: &str = "uosmo";
pub const ROUTER_PREFIX: &str = "router";
pub const DEFAULT_INCENTIVE: u128 = 10;

#[entry_point]
pub fn instantiate(
    mut deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    msg: InstantiateMsg,
) -> StdResult<Response> {
    let owner: String = info.sender.to_string();
    let ac_init_msg: AcInstantiateMsg = AcInstantiateMsg {
        role: DEFAULT_ADMIN_ROLE.to_string(),
        admin_role: DEFAULT_ADMIN_ROLE.to_string(),
        members: vec![owner.to_string()],
    };
    init_access_control(deps.branch(), ac_init_msg)?;
    set_up_role(
        deps.branch(),
        &owner,
        RESOURCE_SETTER_ROLE,
        DEFAULT_ADMIN_ROLE,
    )?;
    set_up_role(deps.branch(), &owner, PAUSER_ROLE, DEFAULT_ADMIN_ROLE)?;

    CHAIN_ID.save(deps.storage, &msg.chain_id)?;

    let gateway_contract = deps.api.addr_validate(&msg.gateway_contract)?;
    GATEWAY_CONTRACT.save(deps.storage, &gateway_contract.to_string())?;

    ROUTER_MIDDLEWARE_BASE.save(deps.storage, &msg.router_middleware_base)?;

    DEPOSIT_NONCE.save(deps.storage, &1)?;
    VOYAGER_MODULE_ACCOUNT.save(deps.storage, &msg.voyager_module_account.to_string())?;

    if msg.pause_stake_amount_min >= msg.pause_stake_amount_max {
        return Err(StdError::generic_err("pause stake amount min is larger than max"));
    }
    PAUSE_STAKE_AMOUNT_MAX.save(deps.storage, &msg.pause_stake_amount_max)?;
    PAUSE_STAKE_AMOUNT_MIN.save(deps.storage, &msg.pause_stake_amount_min)?;
    TOTAL_STAKE_AMOUNT.save(deps.storage, &Uint128::zero())?;
    IS_COMMUNITY_PAUSED_ENABLED.save(deps.storage, &true)?;

    set_contract_version(deps.storage, CONTRACT_NAME, CONTRACT_VERSION)?;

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


#[cfg_attr(not(feature = "library"), entry_point)]
pub fn migrate(deps: DepsMut, env: Env, _msg: MigrateMsg) -> StdResult<Response> {
    let version = cw2::get_contract_version(deps.storage)?;
    if version.contract != CONTRACT_NAME.to_string() {
        return Err(StdError::generic_err("Can only upgrade from same type"));
    }
    if version.version >= CONTRACT_VERSION.to_string() {
        return Err(StdError::generic_err("Cannot upgrade from a newer version"));
    }

    let info_str: String = format!(
        "migrating contract: {}, new_contract_version: {}, contract_name: {}",
        env.contract.address,
        CONTRACT_VERSION.to_string(),
        CONTRACT_NAME.to_string()
    );
    deps.api.debug(&info_str);
    set_contract_version(deps.storage, CONTRACT_NAME, CONTRACT_VERSION)?;

    Ok(Response::default().add_attribute("action", "migrate_contract"))
}

#[cfg_attr(not(feature = "library"), entry_point)]
pub fn reply(deps: DepsMut, env: Env, reply: Reply) -> Result<Response, ContractError> {
    handle_reply(deps, env, reply)
}


#[cfg_attr(not(feature = "library"), entry_point)]
pub fn sudo(deps: DepsMut, env: Env, msg: SudoMsg) -> Result<Response, ContractError> {
    match msg {
        SudoMsg::IBCLifecycleComplete(IBCLifecycleComplete::IBCAck {
            channel,
            sequence,
            success,
            ..
        }) => receive_ack(deps, env, channel, sequence, success).map_err(|e| e.into()),
        SudoMsg::IBCLifecycleComplete(IBCLifecycleComplete::IBCTimeout { channel, sequence }) => {
            receive_timeout(deps, env, channel, sequence).map_err(|e| e.into())
        }
    }
}