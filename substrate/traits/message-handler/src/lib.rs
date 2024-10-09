#![cfg_attr(not(feature = "std"), no_std, no_main)]

use ink::{prelude::vec::Vec, primitives::AccountId};
type Bytes = Vec<u8>;

#[ink::trait_definition]
pub trait MessageHandlerTrait {
    #[ink(message, payable, selector = 0xd3b1dcec)]
    fn handle_message(&mut self, token_sent: AccountId, amount: u128, message: Bytes) -> Bytes;
}
