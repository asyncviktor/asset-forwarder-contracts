use crate::_get_str_from_account_id;
use crate::error::GatewayError;
use anchor_lang::prelude::*;
use ethabi_solana::ethereum_types_solana::{H160, U256};
use ethabi_solana::{encode, Token};

pub type Bytes32 = [u8; 32];
pub type Bytes20 = [u8; 20];
pub type Bytes = Vec<u8>;

#[derive(AnchorSerialize, AnchorDeserialize)]
pub struct DepositData {
    pub partner_id: u64,
    pub amount: u64,
    pub dest_amount: u128,
    pub src_token: Pubkey,
    pub refund_recipient: Pubkey,
    pub dest_chain_id_bytes: [u8; 32],
}
