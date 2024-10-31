#![cfg_attr(not(feature = "std"), no_std, no_main)]

mod tests;
mod types;

#[ink::contract]
pub mod message_handler {
    use crate::types::types::{Bytes, Error};
    use crate::types::types::{Bytes32, Result};
    use asset_forwarder::traits::{AssetForwarderTrait, DepositData};
    use ethabi::encode;
    use ink::codegen::TraitCallBuilder;
    use ink::env::debug_println;
    use ink::prelude::format;
    use ink::prelude::vec;
    use ink::storage::Mapping;
    use message_handler_trait::MessageHandlerTrait;

    /// Defines the storage of your contract.
    /// Add new fields to the below struct in order
    /// to add new static storage fields to your contract.
    #[ink(storage)]
    pub struct MessageHandler {
        /// contract owner
        pub owner: AccountId,
        /// asset forwarder address
        pub asset_forwarder: ink::contract_ref!(AssetForwarderTrait),
        /// token -> balance
        pub token_balance: Mapping<AccountId, u128>,
    }

    impl MessageHandler {
        #[ink(constructor)]
        pub fn new(asset_forwarder_address: AccountId) -> Self {
            Self {
                owner: Self::env().caller(),
                asset_forwarder: asset_forwarder_address.into(),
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
            let builder = self.asset_forwarder.call_mut();
            let res = builder
                .i_deposit(deposit_data, dst_token, recipient)
                .call_v1()
                .transferred_value(self.env().transferred_value())
                .invoke();
            if res.is_err() {
                return Err(Error::GenericError(format!("{:?}", res.unwrap_err())));
            }
            Ok(res.unwrap())
        }

        #[ink(message, payable)]
        pub fn i_deposit_message(
            &mut self,
            deposit_data: DepositData,
            dst_token: Bytes,
            recipient: Bytes,
        ) -> Result<u128> {
            let message = encode(&vec![]);
            let builder = self.asset_forwarder.call_mut();
            let res = builder
                .i_deposit_message(deposit_data, dst_token, recipient, message)
                .call_v1()
                .transferred_value(self.env().transferred_value())
                .invoke();
            if res.is_err() {
                return Err(Error::GenericError(format!("{:?}", res.unwrap_err())));
            }
            Ok(res.unwrap())
        }

        #[ink(message)]
        pub fn set_code_hash(&mut self, code_hash: Hash) {
            if self.env().caller() != self.owner {
                panic!("the caller is not the owner");
            }
            self.env().set_code_hash(&code_hash).unwrap_or_else(|err| {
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

        #[ink(message)]
        pub fn get_asset_forwarder_address(&self) -> AccountId {
            self.asset_forwarder.as_ref().clone()
        }
    }

    impl MessageHandlerTrait for MessageHandler {
        #[ink(message, payable, selector = 0xd3b1dcec)]
        fn handle_message(
            &mut self,
            token_sent: AccountId,
            amount: u128,
            _message: Bytes,
        ) -> Bytes {
            if self.env().caller() != self.asset_forwarder.as_ref().clone() {
                panic!("Invalid Caller");
            }
            let prev = self.get_token_balance(token_sent);
            self.token_balance
                .insert(token_sent, &(amount.checked_add(prev).unwrap()));
            vec![]
        }
    }
}
