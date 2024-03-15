#![cfg_attr(not(feature = "std"), no_std, no_main)]

#[openbrush::implementation(PSP22, PSP22Metadata)]
#[openbrush::contract]
pub mod token {
    use core::ops::Mul;
    use ink::codegen::{EmitEvent, Env};
    use ink::prelude::string::String as InkString;
    use openbrush::contracts::psp22::Internal;
    use openbrush::contracts::traits::psp22::*;
    use openbrush::{contracts::psp22, traits::Storage};

    /// Event emitted when a token transfer occurs.
    #[ink(event)]
    pub struct Transfer {
        #[ink(topic)]
        from: Option<AccountId>,
        #[ink(topic)]
        to: Option<AccountId>,
        value: Balance,
    }

    /// Event emitted when an approval occurs that `spender` is allowed to withdraw
    /// up to the amount of `value` tokens from `owner`.
    #[ink(event)]
    pub struct Approval {
        #[ink(topic)]
        owner: AccountId,
        #[ink(topic)]
        spender: AccountId,
        value: Balance,
    }

    #[overrider(psp22::Internal)]
    fn _emit_transfer_event(
        &self,
        from: Option<AccountId>,
        to: Option<AccountId>,
        amount: Balance,
    ) {
        self.env().emit_event(Transfer {
            from,
            to,
            value: amount,
        });
    }

    #[overrider(psp22::Internal)]
    fn _emit_approval_event(&self, owner: AccountId, spender: AccountId, amount: Balance) {
        self.env().emit_event(Approval {
            owner,
            spender,
            value: amount,
        });
    }

    #[ink(storage)]
    #[derive(Default, Storage)]
    pub struct Token {
        #[storage_field]
        psp22: psp22::Data,
        #[storage_field]
        metadata: metadata::Data,
    }

    impl Token {
        #[ink(constructor)]
        pub fn new(
            name: InkString,
            symbol: InkString,
            decimal: u8,
            mint_to: AccountId,
            total_supply: Balance,
        ) -> Self {
            let mut _instance = Self::default();
            _instance.metadata.name.set(&Some(name));
            _instance.metadata.symbol.set(&Some(symbol));
            _instance.metadata.decimals.set(&decimal);

            let res = Internal::_mint_to(
                &mut _instance,
                mint_to,
                total_supply.mul(u128::from(10u128).pow(decimal as u32)),
            );
            if res.is_err() {
                panic!("{:?}", res.err());
            }
            _instance
        }
    }
}
