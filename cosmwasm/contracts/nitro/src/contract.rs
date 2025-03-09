use cosmwasm_std::{
    entry_point, Binary, Deps, DepsMut, Env, MessageInfo, Reply, Response, StdError, StdResult, Uint128,
};

use asset_forwarder_package::{
    common::{DEFAULT_ADMIN_ROLE, PAUSER_ROLE, RESOURCE_SETTER_ROLE},
    access_control::InstantiateMsg as AcInstantiateMsg,
    asset_nitro::{ExecuteMsg, InstantiateMsg, QueryMsg, MigrateMsg, SudoMsg},
};

use access_control::contract::{init_access_control, set_up_role};

use cw2::set_contract_version;
use ibc_tracking::msg::IBCLifecycleComplete;
use semver::Version;

use crate::{
    error::ContractError,
    execution::handle_exec_msg,
    queries::handle_query_msg,
    reply::handle_reply,
    state::{
        DEPOSIT_NONCE, IS_COMMUNITY_PAUSED_ENABLED, TOTAL_STAKE_AMOUNT, CONFIG,
    },
    ibc::{receive_timeout, receive_ack}
};

pub const IBC_APP_VERSION: &str = "router-ibc-v1";
pub const TRANSFER_PORT: &str = "transfer";

pub const MAX_TRANSFER_SIZE: u128 = 2 << 119;
pub const ROUTER_PREFIX: &str = "router";
pub const DEFAULT_INCENTIVE: u128 = 10;

///////////////////
/// INSTANTIATE ///
///////////////////

// Contract name and version used for migration.
pub const CONTRACT_NAME: &str = env!("CARGO_PKG_NAME");
pub const CONTRACT_VERSION: &str = env!("CARGO_PKG_VERSION");

#[cfg_attr(not(feature = "library"), entry_point)]
pub fn instantiate(
    mut deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    msg: InstantiateMsg,
) -> StdResult<Response> {
    // set the roles
    let owner: String = info.sender.to_string();
    let ac_init_msg: AcInstantiateMsg = AcInstantiateMsg {
        role: DEFAULT_ADMIN_ROLE.to_string(),
        admin_role: DEFAULT_ADMIN_ROLE.to_string(),
        members: vec![owner.clone()],
    };
    init_access_control(deps.branch(), ac_init_msg)?;
    set_up_role(deps.branch(), &owner, RESOURCE_SETTER_ROLE, DEFAULT_ADMIN_ROLE)?;
    set_up_role(deps.branch(), &owner, PAUSER_ROLE, DEFAULT_ADMIN_ROLE)?;

    // set the minimum and maximum stake amount necessary to pause the workflow
    if msg.config.pause_stake_amount_min >= msg.config.pause_stake_amount_max {
        return Err(StdError::generic_err("pause stake amount min is larger than max"));
    }
    // set the chain id
    CONFIG.save(deps.storage, &msg.config)?;

    // initialize the nonce value
    DEPOSIT_NONCE.save(deps.storage, &1)?;

    // initialize the total stake amount value to zero
    TOTAL_STAKE_AMOUNT.save(deps.storage, &Uint128::zero())?;

    // enable the community pause functionality
    IS_COMMUNITY_PAUSED_ENABLED.save(deps.storage, &true)?;

    // Set contract version
    set_contract_version(deps.storage, CONTRACT_NAME, CONTRACT_VERSION)?;

    Ok(Response::new().add_attribute("action", "instantiate_asset_forwarder_contract"))
}

///////////////
/// EXECUTE ///
///////////////

#[cfg_attr(not(feature = "library"), entry_point)]
pub fn execute(
    deps: DepsMut,
    env: Env,
    info: MessageInfo,
    msg: ExecuteMsg,
) -> Result<Response, ContractError> {
    handle_exec_msg(deps, env, info, msg)
}

/////////////
/// QUERY ///
/////////////

#[cfg_attr(not(feature = "library"), entry_point)]
pub fn query(deps: Deps, _env: Env, msg: QueryMsg) -> StdResult<Binary> {
    handle_query_msg(deps, msg)
}

///////////////
/// MIGRATE ///
///////////////

#[cfg_attr(not(feature = "library"), entry_point)]
pub fn migrate(deps: DepsMut, env: Env, _msg: MigrateMsg) -> StdResult<Response> {
    let version = cw2::get_contract_version(deps.storage)?;
    if version.contract.as_str() != CONTRACT_NAME {
        return Err(StdError::generic_err("Can only upgrade from same type"));
    }

    let version: Version = version
        .version
        .parse()
        .map_err(|_| StdError::generic_err("Invalid contract version"))?;
    let new_version: Version = CONTRACT_VERSION
        .parse()
        .map_err(|_| StdError::generic_err("Invalid contract version"))?;

    if version >= new_version {
        return Err(StdError::generic_err("Cannot upgrade to a previous contract version"));
    }

    let info_str: String = format!(
        "migrating contract: {}, new_contract_version: {}, contract_name: {}",
        env.contract.address,
        CONTRACT_VERSION,
        CONTRACT_NAME,
    );
    deps.api.debug(&info_str);
    set_contract_version(deps.storage, CONTRACT_NAME, CONTRACT_VERSION)?;

    Ok(Response::default().add_attribute("action", "migrate_contract"))
}

///////////////
///  REPLY  ///
///////////////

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