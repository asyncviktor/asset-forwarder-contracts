#![cfg_attr(not(feature = "std"), no_std, no_main)]

#[ink::contract]
pub mod token {
    use core::ops::Mul;

    use ink::prelude::string::String;
    use ink::prelude::vec::Vec;
    use psp22::{PSP22Data, PSP22Error, PSP22Metadata, PSP22};

    #[ink(storage)]
    pub struct Token {
        data: PSP22Data,
        decimals: u8,
        name: Option<String>,
        symbol: Option<String>,
    }

    impl Token {
        #[ink(constructor)]
        pub fn new(
            name: Option<String>,
            symbol: Option<String>,
            decimals: u8,
            supply: u128,
        ) -> Self {
            let (data, wrapped_events) = psp22::PSP22Data::new(
                supply.mul(10u128.pow(decimals as u32)),
                Self::env().caller(),
            );
            let this = Self {
                data,
                name,
                symbol,
                decimals,
            };
            this._emit_event(wrapped_events);
            this
        }

        /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        /// Internals
        /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

        fn _emit_event(&self, wrapped_events: Vec<psp22::PSP22Event>) {
            for wrapped_event in wrapped_events {
                match wrapped_event {
                    psp22::PSP22Event::Transfer(event) => self.env().emit_event(event),
                    psp22::PSP22Event::Approval(event) => self.env().emit_event(event),
                }
            }
        }
    }

    impl PSP22Metadata for Token {
        /// Returns the token name.
        #[ink(message, selector = 0x3d261bd4)]
        fn token_name(&self) -> Option<String> {
            self.name.clone()
        }
        /// Returns the token symbol.
        #[ink(message, selector = 0x34205be5)]
        fn token_symbol(&self) -> Option<String> {
            self.symbol.clone()
        }

        /// Returns the token decimals.
        #[ink(message, selector = 0x7271b782)]
        fn token_decimals(&self) -> u8 {
            self.decimals
        }
    }

    impl PSP22 for Token {
        #[ink(message, selector = 0x162df8c2)]
        fn total_supply(&self) -> u128 {
            self.data.total_supply()
        }

        #[ink(message, selector = 0x6568382f)]
        fn balance_of(&self, owner: AccountId) -> u128 {
            self.data.balance_of(owner)
        }

        #[ink(message, selector = 0x4d47d921)]
        fn allowance(&self, owner: AccountId, spender: AccountId) -> u128 {
            self.data.allowance(owner, spender)
        }

        #[ink(message, selector = 0xdb20f9f5)]
        fn transfer(
            &mut self,
            to: AccountId,
            value: u128,
            _data: Vec<u8>,
        ) -> Result<(), PSP22Error> {
            let wrapped_events = self.data.transfer(self.env().caller(), to, value)?;
            self._emit_event(wrapped_events);
            Ok(())
        }

        #[ink(message, selector = 0x54b3c76e)]
        fn transfer_from(
            &mut self,
            from: AccountId,
            to: AccountId,
            value: u128,
            _data: Vec<u8>,
        ) -> Result<(), PSP22Error> {
            let wrapped_events = self
                .data
                .transfer_from(self.env().caller(), from, to, value)?;
            self._emit_event(wrapped_events);
            Ok(())
        }

        #[ink(message, selector = 0xb20f1bbd)]
        fn approve(&mut self, spender: AccountId, value: u128) -> Result<(), PSP22Error> {
            let wrapped_events = self.data.approve(self.env().caller(), spender, value)?;
            self._emit_event(wrapped_events);
            Ok(())
        }

        #[ink(message, selector = 0x96d6b57a)]
        fn increase_allowance(
            &mut self,
            spender: AccountId,
            delta_value: u128,
        ) -> Result<(), PSP22Error> {
            let wrapped_events =
                self.data
                    .increase_allowance(self.env().caller(), spender, delta_value)?;
            self._emit_event(wrapped_events);
            Ok(())
        }

        #[ink(message, selector = 0xfecb57d5)]
        fn decrease_allowance(
            &mut self,
            spender: AccountId,
            delta_value: u128,
        ) -> Result<(), PSP22Error> {
            let wrapped_events =
                self.data
                    .decrease_allowance(self.env().caller(), spender, delta_value)?;
            self._emit_event(wrapped_events);
            Ok(())
        }
    }

    #[cfg(test)]
    mod tests {
        use super::Token;
        psp22::tests!(Token, (|supply| Token::new(None, None, 0, supply)));
    }
}
