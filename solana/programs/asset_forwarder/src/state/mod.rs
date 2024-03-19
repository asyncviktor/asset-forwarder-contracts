use anchor_lang::prelude::*;

use crate::Bytes32;

#[account]
#[derive(Default)]
pub struct AssetForwarderAccount {
    // chain_id of this chain
    pub chain_id: String, // size: 8 + 32 = 40
    // keccak256(bytes(router_middleware_address))
    pub router_middleware_base: Bytes32,
    // address of gateway contract on this chain
    pub gateway: Pubkey,
    // deposit nonce counter
    pub deposit_nonce: u128,
    // // hash -> is_executed?
    // execute_record: Mapping<Bytes32, bool>,
    // bool suggesting if the contract is paused
    pub paused: bool,
    // used for signing, managing funds
    pub authority: Pubkey, // size:32
}

impl AssetForwarderAccount {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 40 + 32 + 32 + 32 + 32 + 1 + 32;
}

#[account]
pub struct State {}

impl State {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8;
}

#[account]
pub struct Balance {}

impl Balance {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8;
}

#[account]
#[derive(Default)]
pub struct RoleAccount {}

impl RoleAccount {
    pub const SIZE: usize = 8;
}

#[account]
#[derive(Default)]
pub struct MessageSentEventData {}

impl MessageSentEventData {
    pub const SIZE: usize = 8 + 100;
}
