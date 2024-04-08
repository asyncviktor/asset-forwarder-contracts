use anchor_lang::prelude::*;

#[account]
#[derive(Default)]
pub struct ExternalBridgeAccount {
    pub usdc_token: Pubkey,
    // bool suggesting if the contract is paused
    pub paused: bool,
    pub cctp_program: Pubkey,
    // used for signing, managing funds
    pub authority: Pubkey, // size:32
}

impl ExternalBridgeAccount {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 32 + 1 + 32 + 32;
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
pub struct DstDetails {
    pub forwarding_fee: u64,
    pub domain:  u32
}

impl DstDetails {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 8 + 4;
}
