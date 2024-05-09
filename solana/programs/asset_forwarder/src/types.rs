use crate::error::AssetForwarderError;
use anchor_lang::prelude::*;
use sha3::{Digest, Keccak256};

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
    pub decimals: Option<u8>,
}

#[derive(AnchorSerialize, AnchorDeserialize)]
pub struct RelayData {
    pub amount: u64,
    pub src_chain_id: [u8; 32],
    pub deposit_id: u128,
    pub is_recipient_pda: bool,
    pub decimals: Option<u8>,
}

impl RelayData {
    pub fn get_msg_hash(
        &self,
        program_id: &Pubkey,
        program_account: &Pubkey,
        recipient: &Pubkey,
        dst_token: &Pubkey,
    ) -> Result<[u8; 32]> {
        let len = 8 + 32 + 16 + 2 + 32 + 32 + 32 + 32 + 1;
        let mut output = vec![0u8; len];
        output[0..8].copy_from_slice(&self.amount.to_be_bytes());
        let mut offset = 8;
        output[offset..offset + self.src_chain_id.len()].copy_from_slice(&self.src_chain_id);
        offset += self.src_chain_id.len();
        output[offset..offset + 16].copy_from_slice(&self.deposit_id.to_be_bytes());
        offset += 16;
        output[offset..offset + 32].copy_from_slice(&dst_token.as_ref());
        offset += 32;
        output[offset..offset + 1].copy_from_slice(&self.is_recipient_pda.try_to_vec().unwrap());
        offset += 1;
        output[offset..offset + 32].copy_from_slice(&recipient.as_ref());
        offset += 32;
        // program_id + program_account = [u8; 64]
        output[offset..offset + 32].copy_from_slice(&program_id.as_ref());
        offset += 32;
        output[offset..offset + 32].copy_from_slice(&program_account.as_ref());

        let msg_hash = keccak256(&output).try_into();
        if msg_hash.is_err() {
            return Err(AssetForwarderError::MessageHashCalculateError.into());
        }
        Ok(msg_hash.unwrap())
    }
}

pub fn keccak256(input: &Vec<u8>) -> Bytes32 {
    let mut hasher = Keccak256::new();
    hasher.update(input);
    let result = hasher.finalize();
    result.into()
}

#[derive(AnchorSerialize, AnchorDeserialize)]
pub struct RelayDataMessage {
    pub amount: u64,
    pub src_chain_id: [u8; 32],
    pub deposit_id: u128,
    pub is_recipient_pda: bool,
    pub decimals: Option<u8>,
}

impl RelayDataMessage {
    pub fn get_msg_hash(
        &self,
        program_id: &Pubkey,
        program_account: &Pubkey,
        recipient: &Pubkey,
        dst_token: &Pubkey,
        handler_program: &Pubkey,
        handler_account: &Pubkey,
    ) -> Result<[u8; 32]> {
        let len = 8 + 32 + 16 + 2 + 32 + 32 + 32 + 32 + 32 + 32;
        let mut output = vec![0u8; len];
        output[0..8].copy_from_slice(&self.amount.to_be_bytes());
        let mut offset = 8;
        output[offset..offset + self.src_chain_id.len()].copy_from_slice(&self.src_chain_id);
        offset += self.src_chain_id.len();
        output[offset..offset + 16].copy_from_slice(&self.deposit_id.to_be_bytes());
        offset += 16;
        output[offset..offset + 32].copy_from_slice(&dst_token.as_ref());
        offset += 32;
        // recipient info
        output[offset..offset + 1].copy_from_slice(&self.is_recipient_pda.try_to_vec().unwrap());
        offset += 1;
        output[offset..offset + 32].copy_from_slice(&recipient.as_ref());
        offset += 32;
        // handler_program_id + handler_account = [u8; 64]
        output[offset..offset + 32].copy_from_slice(&handler_program.as_ref());
        offset += 32;
        output[offset..offset + 32].copy_from_slice(&handler_account.as_ref());
        offset += 32;
        // program_id + program_account = [u8; 64]
        output[offset..offset + 32].copy_from_slice(&program_id.as_ref());
        offset += 32;
        output[offset..offset + 32].copy_from_slice(&program_account.as_ref());
        let msg_hash = keccak256(&output).try_into();
        if msg_hash.is_err() {
            return Err(AssetForwarderError::MessageHashCalculateError.into());
        }
        Ok(msg_hash.unwrap())
    }
}
