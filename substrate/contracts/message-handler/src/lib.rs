#![cfg_attr(not(feature = "std"), no_std, no_main)]

mod helper;
mod tests;
mod types;

#[ink::contract]
pub mod message_handler {
    use crate::helper::helper::{call_i_deposit, call_i_deposit_message, DepositData};
    use crate::types::types::{Bytes32, Result};

    use crate::types::types::Bytes;
    use ethabi::encode;
    use ink::env::debug_println;
    use ink::prelude::vec;
    use ink::storage::Mapping;

    /// Defines the storage of your contract.
    /// Add new fields to the below struct in order
    /// to add new static storage fields to your contract.
    #[ink(storage)]
    pub struct MessageHandler {
        /// contract owner
        pub owner: AccountId,
        /// asset forwarder address
        pub asset_forwarder_address: AccountId,
        /// token -> balance
        pub token_balance: Mapping<AccountId, u128>,
    }

    impl MessageHandler {
        #[ink(constructor)]
        pub fn new(asset_forwarder_address: AccountId) -> Self {
            Self {
                owner: Self::env().caller(),
                asset_forwarder_address,
                token_balance: Mapping::default(),
            }
        }

        #[ink(message, payable)]
        pub fn i_deposit(
            &mut self,
            deposit_data: DepositData,
            dst_token: Bytes,
            recipient: Bytes,
        ) -> Result<u128> {
            call_i_deposit(
                self.asset_forwarder_address,
                deposit_data,
                dst_token,
                recipient,
                self.env().transferred_value(),
            )
        }

        #[ink(message, payable)]
        pub fn i_deposit_message(
            &mut self,
            deposit_data: DepositData,
            dst_token: Bytes,
            recipient: Bytes,
        ) -> Result<u128> {
            let message = encode(&vec![]);
            call_i_deposit_message(
                self.asset_forwarder_address,
                deposit_data,
                dst_token,
                recipient,
                message,
                self.env().transferred_value(),
            )
        }

        #[ink(message, payable, selector = 0xd3b1dcec)]
        pub fn handle_message(
            &mut self,
            token_sent: AccountId,
            amount: u128,
            message: Bytes,
        ) -> Bytes {
            if self.env().caller() != self.asset_forwarder_address {
                panic!("Invalid Caller");
            }
            let prev = self.get_token_balance(token_sent);
            self.token_balance.insert(token_sent, &(amount + prev));
            vec![]
        }

        #[ink(message)]
        pub fn set_code(&mut self, code_hash: [u8; 32]) {
            if self.env().caller() != self.owner {
                panic!("the caller is not the owner");
            }
            ink::env::set_code_hash(&code_hash).unwrap_or_else(|err| {
                panic!(
                    "Failed to `set_code_hash` to {:?} due to {:?}",
                    code_hash, err
                )
            });
            ink::env::debug_println!("Switched code hash to {:?}.", code_hash);
        }

        #[ink(message)]
        pub fn get_token_balance(&self, token: AccountId) -> u128 {
            self.token_balance.get(token).unwrap_or_default()
        }

        /// Simply returns the contract's address.
        #[ink(message)]
        pub fn get_contract_address(&self) -> Bytes32 {
            debug_println!("{:?} timeout", self.env().block_timestamp());
            let address: AccountId = self.env().account_id();
            let byte_add: &Bytes32 = address.as_ref();
            byte_add.clone()
        }

        #[ink(message)]
        pub fn get_asset_forwarder_address(&self) -> AccountId {
            self.asset_forwarder_address
        }
    }
}
