use crate::contract::has_role;
use asset_forwarder_package::common::{DEFAULT_ADMIN_ROLE, PAUSER_ROLE, RESOURCE_SETTER_ROLE};
use cosmwasm_std::{Deps, MessageInfo, StdError, StdResult};

pub fn has_default_admin_role_modifier(
    deps: Deps,
    info: &MessageInfo,
) -> StdResult<()> {
    if !has_role(deps, DEFAULT_ADMIN_ROLE, &info.sender.to_string()) {
        return StdResult::Err(StdError::GenericErr {
            msg: String::from("Auth: Should have DEFAULT_ADMIN_ROLE role"),
        });
    }
    Ok(())
}

pub fn has_pauser_role_modifier(deps: Deps, info: &MessageInfo) -> StdResult<()> {
    if !has_role(deps, PAUSER_ROLE, &info.sender.to_string()) {
        return StdResult::Err(StdError::GenericErr {
            msg: String::from("Auth: Should have PAUSER_ROLE role"),
        });
    }
    Ok(())
}

pub fn has_resource_setter_role_modifier(
    deps: Deps,
    info: &MessageInfo,
) -> StdResult<()> {
    if !has_role(deps, RESOURCE_SETTER_ROLE, &info.sender.to_string()) {
        return StdResult::Err(StdError::GenericErr {
            msg: String::from("Auth: Should have RESOURCE_SETTER_ROLE role"),
        });
    }
    Ok(())
}
