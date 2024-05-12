use crate::_keccak256;
use anchor_lang::prelude::*;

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
        let len = 8 + 32 + 16 + 32 + 32 + 32 + 32;
        let mut output = vec![0u8; len];
        output[0..8].copy_from_slice(&self.amount.to_le_bytes());
        let mut offset = 8;
        output[offset..offset + self.src_chain_id.len()].copy_from_slice(&self.src_chain_id);
        offset += self.src_chain_id.len();
        output[offset..offset + 16].copy_from_slice(&self.deposit_id.to_le_bytes());
        offset += 16;
        output[offset..offset + 32].copy_from_slice(&dst_token.as_ref());
        offset += 32;
        output[offset..offset + 32].copy_from_slice(&recipient.as_ref());
        offset += 32;
        // program_id + program_account = [u8; 64]
        output[offset..offset + 32].copy_from_slice(&program_id.as_ref());
        offset += 32;
        output[offset..offset + 32].copy_from_slice(&program_account.as_ref());
        Ok(_keccak256(&output))
    }
}

#[derive(AnchorSerialize, AnchorDeserialize)]
pub struct RelayDataMessage {
    pub handler_program: Pubkey,
    pub handler_account: Pubkey,
    pub recipient: Pubkey,
    pub dst_token: Pubkey, // token mint
    pub src_chain_id: [u8; 32],
    pub amount: u64,
    pub deposit_id: u128,
    pub decimals: Option<u8>,
}

impl RelayDataMessage {
    pub fn get_msg_hash(
        &self,
        program_id: &Pubkey,
        program_account: &Pubkey,
        remaining_accounts: &[AccountInfo<'_>],
    ) -> Result<[u8; 32]> {
        let len = 8 + 32 + 16 + 32 + 32 + 32 + 32 + 32 + 32 + remaining_accounts.len() * 32;
        let mut output = vec![0u8; len];
        output[0..8].copy_from_slice(&self.amount.to_le_bytes());
        let mut offset = 8;
        output[offset..offset + self.src_chain_id.len()].copy_from_slice(&self.src_chain_id);
        offset += self.src_chain_id.len();
        output[offset..offset + 16].copy_from_slice(&self.deposit_id.to_le_bytes());
        offset += 16;
        output[offset..offset + 32].copy_from_slice(&self.dst_token.as_ref());
        offset += 32;
        // recipient info: handler_program_id + handler_account = [u8; 64]
        output[offset..offset + 32].copy_from_slice(&self.handler_program.as_ref());
        offset += 32;
        output[offset..offset + 32].copy_from_slice(&self.handler_account.as_ref());
        offset += 32;
        output[offset..offset + 32].copy_from_slice(&self.recipient.as_ref());
        offset += 32;
        // add remaining account
        for i in 0..remaining_accounts.len() {
            let acc = remaining_accounts[i].key().to_bytes().to_vec();
            output[offset..offset + acc.len()].copy_from_slice(acc.as_slice());
            offset += acc.len();
        }
        // program_id + program_account = [u8; 64]
        output[offset..offset + 32].copy_from_slice(&program_id.as_ref());
        offset += 32;
        output[offset..offset + 32].copy_from_slice(&program_account.as_ref());
        Ok(_keccak256(&output))
    }
}
