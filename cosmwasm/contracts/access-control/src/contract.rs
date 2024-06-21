use crate::state::{ROLE_ADMIN, ROLE_MEMBERS};
use asset_forwarder_package::access_control::{
    AccessControlExecuteMsg, AccessControlQueryMsg, InstantiateMsg,
};

use cosmwasm_std::{
    to_json_binary, Binary, CustomMsg, CustomQuery, Deps, Event, Order, StdError, StdResult,
};

use cosmwasm_std::{DepsMut, Response};

pub fn init_access_control<T: CustomQuery>(deps: DepsMut<T>, msg: InstantiateMsg) -> StdResult<()> {
    ROLE_ADMIN.save(deps.storage, &msg.role, &msg.admin_role)?;
    for i in 0..msg.members.len() {
        deps.api.addr_validate(&msg.members[i])?;
        ROLE_MEMBERS.save(deps.storage, (&msg.role, &msg.members[i]), &true)?;
    }
    Ok(())
}

pub fn ac_execute<T: CustomMsg>(
    deps: DepsMut,
    caller: String,
    msg: AccessControlExecuteMsg,
) -> StdResult<Response<T>> {
    let event: Event;
    match msg {
        AccessControlExecuteMsg::SetUpRole { role, admin_role } => {
            set_up_role(deps, &caller, &role, &admin_role)?;
            event = Event::new("SetUpRole")
                .add_attribute("caller", caller)
                .add_attribute("role", role)
                .add_attribute("admin_role", admin_role);
        }
        AccessControlExecuteMsg::UpdateRoleAdmin { role, admin_role } => {
            update_role_admin(deps, &caller, &role, &admin_role)?;
            event = Event::new("UpdateRoleAdmin")
                .add_attribute("caller", caller)
                .add_attribute("role", role)
                .add_attribute("admin_role", admin_role);
        }
        AccessControlExecuteMsg::GrantRole { role, addr } => {
            grant_role(deps, &caller, &role, &addr)?;
            event = Event::new("GrantRole")
                .add_attribute("caller", caller)
                .add_attribute("role", role)
                .add_attribute("addr", addr);
        }
        AccessControlExecuteMsg::RevokeRole { role, addr } => {
            revoke_role(deps, &caller, &role, &addr)?;
            event = Event::new("RevokeRole")
                .add_attribute("caller", caller)
                .add_attribute("role", role)
                .add_attribute("addr", addr);
        }
        AccessControlExecuteMsg::RenounceRole { role } => {
            renounce_role(deps, &caller, &role)?;
            event = Event::new("RenounceRole")
                .add_attribute("caller", caller)
                .add_attribute("role", role);
        }
    }
    Ok(Response::new().add_event(event))
}

pub fn grant_role(deps: DepsMut, caller: &str, role: &str, addr: &str) -> StdResult<()> {
    deps.api.addr_validate(caller)?;
    deps.api.addr_validate(addr)?;
    let admin_role = get_role_admin(deps.as_ref(), role)?;
    let has_admin_role = has_role(deps.as_ref(), &admin_role, caller);

    if !has_admin_role {
        return Err(
            StdError::generic_err("AccessControl: sender must be an admin to grant").into(),
        );
    }

    let has_grant_role = has_role(deps.as_ref(), role, addr);
    if has_grant_role {
        return Err(StdError::generic_err("AccessControl: the addr already has the role").into());
    }
    ROLE_MEMBERS.save(deps.storage, (role, addr), &true)?;

    Ok(())
}

pub fn revoke_role(deps: DepsMut, caller: &str, role: &str, addr: &str) -> StdResult<()> {
    deps.api.addr_validate(caller)?;
    deps.api.addr_validate(addr)?;
    let admin_role = get_role_admin(deps.as_ref(), role)?;
    let has_admin_role = has_role(deps.as_ref(), &admin_role, caller);

    if !has_admin_role {
        return Err(
            StdError::generic_err("AccessControl: sender must be an admin to revoke").into(),
        );
    }

    let has_grant_role = has_role(deps.as_ref(), role, addr);
    if !has_grant_role {
        return Err(StdError::generic_err("AccessControl: the addr don't have the role").into());
    }

    ROLE_MEMBERS.remove(deps.storage, (role, addr));

    Ok(())
}

pub fn renounce_role(deps: DepsMut, caller: &str, role: &str) -> StdResult<()> {
    deps.api.addr_validate(caller)?;
    ROLE_MEMBERS.remove(deps.storage, (role, caller));
    Ok(())
}

pub fn set_up_role(deps: DepsMut, caller: &str, role: &str, admin_role: &str) -> StdResult<()> {
    deps.api.addr_validate(caller)?;
    let has_role = has_role(deps.as_ref(), &admin_role, caller);
    if !has_role {
        return Err(StdError::generic_err("AccessControl: sender must have the admin role").into());
    }
    let is_role_exists = ROLE_ADMIN.load(deps.storage, role.clone());
    if is_role_exists.is_ok() {
        return Err(StdError::generic_err("AccessControl: the role is already exists").into());
    }

    ROLE_ADMIN.save(deps.storage, &role, &admin_role.to_string())?;
    Ok(())
}

pub fn update_role_admin(
    deps: DepsMut,
    caller: &str,
    role: &str,
    new_admin_role: &str,
) -> StdResult<()> {
    deps.api.addr_validate(caller)?;
    let admin_role = get_role_admin(deps.as_ref(), role)?;
    let has_admin_role = has_role(deps.as_ref(), &admin_role, caller);

    if !has_admin_role {
        return Err(
            StdError::generic_err("AccessControl: sender must be an admin to grant").into(),
        );
    }

    let is_role_exists = ROLE_ADMIN.load(deps.storage, new_admin_role.clone());
    if is_role_exists.is_err() {
        return Err(
            StdError::generic_err("AccessControl: the New Admin Role doesn't exist").into(),
        );
    }

    ROLE_ADMIN.save(deps.storage, &role, &new_admin_role.to_string())?;
    Ok(())
}

pub fn ac_query(deps: Deps, msg: AccessControlQueryMsg) -> StdResult<Binary> {
    match msg {
        AccessControlQueryMsg::GetRoleAdmin { role } => {
            to_json_binary(&get_role_admin(deps, &role)?)
        }
        AccessControlQueryMsg::RoleMemberCount { role } => {
            to_json_binary(&get_role_member_count(deps, &role))
        }
        AccessControlQueryMsg::HasRole { role, addr } => {
            to_json_binary(&has_role(deps, &role, &addr))
        }
    }
}

pub fn has_role(deps: Deps, role: &str, addr: &str) -> bool {
    ROLE_MEMBERS
        .load(deps.storage, (role, addr))
        .unwrap_or_default()
}

pub fn get_role_member_count(deps: Deps, role: &str) -> usize {
    let members_count: usize = ROLE_MEMBERS
        .range(deps.storage, None, None, Order::Ascending)
        .filter(|x| x.as_ref().unwrap().0 .0 == role)
        .count();
    members_count
}

pub fn get_role_admin(deps: Deps, role: &str) -> StdResult<String> {
    ROLE_ADMIN.load(deps.storage, role)
}
