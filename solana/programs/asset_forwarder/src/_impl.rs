use crate::{AssetForwarderError, PacketAccount};
use anchor_lang::prelude::*;

////////////////////////////////////////////////////////////////////////////////////////
/// Impl PacketAccount
////////////////////////////////////////////////////////////////////////////////////////

impl PacketAccount {
    pub const SIZE: usize = 10240;

    pub fn set_creator(&mut self, creator: Pubkey) {
        let creator = creator.to_bytes();
        self.data[0..32].copy_from_slice(&creator);
    }

    pub fn get_creator(&self) -> Pubkey {
        Pubkey::try_from_slice(&self.data[0..32]).unwrap()
    }

    pub fn packet_len(&self) -> usize {
        u32::from_le_bytes(self.data[32..36].try_into().unwrap()) as usize
    }

    pub(crate) fn append_packet(&mut self, new_packet: Vec<u8>) {
        let packet_offset = 32;
        let packet_len = new_packet.len();
        // Update packet length
        self.data[packet_offset..packet_offset + 4]
            .copy_from_slice(&(packet_len as u32).to_le_bytes());
        // Update packet data
        self.data[packet_offset + 4..packet_offset + 4 + packet_len].copy_from_slice(&new_packet);
    }

    // to exclusive
    pub(crate) fn update_packet(&mut self, slice: Vec<u8>, from: u64, to: u64) -> Result<()> {
        if (to as usize) > self.data.len() {
            return Err(AssetForwarderError::OverFlow.into());
        }
        let packet_len = self.packet_len();
        if (to as usize) > packet_len {
            self.data[32..32 + 4].copy_from_slice(&(to as u32).to_le_bytes());
        }
        // Update packet data
        self.data[(from + 36) as usize..(to + 36) as usize].copy_from_slice(&slice);
        Ok(())
    }

    pub fn get_packet(&mut self) -> Vec<u8> {
        let packet_offset = 32;
        let packet_len = self.packet_len();
        self.data[packet_offset + 4..packet_offset + 4 + packet_len].to_vec()
    }

    pub fn get_packet_slice(&self, from: usize, to: usize) -> Vec<u8> {
        let packet_offset = 32 + 4;
        self.data[packet_offset + from..packet_offset + to].to_vec()
    }
}
