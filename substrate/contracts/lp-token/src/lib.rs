#![cfg_attr(not(feature = "std"), no_std, no_main)]

mod tests;

#[ink::contract]
pub mod lp_token {
    use ink::prelude::string::String;
    use ink::prelude::vec::Vec;
    use ink::storage::{traits::StorageLayout, Mapping};
    use lp_token_trait::{PSP22Burnable, PSP22Mintable};
    use psp22::{PSP22Data, PSP22Error, PSP22Metadata, PSP22};

    pub type Bytes = Vec<u8>;
    #[cfg_attr(feature = "std", derive(StorageLayout))]
    #[ink::scale_derive(Encode, Decode, TypeInfo)]
    pub struct RoleData {
        pub members: Vec<AccountId>,
        pub admin_role: Vec<u8>,
    }

    pub const ADMIN_ROLE: &[u8] = b"ADMIN_ROLE";
    pub const MINTER_ROLE: &[u8] = b"MINTER_ROLE";

    #[ink(storage)]
    pub struct LpToken {
        data: PSP22Data,
        decimals: u8,
        name: Option<String>,
        symbol: Option<String>,
        roles: Mapping<Bytes, RoleData>,
    }

    impl LpToken {
        #[ink(constructor)]
        pub fn new(name: Option<String>, symbol: Option<String>, decimals: u8) -> Self {
            let mut this = Self {
                data: psp22::PSP22Data::new(0, Self::env().caller()).0,
                name,
                symbol,
                roles: Mapping::default(),
                decimals,
            };
            let members: Vec<AccountId> = [this.env().caller()].to_vec();
            let admin_role_data: RoleData = RoleData {
                members: members.clone(),
                admin_role: ADMIN_ROLE.to_vec(),
            };
            let minter_setter_data: RoleData = RoleData {
                members,
                admin_role: ADMIN_ROLE.to_vec(),
            };
            this.roles.insert(ADMIN_ROLE.to_vec(), &admin_role_data);
            this.roles
                .insert(&MINTER_ROLE.to_vec(), &minter_setter_data);
            this
        }

        /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        /// Access Control
        /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

        #[ink(message)]
        pub fn grant_role(&mut self, role: Bytes, account: AccountId) -> Result<(), PSP22Error> {
            self._is_role_admin(role.clone())?;
            if self.has_role(role.clone(), account) {
                return Err(PSP22Error::Custom(String::from("AccountAlreadyHasTheRole")));
            }
            let mut role_data = self.roles.get(role.clone()).unwrap();
            role_data.members.push(account);
            self.roles.insert(role, &role_data);
            Ok(())
        }

        /// Revoke role of the account.
        #[ink(message)]
        pub fn revoke_role(&mut self, role: Bytes, account: AccountId) -> Result<(), PSP22Error> {
            self._is_role_admin(role.clone())?;
            if !self.has_role(role.clone(), account) {
                return Err(PSP22Error::Custom(String::from("AccountDoesNotHasTheRole")));
            }
            let mut role_data = self.roles.get(role.clone()).unwrap();
            role_data.members.retain(|addr| addr != &account);
            self.roles.insert(role, &role_data);
            Ok(())
        }

        /// Returns `true` if `account` has been granted `role`.
        #[ink(message)]
        pub fn has_role(&self, role: Bytes, account: AccountId) -> bool {
            let is_role_data = self.roles.get(role);
            if is_role_data.is_none() {
                return false;
            }
            let role_data: RoleData = is_role_data.unwrap();
            role_data.members.contains(&account)
        }

        #[ink(message)]
        pub fn get_role_admin(&self, role: Bytes) -> Result<Bytes, PSP22Error> {
            let is_role_data = self.roles.get(role);
            if is_role_data.is_none() {
                return Err(PSP22Error::Custom(String::from("RoleIsNotPresent")));
            }
            Ok(is_role_data.unwrap().admin_role.clone())
        }

        /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        /// Internals
        /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

        fn _emit_event(&self, wrapped_events: Vec<psp22::PSP22Event>) -> Result<(), PSP22Error> {
            for wrapped_event in wrapped_events {
                match wrapped_event {
                    psp22::PSP22Event::Transfer(event) => self.env().emit_event(event),
                    psp22::PSP22Event::Approval(event) => self.env().emit_event(event),
                }
            }
            Ok(())
        }

        fn _only_minter(&self) -> Result<(), PSP22Error> {
            if !self.has_role(MINTER_ROLE.to_vec(), self.env().caller()) {
                return Err(PSP22Error::Custom(String::from("OnlyMinter")));
            }
            Ok(())
        }

        fn _is_role_admin(&self, role: Bytes) -> Result<(), PSP22Error> {
            let admin_role = self.get_role_admin(role)?;
            let has_admin_role = self.has_role(admin_role, self.env().caller());
            if !has_admin_role {
                return Err(PSP22Error::Custom(String::from("SenderMustBeAnAdmin")));
            }
            Ok(())
        }
    }

    impl PSP22Metadata for LpToken {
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

    impl PSP22 for LpToken {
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
            self._emit_event(wrapped_events)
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
            self._emit_event(wrapped_events)
        }

        #[ink(message, selector = 0xb20f1bbd)]
        fn approve(&mut self, spender: AccountId, value: u128) -> Result<(), PSP22Error> {
            let wrapped_events = self.data.approve(self.env().caller(), spender, value)?;
            self._emit_event(wrapped_events)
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
            self._emit_event(wrapped_events)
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
            self._emit_event(wrapped_events)
        }
    }

    impl PSP22Mintable for LpToken {
        #[ink(message, selector = 0xfc3c75d4)]
        fn mint(&mut self, to: AccountId, value: u128) -> Result<(), PSP22Error> {
            self._only_minter()?;
            let wrapped_events = self.data.mint(to, value)?;
            self._emit_event(wrapped_events)
        }
    }

    impl PSP22Burnable for LpToken {
        #[ink(message, selector = 0x7a9da510)]
        fn burn(&mut self, value: u128) -> Result<(), PSP22Error> {
            let wrapped_events = self.data.burn(self.env().caller(), value)?;
            self._emit_event(wrapped_events)
        }

        #[ink(message, selector = 0x1d3e58b5)]
        fn burn_from(&mut self, from: AccountId, value: u128) -> Result<(), PSP22Error> {
            let wrapped_events = self
                .data
                .decrease_allowance(from, self.env().caller(), value)?;
            self._emit_event(wrapped_events)?;
            let wrapped_events = self.data.burn(from, value)?;
            self._emit_event(wrapped_events)
        }
    }
}
