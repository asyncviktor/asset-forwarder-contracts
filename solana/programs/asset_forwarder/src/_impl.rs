use crate::{AssetForwarderError, IRelayMessageExecution, PacketAccount};
use anchor_lang::prelude::*;

////////////////////////////////////////////////////////////////////////////////////////
/// Impl IRelayMessageExecution
////////////////////////////////////////////////////////////////////////////////////////

impl IRelayMessageExecution {
    pub(crate) fn set_args(&mut self, src_chain_id: [u8; 32], amount: u64, deposit_id: u128) {
        self.args[0..32].copy_from_slice(&src_chain_id);
        self.args[32..40].copy_from_slice(&amount.to_le_bytes());
        self.args[40..56].copy_from_slice(&deposit_id.to_le_bytes());
    }

    pub(crate) fn set_remaining_accounts(&mut self, remaining_accounts: &[AccountInfo]) {
        let mut offset = 0;
        self.remaining_accounts_pub_keys[offset..offset + 4]
            .copy_from_slice(&(remaining_accounts.len() as u32).to_le_bytes());
        offset += 4;
        for acc in remaining_accounts {
            self.remaining_accounts_pub_keys[offset..offset + 32]
                .copy_from_slice(acc.key().as_ref());
            offset += 32;
        }
    }

    pub fn src_chain_id(&self) -> [u8; 32] {
        self.args[0..32].try_into().unwrap()
    }

    pub fn amount(&self) -> u64 {
        u64::from_le_bytes(self.args[32..40].try_into().unwrap())
    }

    pub fn deposit_id(&self) -> u128 {
        u128::from_le_bytes(self.args[40..56].try_into().unwrap())
    }

    pub fn get_remaining_accounts_len(&self) -> usize {
        u32::from_le_bytes(self.remaining_accounts_pub_keys[0..4].try_into().unwrap()) as usize
    }

    pub fn get_remaining_accounts(&self) -> Result<Vec<Pubkey>> {
        let mut remaining_accounts: Vec<Pubkey> = vec![];
        for idx in 0..self.get_remaining_accounts_len() {
            remaining_accounts.push(self.get_remaining_accounts_at(idx, false)?);
        }
        Ok(remaining_accounts)
    }

    pub fn get_remaining_accounts_at(&self, index: usize, validate_length: bool) -> Result<Pubkey> {
        if validate_length && index >= self.get_remaining_accounts_len() {
            return Err(AssetForwarderError::OverFlow.into());
        }
        Ok(Pubkey::new_from_array(
            self.remaining_accounts_pub_keys[4 + index * 32..4 + (index + 1) * 32]
                .try_into()
                .unwrap(),
        ))
    }
}

////////////////////////////////////////////////////////////////////////////////////////
/// Impl PacketAccount
////////////////////////////////////////////////////////////////////////////////////////

impl PacketAccount {
    pub const SIZE: usize = 10240;
    pub const PACKET_OFFSET: usize = 33;

    pub(crate) fn set_creator(&mut self, creator: Pubkey) {
        let creator = creator.to_bytes();
        self.data[0..32].copy_from_slice(&creator);
    }

    // Type: 1 => For iDepositMessage: Only Account Manager Can Delete Once Successfull Tx
    // Type: 2 => For iRelayMessage: Only Forwarder Can Delete It
    pub(crate) fn block(&mut self, block_type: u8) {
        self.data[32] = block_type;
    }

    pub(crate) fn is_block(&self) -> bool {
        self.data[32] != 0
    }

    pub(crate) fn block_type(&self) -> u8 {
        self.data[32]
    }

    pub fn get_creator(&self) -> Pubkey {
        Pubkey::try_from_slice(&self.data[0..32]).unwrap()
    }

    pub fn packet_len(&self) -> usize {
        u32::from_le_bytes(
            self.data[Self::PACKET_OFFSET..Self::PACKET_OFFSET + 4]
                .try_into()
                .unwrap(),
        ) as usize
    }

    pub(crate) fn append_packet(&mut self, new_packet: Vec<u8>) {
        let packet_len = new_packet.len();
        let before_packet_length = self.packet_len();
        // Update packet length
        self.data[Self::PACKET_OFFSET..Self::PACKET_OFFSET + 4]
            .copy_from_slice(&((before_packet_length + packet_len) as u32).to_le_bytes());
        // Update packet data
        self.data[Self::PACKET_OFFSET + 4 + before_packet_length
            ..Self::PACKET_OFFSET + 4 + before_packet_length + packet_len]
            .copy_from_slice(&new_packet);
    }

    // to exclusive
    pub(crate) fn update_packet(&mut self, slice: Vec<u8>, from: u64, to: u64) -> Result<()> {
        if (to as usize) > self.data.len() {
            return Err(AssetForwarderError::OverFlow.into());
        }
        let packet_len = self.packet_len();
        if (to as usize) > packet_len {
            self.data[Self::PACKET_OFFSET..Self::PACKET_OFFSET + 4]
                .copy_from_slice(&(to as u32).to_le_bytes());
        }
        // Update packet data
        self.data[(from + Self::PACKET_OFFSET as u64 + 4) as usize
            ..(to + Self::PACKET_OFFSET as u64 + 4) as usize]
            .copy_from_slice(&slice);
        Ok(())
    }

    pub fn get_packet(&mut self) -> Vec<u8> {
        let packet_len = self.packet_len();
        self.data[Self::PACKET_OFFSET + 4..Self::PACKET_OFFSET + 4 + packet_len].to_vec()
    }

    pub fn get_packet_slice(&self, from: usize, to: usize) -> Vec<u8> {
        self.data[Self::PACKET_OFFSET + 4 + from..Self::PACKET_OFFSET + 4 + to].to_vec()
    }
}
