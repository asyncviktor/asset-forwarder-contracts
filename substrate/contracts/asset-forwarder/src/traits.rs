pub use crate::types::{Bytes, DepositData, RelayData, RelayDataMessage, Result};
use ink::prelude::string::String;
use ink::primitives::AccountId;

#[cfg(feature = "asset-forwarder-trait")]
#[ink::trait_definition]
pub trait AssetForwarderTrait {
    #[ink(message, payable, selector = 0x6022c00b)]
    fn i_deposit_info_update(
        &mut self,
        src_token: AccountId,
        fee_amount: u128,
        deposit_id: u128,
        initiate_withdrawal: bool,
    ) -> Result<u128>;

    #[ink(message, payable, selector = 0xb82eb775)]
    fn i_deposit(
        &mut self,
        deposit_data: DepositData,
        dst_token: Bytes,
        recipient: Bytes,
    ) -> Result<u128>;

    #[ink(message, payable, selector = 0x8df3c14b)]
    fn i_deposit_message(
        &mut self,
        deposit_data: DepositData,
        dst_token: Bytes,
        recipient: Bytes,
        message: Bytes,
    ) -> Result<u128>;

    #[ink(message, payable, selector = 0x0d84373f)]
    fn i_relay(&mut self, relay_data: RelayData, forwarder_router_address: String) -> Result<u128>;

    #[ink(message, payable, selector = 0x65d1672b)]
    fn i_relay_message(
        &mut self,
        relay_data: RelayDataMessage,
        forwarder_router_address: String,
    ) -> Result<u128>;
}
