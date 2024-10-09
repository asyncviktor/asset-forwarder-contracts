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

#[event]
pub struct UpdatedPause {
    pub pause: bool,
}

#[event]
pub struct DstDetailsUpdated {
    pub dst_chain_id_bytes: Pubkey,
    pub forwarding_fee: u64,
}

#[event]
pub struct DstDetailsRemoved {
    pub dst_chain_id_bytes: Pubkey,
}

#[event]
pub struct OwnerUpdated {
    pub new_owner: Pubkey,
}
