use crate::Bytes32;
use anchor_lang::prelude::*;

#[account]
#[derive(Default)]
pub struct AssetForwarderAccount {
    // chain_id of this chain
    pub chain_id: String, // size: 4 + 40 = 44 // max length 30
    // keccak256(bytes(router_middleware_address))
    pub router_middleware_base: Bytes32,
    // address of gateway contract on this chain
    pub gateway_authority: Pubkey,
    // deposit nonce counter
    pub deposit_nonce: u128,
    // bool suggesting if the contract is paused
    pub paused: bool,
    pub authority_bump: u8,
    pub vault_bump: u8,
    pub asset_forwarder_bump: u8,
}

impl AssetForwarderAccount {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 44 + 32 + 32 + 16 + 1 + (3 * 1);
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
pub struct MessageHashBin {}

impl MessageHashBin {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8;
}

#[account(zero_copy)]
#[repr(C)]
pub struct PacketAccount {
    // 10232 = 10240 - 8 (account desciminator)
    pub data: [u8; 10232],
    // stored in-order in data
    // pub creator: PubKey,
    // pub packet: Vec<u8>,
}

#[account()]
// #[repr(C)]
pub struct IRelayMessageExecution {
    pub creator: Pubkey, // to avoid misue of account creator args
    pub packet_pub_key: Pubkey,
    pub handler_program_pub_key: Pubkey,
    pub handler_account_pub_key: Pubkey,
    pub recipient: Pubkey,
    pub dst_token: Pubkey,
    pub remaining_accounts_pub_keys: Vec<Pubkey>, // max 10 pub key
    pub copied_till: u64,
    pub amount: u64,
    pub deposit_id: u128,
    pub decimals: Option<u8>,
    pub src_chain_id: [u8; 32],
    pub msg_hash: [u8; 32],
}

impl IRelayMessageExecution {
    pub const SIZE: usize = 8 + (6 * 32) + (10 * 32) + 8 + 8 + 16 + 2 + 32 + 32; // 587
}
