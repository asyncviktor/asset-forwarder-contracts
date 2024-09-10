use crate::{AssetForwarderError, PacketAccount};
use anchor_lang::prelude::*;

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

    pub(crate) fn block(&mut self) {
        self.data[32] = 1;
    }

    pub(crate) fn is_block(&mut self) -> bool {
        self.data[32] == 1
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
