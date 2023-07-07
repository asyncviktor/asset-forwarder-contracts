use crate::{
    constants::{PAUSER, RESOURCE_SETTER},
    contract::*,
    types::{ForwarderBalances, RoleData},
};
use near_sdk::{env, json_types::U128, near_bindgen, AccountId};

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

    pub(crate) fn reset_all_forwarder_balance(&mut self, forwarder: AccountId) {
        let prefix: &[u8] = forwarder.as_bytes();
        let mut keys: Vec<ForwarderBalances> = vec![];

        let mut iter = self.forwarder_balances.iter();

        while let Some((key, _value)) = iter.next() {
            // Check if the key starts with the given `forwarder` prefix
            if key.forwarder.as_bytes().starts_with(&prefix) {
                keys.push(key);
            }
        }

        for i in 0..keys.len() {
            self.forwarder_balances.remove(&keys[i]);
        }
    }

    pub(crate) fn add_forwarder_balance(
        &mut self,
        forwarder: AccountId,
        token: AccountId,
        amount: U128,
    ) {
        let key: ForwarderBalances = ForwarderBalances { forwarder, token };
        let amt: U128 = self.forwarder_balances.get(&key).unwrap_or(U128::from(0));
        let final_amt: U128 = U128::from(amt.0 + amount.0);
        self.forwarder_balances.insert(&key, &final_amt);
    }

    pub fn set_relay_fee(&mut self, relay_fee: U128) {
        if !self.has_role(RESOURCE_SETTER.to_vec(), env::predecessor_account_id()) {
            env::panic_str("set_relay_fee: only resource setter");
        }

        self.relay_fee = relay_fee;
    }

    pub(crate) fn set_deposit_lock(&mut self) {
        self.deposit_lock = !self.deposit_lock;
    }

    pub(crate) fn set_relay_lock(&mut self) {
        self.relay_lock = !self.relay_lock;
    }

    pub(crate) fn set_forwarder_withdraw_refund_lock(&mut self) {
        self.forwarder_withdraw_refund_lock = !self.forwarder_withdraw_refund_lock;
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
