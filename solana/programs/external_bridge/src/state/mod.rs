use anchor_lang::prelude::*;

#[account]
#[derive(Default)]
pub struct ExternalBridgeAccount {
    pub paused: bool,
    pub self_bump: u8,
    pub usdc_token: Pubkey,
    pub cctp_program: Pubkey,
    pub owner: Pubkey,
}

impl ExternalBridgeAccount {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 1 + 1 + 32 + 32 + 32;
}

#[account]
pub struct DstDetails {
    pub forwarding_fee: u64,
    pub domain: u32,
    pub self_bump: u8,
}

impl DstDetails {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 8 + 4 + 1;
}
