use std::marker::PhantomData;

use crate::contract::{
    get_role_admin, get_role_member_count, grant_role, has_role, init_access_control,
    renounce_role, revoke_role, set_up_role, update_role_admin,
};
use asset_forwarder_package::access_control::InstantiateMsg;

use asset_forwarder_package::common::{DEFAULT_ADMIN_ROLE, MINTER_ROLE, PAUSER_ROLE};
use cosmwasm_std::testing::mock_dependencies;
use cosmwasm_std::{
    testing::{MockApi, MockQuerier, MockStorage},
    DepsMut, OwnedDeps, StdError,
};
use router_wasm_bindings::RouterQuery;

const ADDR01: &str = "routeraddr01";
const ADDR02: &str = "routeraddr02";
const ADDR03: &str = "routeraddr03";

fn do_instantiate(mut deps: DepsMut) {
    let instantiate_msg = InstantiateMsg {
        role: DEFAULT_ADMIN_ROLE.to_string(),
        members: vec![ADDR01.to_string()],
        admin_role: DEFAULT_ADMIN_ROLE.to_string(),
    };
    let init_result = init_access_control(deps.branch(), instantiate_msg);
    assert_eq!(init_result.is_ok(), true);

    assert_eq!(1, get_role_member_count(deps.as_ref(), DEFAULT_ADMIN_ROLE));
    assert_eq!(has_role(deps.as_ref(), DEFAULT_ADMIN_ROLE, ADDR01), true);
    assert_eq!(has_role(deps.as_ref(), DEFAULT_ADMIN_ROLE, ADDR02), false);
    assert_eq!(
        get_role_admin(deps.as_ref(), DEFAULT_ADMIN_ROLE),
        Ok(DEFAULT_ADMIN_ROLE.to_string())
    );
}

#[test]
fn test_grant_role() {
    let mut deps = mock_dependencies();

    do_instantiate(deps.as_mut());

    let grant_role_result = grant_role(deps.as_mut(), ADDR01, DEFAULT_ADMIN_ROLE, ADDR02);
    assert_eq!(grant_role_result.is_ok(), true);
    assert_eq!(2, get_role_member_count(deps.as_ref(), DEFAULT_ADMIN_ROLE));

    assert_eq!(has_role(deps.as_ref(), DEFAULT_ADMIN_ROLE, ADDR02), true);
    assert_eq!(has_role(deps.as_ref(), DEFAULT_ADMIN_ROLE, ADDR03), false);
    assert_eq!(has_role(deps.as_ref(), MINTER_ROLE, ADDR02), false);

    let grant_role_result = grant_role(deps.as_mut(), ADDR01, DEFAULT_ADMIN_ROLE, ADDR02);
    assert_eq!(grant_role_result.is_ok(), false);
    let grant_role_result = grant_role(deps.as_mut(), ADDR01, MINTER_ROLE, ADDR02);
    assert_eq!(grant_role_result.is_ok(), false);

    let grant_role_result = grant_role(deps.as_mut(), ADDR01, DEFAULT_ADMIN_ROLE, ADDR03);
    assert_eq!(grant_role_result.is_ok(), true);
    assert_eq!(3, get_role_member_count(deps.as_ref(), DEFAULT_ADMIN_ROLE));
    assert_eq!(has_role(deps.as_ref(), DEFAULT_ADMIN_ROLE, ADDR03), true);
}

#[test]
fn test_revoke_role() {
    let mut deps = mock_dependencies();

    do_instantiate(deps.as_mut());

    let revoke_role_result = revoke_role(deps.as_mut(), ADDR01, DEFAULT_ADMIN_ROLE, ADDR02);
    assert_eq!(revoke_role_result.is_ok(), false);
    let error: StdError = revoke_role_result.unwrap_err();
    assert_eq!(
        error.to_string(),
        "Generic error: AccessControl: the addr don't have the role"
    );

    let revoke_role_result = revoke_role(deps.as_mut(), ADDR02, DEFAULT_ADMIN_ROLE, ADDR01);
    assert_eq!(revoke_role_result.is_ok(), false);
    let error: StdError = revoke_role_result.unwrap_err();
    assert_eq!(
        error.to_string(),
        "Generic error: AccessControl: sender must be an admin to revoke"
    );

    let revoke_role_result = revoke_role(deps.as_mut(), ADDR01, DEFAULT_ADMIN_ROLE, ADDR01);
    assert_eq!(revoke_role_result.is_ok(), true);
    assert_eq!(0, get_role_member_count(deps.as_ref(), DEFAULT_ADMIN_ROLE));
    assert_eq!(has_role(deps.as_ref(), DEFAULT_ADMIN_ROLE, ADDR01), false);
}

