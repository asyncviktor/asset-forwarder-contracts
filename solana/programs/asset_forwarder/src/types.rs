use crate::error::AssetForwarderError;
use anchor_lang::prelude::*;
use ethabi_solana::ethereum_types_solana::U256;
use ethabi_solana::{encode, Token};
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
    pub decimals: Option<u8>,
}

impl RelayData {
    pub fn get_msg_hash(
        &self,
        program_id: &Pubkey,
        program_account: &Pubkey,
        recipient_ata: &Pubkey,
        dst_token_program: &Pubkey,
        dst_token: &Pubkey,
    ) -> Result<[u8; 32]> {
        let amount_token: Token = Token::Uint(U256::from(u128::from(self.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(self.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(self.deposit_id)));
        let dest_program_token: Token = Token::Bytes(dst_token_program.as_ref().to_vec());
        let dest_token: Token = Token::Bytes(dst_token.as_ref().to_vec());
        let recipient_token: Token = Token::Bytes(recipient_ata.as_ref().to_vec());
        let contract_program_id_token: Token = Token::Bytes(program_id.as_ref().to_vec());
        let contract_account_token = Token::Bytes(program_account.as_ref().to_vec());

        let encoded_data = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_program_token,
            dest_token,
            recipient_token,
            contract_program_id_token,
            contract_account_token,
        ]);
        let msg_hash = keccak256(&encoded_data).try_into();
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
    pub decimals: Option<u8>,
    pub message: Vec<u8>,
}

impl RelayDataMessage {
    pub fn get_msg_hash(
        &self,
        program_id: &Pubkey,
        program_account: &Pubkey,
        recipient_ata: &Pubkey,
        dst_token_program: &Pubkey,
        dst_token: &Pubkey,
        handler_program: &Pubkey,
        handker_token: &Pubkey,
    ) -> Result<[u8; 32]> {
        let amount_token: Token = Token::Uint(U256::from(u128::from(self.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(self.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(self.deposit_id)));
        let dest_program_token: Token = Token::Bytes(dst_token_program.as_ref().to_vec());
        let dest_token: Token = Token::Bytes(dst_token.as_ref().to_vec());
        let recipient_token: Token = Token::Bytes(recipient_ata.as_ref().to_vec());
        let contract_program_id_token: Token = Token::Bytes(program_id.as_ref().to_vec());
        let contract_account_token = Token::Bytes(program_account.as_ref().to_vec());
        let handler_program: Token = Token::Bytes(handler_program.as_ref().to_vec());
        let handker_token: Token = Token::Bytes(handker_token.as_ref().to_vec());
        let message_token: Token = Token::Bytes(self.message.clone());

        let encoded_data = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_program_token,
            dest_token,
            recipient_token,
            contract_program_id_token,
            contract_account_token,
            handler_program,
            handker_token,
            message_token,
        ]);
        let msg_hash = keccak256(&encoded_data).try_into();
        if msg_hash.is_err() {
            return Err(AssetForwarderError::MessageHashCalculateError.into());
        }
        Ok(msg_hash.unwrap())
    }
}
