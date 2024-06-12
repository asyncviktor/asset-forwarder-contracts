use anchor_lang::prelude::*;

// NOTE: Need To Remove, Atrr Which Is Not Required Or Can Be Fetch From Instruction Data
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
    pub packet: Pubkey,
}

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
pub struct FundsPaid {
    pub message_hash: [u8; 32],
    pub forwarder: Pubkey,
    pub nonce: u128,
    pub deposit_id: u128,
    pub src_chain_id: String,
    pub dest_token: Pubkey,
    pub dest_amount: u64,
    pub forwarder_router_address: String,
}

#[event]
pub struct FundsPaidWithMessage {
    pub message_hash: [u8; 32],
    pub forwarder: Pubkey,
    pub nonce: u128,
    pub deposit_id: u128,
    pub exec_flag: bool,
    pub exec_data: Vec<u8>,
    pub src_chain_id: String,
    pub dest_token: Pubkey,
    pub dest_amount: u64,
    pub forwarder_router_address: String,
}

#[event]
pub struct DepositInfoUpdate {
    pub src_token: Pubkey,
    pub fee_amount: u64,
    pub deposit_id: u128,
    pub event_nonce: u128,
    pub initiate_withdrawal: bool,
    pub depositor: Pubkey,
}
