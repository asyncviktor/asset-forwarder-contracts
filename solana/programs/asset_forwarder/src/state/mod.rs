use anchor_lang::prelude::*;

use crate::Bytes32;

#[account]
#[derive(Default)]
pub struct AssetForwarderAccount {
    // chain_id of this chain
    pub chain_id: String, // size: 4 + 30 = 34 // max length 30
    // keccak256(bytes(router_middleware_address))
    pub router_middleware_base: Bytes32,
    // address of gateway contract on this chain
    pub gateway: Pubkey,
    // deposit nonce counter
    pub deposit_nonce: u128,
    // bool suggesting if the contract is paused
    pub paused: bool,
    // used for signing, managing funds
    pub authority: Pubkey, // size:32
}

impl AssetForwarderAccount {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 34 + 32 + 32 + 16 + 1 + 32;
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

#[account]
pub struct DstDetails {
    pub forwarding_fee: u64,
    pub domain:  u32
}

impl DstDetails {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 8 + 4;
}

#[account]
pub struct MessageHashBin {}

impl MessageHashBin {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8;
}
