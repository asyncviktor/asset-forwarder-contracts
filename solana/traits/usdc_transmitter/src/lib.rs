use anchor_lang::prelude::*;

declare_id!("CCTPmbSD7gX1bxKPAmg77w8oFzNFpaQiQUWD43TKaecd");

#[program]
pub mod usdc_transmitter {
    use super::*;
}

#[account]
pub struct MessageTransmitter {
    pub owner: Pubkey,
    pub pending_owner: Pubkey,
    pub attester_manager: Pubkey,
    pub pauser: Pubkey,
    pub paused: bool,
    pub local_domain: u32,
    pub version: u32,
    pub signature_threshold: u32,
    pub enabled_attesters: Pubkey,
    pub max_message_body_size: u64,
    pub next_available_nonce: u64,
}
