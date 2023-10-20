use std::str::FromStr;

use crate::{
    constants::{ADMIN_ROLE, PAUSER, RESOURCE_SETTER},
    types::{ForwarderBalances, RoleData},
};

use crate::types::Bytes32;
use near_sdk::{
    borsh::{self, BorshDeserialize, BorshSerialize},
    collections::UnorderedMap,
    env,
    json_types::U128,
    near_bindgen, AccountId, PanicOnDefault,
};

#[near_bindgen]
#[derive(BorshSerialize, BorshDeserialize, PanicOnDefault)]
pub struct AssetForwarder {
    // chain_id of this chain
    pub chain_id: String,
    // keccak256(bytes(router_middleware_address))
    pub router_middleware_base: Bytes32,
    // address of gateway contract on this chain
    pub gateway: AccountId,
    // native_token
    pub native_token: AccountId,
    // deposit nonce counter
    pub deposit_nonce: U128,
    // hash -> is_executed?
    pub execute_record: UnorderedMap<Bytes32, bool>,
    // mapping to store roles for access control
    pub roles: UnorderedMap<Vec<u8>, RoleData>,
    // bool suggesting if the contract is paused
    pub paused: bool,
    // deposit lock for reentrancy check
    pub deposit_lock: bool,
    // relay lock for reentrancy check
    pub relay_lock: bool,
    // deposit info lock for reentrancy check
    pub deposit_info_lock: bool,
    // deposit with message lock for reentrancy check
    pub deposit_with_message_lock: bool,
    // relay_with_message_lock for reentrancy check
    pub relay_with_message_lock: bool,
    // forwarder + token => balance
    pub forwarder_balances: UnorderedMap<ForwarderBalances, U128>,
    // forwarder withdraw refund lock
    pub forwarder_withdraw_refund_lock: bool,
}

#[near_bindgen]
impl AssetForwarder {
    #[init]
    pub fn new(chain_id: String, router_middleware_base: String, gateway: AccountId) -> Self {
        let mut contract: AssetForwarder = Self {
            chain_id,
            router_middleware_base: env::keccak256(router_middleware_base.as_bytes())
                .try_into()
                .unwrap(),
            gateway,
            native_token: AccountId::from_str("native").unwrap(),
            deposit_nonce: U128::from(0),
            execute_record: UnorderedMap::new(b'p'),
            roles: UnorderedMap::new(b'r'),
            paused: false,
            deposit_lock: false,
            relay_lock: false,
            forwarder_balances: UnorderedMap::new(b'b'),
            forwarder_withdraw_refund_lock: false,
            deposit_with_message_lock: false,
            deposit_info_lock: false,
            relay_with_message_lock: false,
        };

        let members: Vec<AccountId> = vec![env::predecessor_account_id()];
        let admin_role_data: RoleData = RoleData {
            members: members.clone(),
            admin_role: ADMIN_ROLE.to_vec(),
        };

        let resource_setter_data: RoleData = RoleData {
            members: members.clone(),
            admin_role: ADMIN_ROLE.to_vec(),
        };

        let pauser_data: RoleData = RoleData {
            members,
            admin_role: ADMIN_ROLE.to_vec(),
        };

        contract
            .roles
            .insert(&ADMIN_ROLE.to_vec(), &admin_role_data);
        contract
            .roles
            .insert(&RESOURCE_SETTER.to_vec(), &resource_setter_data);
        contract.roles.insert(&PAUSER.to_vec(), &pauser_data);

        contract
    }

    #[private]
    #[init(ignore_state)]
    pub fn migrate() -> Self {
        let old_state: AssetForwarder = env::state_read().expect("failed");
        let contract: AssetForwarder = Self {
            chain_id: old_state.chain_id,
            router_middleware_base: old_state.router_middleware_base,
            gateway: old_state.gateway,
            deposit_nonce: old_state.deposit_nonce,
            execute_record: old_state.execute_record,
            native_token: old_state.native_token,
            roles: old_state.roles,
            paused: old_state.paused,
            deposit_lock: old_state.deposit_lock,
            relay_lock: old_state.relay_lock,
            forwarder_balances: old_state.forwarder_balances,
            forwarder_withdraw_refund_lock: old_state.forwarder_withdraw_refund_lock,
            deposit_with_message_lock: old_state.deposit_with_message_lock,
            deposit_info_lock: old_state.deposit_info_lock,
            relay_with_message_lock: old_state.relay_with_message_lock,
        };
        contract
    }
}
