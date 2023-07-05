use crate::{
    constants::{PAUSER, RESOURCE_SETTER},
    contract::*,
    types::RoleData,
};
use near_sdk::{env, near_bindgen, AccountId, json_types::U128};

#[near_bindgen]
impl Voyager {
    pub fn set_router_middleware_base(&mut self, router_middleware_base: String) {
        if !self.has_role(RESOURCE_SETTER.to_vec(), env::predecessor_account_id()) {
            env::panic_str("set_router_middleware_base: only resource setter");
        }
        self.router_middleware_base = env::keccak256(router_middleware_base.as_bytes())
            .try_into()
            .unwrap();
    }

    pub fn set_chain_id(&mut self, chain_id: String) {
        if !self.has_role(RESOURCE_SETTER.to_vec(), env::predecessor_account_id()) {
            env::panic_str("set_chain_id: only resource setter");
        }
        self.chain_id = chain_id;
    }

    pub fn set_gateway(&mut self, gateway: AccountId) {
        if !self.has_role(RESOURCE_SETTER.to_vec(), env::predecessor_account_id()) {
            env::panic_str("set_router_middleware_base: only resource setter");
        }
        self.gateway = gateway;
    }

    pub fn pause(&mut self) {
        if !self.has_role(PAUSER.to_vec(), env::predecessor_account_id()) {
            env::panic_str("pause: only pauser");
        }

        if self.paused {
            env::panic_str("pause: already paused");
        }

        self.paused = true;
    }

    pub fn unpause(&mut self) {
        if !self.has_role(PAUSER.to_vec(), env::predecessor_account_id()) {
            env::panic_str("unpause: only pauser");
        }

        if !self.paused {
            env::panic_str("unpause: already unpaused");
        }

        self.paused = false;
    }

    pub fn set_deposit_fee(&mut self, deposit_fee: U128) {
        if !self.has_role(RESOURCE_SETTER.to_vec(), env::predecessor_account_id()) {
            env::panic_str("set_deposit_fee: only resource setter");
        }

        self.deposit_fee = deposit_fee;
    }

    pub fn set_relay_fee(&mut self, relay_fee: U128) {
        if !self.has_role(RESOURCE_SETTER.to_vec(), env::predecessor_account_id()) {
            env::panic_str("set_relay_fee: only resource setter");
        }

        self.relay_fee = relay_fee;
    }

    // Grant role to an address: Can only be done by the role admin
    pub fn grant_role(&mut self, role: Vec<u8>, account: AccountId) {
        let caller: AccountId = env::predecessor_account_id();
        let admin_role: Vec<u8> = self.get_role_admin(role.clone());
        let has_admin_role: bool = self.has_role(admin_role, caller);

        if !has_admin_role {
            env::panic_str("grant_role: sender must be an admin");
        }

        let account_has_role: bool = self.has_role(role.clone(), account.clone());
        if account_has_role {
            env::panic_str("grant_role: account already has the role");
        }

        let mut role_data: RoleData = self.roles.get(&role).unwrap();
        role_data.members.push(account);
        self.roles.insert(&role, &role_data);
    }

    // Revoke role from an address: Can only be done by the role admin
    pub fn revoke_role(&mut self, role: Vec<u8>, account: AccountId) {
        let caller: AccountId = env::predecessor_account_id();
        let admin_role: Vec<u8> = self.get_role_admin(role.clone());
        let has_admin_role: bool = self.has_role(admin_role, caller);

        if !has_admin_role {
            env::panic_str("grant_role: sender must be an admin");
        }

        let account_has_role: bool = self.has_role(role.clone(), account.clone());
        if !account_has_role {
            env::panic_str("grant_role: account does not have the role");
        }

        let mut role_data: RoleData = self.roles.get(&role).unwrap();
        role_data
            .members
            .retain(|addr: &AccountId| addr != &account);

        self.roles.insert(&role, &role_data);
    }
}
