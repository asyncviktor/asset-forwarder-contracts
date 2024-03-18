use anchor_lang::prelude::*;

/// Event emitted when a request created to dst chain
#[event]
pub struct FundsDeposited {
    pub partner_id: u64,
    pub amount: u64,
    pub dest_chain_id_bytes: [u8; 32],
    pub dest_amount: u128,
    pub deposit_id: u128,
    pub src_token: Pubkey,
    pub recipient: Vec<u8>,
    pub depositor: Pubkey,
    pub dest_token: Vec<u8>,
}

/// Event emitted when the chain receive message from other src chain
#[event]
pub struct FundsDepositedWithMessage {
    pub partner_id: u64,
    pub amount: u64,
    pub dest_chain_id_bytes: [u8; 32],
    pub dest_amount: u128,
    pub deposit_id: u128,
    pub src_token: Pubkey,
    pub recipient: Vec<u8>,
    pub depositor: Pubkey,
    pub dest_token: Vec<u8>,
    pub message: Vec<u8>,
}

/// Event emitted when the contract receives ack for corresponding isend
#[event]
pub struct FundsDepositedUSDC {
    pub partner_id: u64,
    pub amount: u64,
    pub usdc_nonce: u128,
    pub dst_domain: u32,
    pub src_token: Pubkey,
    pub recipient: [u8; 32],
    pub depositor: Pubkey,
}
