use anchor_lang::prelude::*;

/// Event emitted when the contract receives ack for corresponding isend
#[event]
pub struct FundsDepositedUSDC {
    pub partner_id: u64,
    pub amount: u64,
    pub usdc_nonce: u64,
    pub dst_chain_id_bytes: Pubkey,
    pub recipient: Pubkey,
}
