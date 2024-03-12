#![cfg_attr(not(feature = "std"), no_std, no_main)]

#[openbrush::implementation(
    PSP22,
    AccessControl,
    PSP22Metadata,
    PSP22Mintable,
    PSP22Burnable,
    Pausable
)]
#[openbrush::contract]
pub mod lp_token {
    use ink::codegen::{EmitEvent, Env};
    use ink::prelude::string::String as InkString;
    use openbrush::contracts::traits::psp22::*;
    use openbrush::modifiers;
    use openbrush::{
        contracts::{
            access_control::{self, AccessControlError, RoleType, DEFAULT_ADMIN_ROLE},
            psp22,
        },
        traits::Storage,
    };

    ////////////////////////////////////////////// LpTokenError //////////////////////////////////////////////////////////////
    #[derive(Debug, PartialEq, Eq, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub enum LpTokenError {
        PSP22Error(PSP22Error),
        AccessControlError(AccessControlError),
        PausableError(PausableError),
    }

    impl From<AccessControlError> for LpTokenError {
        fn from(access: AccessControlError) -> Self {
            LpTokenError::AccessControlError(access)
        }
    }

    impl From<PausableError> for LpTokenError {
        fn from(access: PausableError) -> Self {
            LpTokenError::PausableError(access)
        }
    }

    impl From<PSP22Error> for LpTokenError {
        fn from(error: PSP22Error) -> Self {
            LpTokenError::PSP22Error(error)
        }
    }
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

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

    /// Emitted when the pause is triggered by `account`.
    #[ink(event)]
    pub struct Paused {
        pub account: AccountId,
    }

    /// Emitted when the pause is lifted by `account`.
    #[ink(event)]
    pub struct Unpaused {
        pub account: AccountId,
    }

    #[overrider(pausable::Internal)]
    fn _emit_paused_event(&self, account: AccountId) {
        self.env().emit_event(Paused { account })
    }

    #[overrider(pausable::Internal)]
    fn _emit_unpaused_event(&self, account: AccountId) {
        self.env().emit_event(Unpaused { account })
    }

    #[ink(storage)]
    #[derive(Default, Storage)]
    pub struct LpToken {
        #[storage_field]
        psp22: psp22::Data,
        #[storage_field]
        access: access_control::Data,
        #[storage_field]
        pausable: pausable::Data,
        #[storage_field]
        metadata: metadata::Data,
    }

    /// These constants are defining role identifiers using the `ink::selector_id!` macro in Rust. The
    /// `ink::selector_id!` macro generates a unique identifier for the given string literal at compile
    /// time. In this case, the strings "ADMIN", "PAUSER", and "MINTER" are being converted into unique
    /// RoleType identifiers. These identifiers are used to differentiate between different roles within the
    /// smart contract, such as an administrator, pauser, or minter. This allows for role-based access
    /// control and management within the contract.
    const ADMIN: RoleType = ink::selector_id!("ADMIN"); // 1433647528
    const PAUSER: RoleType = ink::selector_id!("PAUSER"); // 1290383334
    const MINTER: RoleType = ink::selector_id!("MINTER"); // 4254773782

    #[default_impl(PSP22Burnable)]
    #[modifiers(only_role(MINTER))]
    fn burn() {}

    #[default_impl(PSP22Mintable)]
    #[modifiers(only_role(MINTER))]
    fn mint() {}

    impl LpToken {
        #[ink(constructor)]
        pub fn new(name: InkString, symbol: InkString, decimal: u8) -> Self {
            let mut _instance = Self::default();
            _instance.metadata.name.set(&Some(name));
            _instance.metadata.symbol.set(&Some(symbol));
            _instance.metadata.decimals.set(&decimal);

            access_control::Internal::_init_with_admin(&mut _instance, Some(Self::env().caller()));
            access_control::Internal::_set_role_admin(&mut _instance, ADMIN, DEFAULT_ADMIN_ROLE);
            access_control::Internal::_set_role_admin(&mut _instance, PAUSER, ADMIN);
            access_control::Internal::_set_role_admin(&mut _instance, MINTER, ADMIN);

            AccessControlImpl::grant_role(&mut _instance, ADMIN, Some(Self::env().caller()))
                .expect("Should grant ADMIN role");
            AccessControlImpl::grant_role(&mut _instance, PAUSER, Some(Self::env().caller()))
                .expect("Should grant PAUSER role");
            AccessControlImpl::grant_role(&mut _instance, MINTER, Some(Self::env().caller()))
                .expect("Should grant MINTER role");

            _instance
        }

        #[ink(message)]
        #[openbrush::modifiers(only_role(PAUSER))]
        pub fn pause(&mut self) -> Result<(), LpTokenError> {
            let res = pausable::Internal::_pause(self);
            if res.is_err() {
                return Err(LpTokenError::from(res.err().unwrap()));
            }
            Ok(())
        }

        #[ink(message)]
        #[openbrush::modifiers(only_role(PAUSER))]
        pub fn unpause(&mut self) -> Result<(), LpTokenError> {
            let res = pausable::Internal::_unpause(self);
            if res.is_err() {
                return Err(LpTokenError::from(res.err().unwrap()));
            }
            Ok(())
        }

        #[ink(message)]
        #[openbrush::modifiers(only_role(PAUSER))]
        pub fn switch_pause(&mut self) -> Result<(), LpTokenError> {
            let res = pausable::Internal::_switch_pause(self);
            if res.is_err() {
                return Err(LpTokenError::from(res.err().unwrap()));
            }
            Ok(())
        }
    }
}
