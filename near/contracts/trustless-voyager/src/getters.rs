use crate::{
    constants::*,
    contract::*,
    types::{Bytes32, ForwarderBalances, RoleData},
};
use near_sdk::{env, json_types::U128, near_bindgen, AccountId};

#[near_bindgen]
impl Voyager {
    pub fn get_contract_version(&self) -> String {
        CONTRACT_VERSION.to_string()
    }

    pub fn get_contract_name(&self) -> String {
        CONTRACT_NAME.to_string()
    }

    pub fn get_chain_id(&self) -> String {
        self.chain_id.clone()
    }

    pub fn get_router_middleware_base(&self) -> Bytes32 {
        self.router_middleware_base.clone()
    }

    pub fn get_gateway(&self) -> AccountId {
        self.gateway.clone()
    }

    pub fn get_deposit_nonce(&self) -> U128 {
        self.deposit_nonce.clone()
    }

    pub fn get_execute_record(&self, message_hash: Bytes32) -> bool {
        self.execute_record.get(&message_hash).unwrap_or(false)
    }

    pub fn is_paused(&self) -> bool {
        self.paused.clone()
    }

    pub fn get_deposit_fee(&self) -> U128 {
        self.deposit_fee.clone()
    }

    pub fn get_relay_fee(&self) -> U128 {
        self.relay_fee.clone()
    }

    pub fn get_forwarder_balance(&self, forwarder: AccountId, token: AccountId) -> U128 {
        self.forwarder_balances
            .get(&ForwarderBalances { forwarder, token })
            .unwrap_or(U128::from(0))
    }

    pub fn get_all_forwarder_balance(&self, forwarder: AccountId) -> Vec<(AccountId, U128)> {
        let mut result: Vec<(AccountId, U128)> = Vec::new();
        let prefix: &[u8] = forwarder.as_bytes();

        let mut iter = self.forwarder_balances.iter();

        while let Some((key, value)) = iter.next() {
            // Check if the key starts with the given `forwarder` prefix
            if key.forwarder.as_bytes().starts_with(&prefix) {
                result.push((key.token, value));
            }
        }

        result
    }

    // get if an account has a specific role
    pub fn has_role(&self, role: Vec<u8>, account: AccountId) -> bool {
        let is_role_data: Option<RoleData> = self.roles.get(&role);
        if is_role_data.is_none() {
            return false;
        }
        let role_data: RoleData = is_role_data.unwrap();
        role_data.members.contains(&account)
    }

    // get the admin role for a role
    pub fn get_role_admin(&self, role: Vec<u8>) -> Vec<u8> {
        let is_role_data: Option<RoleData> = self.roles.get(&role);
        if is_role_data.is_none() {
            env::panic_str("get_role_admin: role is not present");
        }
        is_role_data.unwrap().admin_role.clone()
    }
}
