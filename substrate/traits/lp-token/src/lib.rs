#![cfg_attr(not(feature = "std"), no_std, no_main)]

use core::option::Option;
use core::result::Result;
use ink::prelude::string::String;
use ink::{prelude::vec::Vec, primitives::AccountId};
use psp22::PSP22Error;

#[ink::trait_definition]
pub trait PSP22Mintable {
    #[ink(message, selector = 0xfc3c75d4)]
    fn mint(&mut self, to: AccountId, value: u128) -> Result<(), PSP22Error>;
}

#[ink::trait_definition]
pub trait PSP22Burnable {
    #[ink(message, selector = 0x1d3e58b5)]
    fn burn_from(&mut self, from: AccountId, value: u128) -> Result<(), PSP22Error>;
    /// Burns `value` tokens from the senders account.
    ///
    /// The selector for this message is `0x7a9da510` (first 4 bytes of `blake2b_256("PSP22Burnable::burn")`).
    ///
    /// # Events
    ///
    /// On success a `Transfer` event is emitted with `None` recipient.
    ///
    /// No-op if `value` is zero, returns success and no events are emitted.
    ///
    /// # Errors
    ///
    /// Reverts with `InsufficientBalance` if the `value` exceeds the caller's balance.
    #[ink(message)]
    fn burn(&mut self, value: u128) -> Result<(), PSP22Error>;
}