#[test]
fn test_renounce_role() {
    let mut deps = mock_dependencies();

    do_instantiate(deps.as_mut());
    let renounce_role_result = renounce_role(deps.as_mut(), ADDR01, DEFAULT_ADMIN_ROLE);
    assert_eq!(renounce_role_result.is_ok(), true);
    assert_eq!(0, get_role_member_count(deps.as_ref(), DEFAULT_ADMIN_ROLE));
    assert_eq!(has_role(deps.as_ref(), DEFAULT_ADMIN_ROLE, ADDR01), false);
}

#[test]
fn test_setup_role() {
    let mut deps = mock_dependencies();

    do_instantiate(deps.as_mut());

    // Should fail, since caller does not have Admin Role
    let result = set_up_role(deps.as_mut(), ADDR02, MINTER_ROLE, DEFAULT_ADMIN_ROLE);
    assert_eq!(result.is_ok(), false);

    // Should fail, since caller does not have Admin Role
    let result = set_up_role(deps.as_mut(), ADDR01, MINTER_ROLE, MINTER_ROLE);
    assert_eq!(result.is_ok(), false);

    let result = set_up_role(deps.as_mut(), ADDR01, MINTER_ROLE, DEFAULT_ADMIN_ROLE);
    assert_eq!(result.is_ok(), true);
    assert_eq!(
        get_role_admin(deps.as_ref(), MINTER_ROLE),
        Ok("DEFAULT_ADMIN_ROLE".to_string())
    );
    assert_eq!(
        get_role_admin(deps.as_ref(), DEFAULT_ADMIN_ROLE),
        Ok("DEFAULT_ADMIN_ROLE".to_string())
    );
    assert_eq!(get_role_admin(deps.as_ref(), PAUSER_ROLE).is_ok(), false);

    assert_eq!(0, get_role_member_count(deps.as_ref(), MINTER_ROLE));

    let grant_role_result = grant_role(deps.as_mut(), ADDR01, MINTER_ROLE, ADDR02);
    assert_eq!(grant_role_result.is_ok(), true);
    assert_eq!(has_role(deps.as_ref(), MINTER_ROLE, &ADDR02), true);
    assert_eq!(has_role(deps.as_ref(), MINTER_ROLE, &ADDR01), false);
    assert_eq!(1, get_role_member_count(deps.as_ref(), MINTER_ROLE));
}

#[test]
fn test_set_role_admin() {
    let mut deps = mock_dependencies();
    do_instantiate(deps.as_mut());
    let set_up_role_result = set_up_role(deps.as_mut(), ADDR01, MINTER_ROLE, DEFAULT_ADMIN_ROLE);
    assert_eq!(set_up_role_result.is_ok(), true);
    assert_eq!(
        get_role_admin(deps.as_ref(), MINTER_ROLE),
        Ok(DEFAULT_ADMIN_ROLE.to_string())
    );
    assert_eq!(0, get_role_member_count(deps.as_ref(), MINTER_ROLE));

    // Should Panic, since PAUSER_ROLE does not Exists
    let update_role_admin_result =
        update_role_admin(deps.as_mut(), ADDR01, PAUSER_ROLE, MINTER_ROLE);
    assert_eq!(update_role_admin_result.is_ok(), false);

    assert_eq!(
        grant_role(deps.as_mut(), ADDR01, MINTER_ROLE, ADDR02).is_ok(),
        true
    );
    // Should Panic, since ADDR02 does not have current RELAYER admin Role, even though It has MINTER_ROLE.
    let update_role_admin_result =
        update_role_admin(deps.as_mut(), ADDR02, MINTER_ROLE, MINTER_ROLE);
    assert_eq!(update_role_admin_result.is_ok(), false);

    let update_role_admin_result =
        update_role_admin(deps.as_mut(), ADDR01, MINTER_ROLE, MINTER_ROLE);
    assert_eq!(update_role_admin_result.is_ok(), true);
    assert_eq!(
        get_role_admin(deps.as_ref(), MINTER_ROLE),
        Ok(MINTER_ROLE.to_string())
    );

    let update_role_admin_result =
        update_role_admin(deps.as_mut(), ADDR01, "DUMMY_ROLE", MINTER_ROLE);
    assert_eq!(update_role_admin_result.is_err(), true);
    assert_eq!(
        get_role_admin(deps.as_ref(), MINTER_ROLE),
        Ok(MINTER_ROLE.to_string())
    );
}
