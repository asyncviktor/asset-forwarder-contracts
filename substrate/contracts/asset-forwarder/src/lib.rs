#![cfg_attr(not(feature = "std"), no_std, no_main)]

mod constants;
mod helper;
mod modifiers;
mod tests;
pub mod traits;
mod types;
mod utils;

#[ink::contract]
pub mod asset_forwarder {
    use crate::constants::{
        ADMIN_ROLE, CONTRACT_NAME, NATIVE_TOKEN, PAUSER_ROLE, RESOURCE_SETTER, VERSION,
    };
    use crate::helper::helper::call_handle_message;
    use crate::modifiers;
    use crate::types::types::{
        Bytes, Bytes32, DepositData, Error, RelayData, RelayDataMessage, Result, RoleData,
    };
    use crate::utils::_checked_add;
    use crate::utils::{
        decode_ireceive_packet, get_account_id_from_vec, get_i_relay_message_msg_hash,
        get_i_relay_msg_hash, keccak256,
    };
    use core::result::Result::Err;
    use core::result::Result::Ok;
    use ink::codegen::TraitCallBuilder;
    use ink::prelude::format;
    use ink::prelude::string::String;
    use ink::prelude::vec;
    use ink::prelude::vec::Vec as InkVec;
    use ink::storage::Mapping;
    use psp22::PSP22;

    #[ink(event)]
    pub struct FundsDeposited {
        pub partner_id: u128,
        pub amount: u128,
        #[ink(topic)]
        pub dest_chain_id_bytes: Bytes32,
        pub dest_amount: u128,
        pub deposit_id: u128,
        #[ink(topic)]
        pub src_token: AccountId,
        pub recipient: Bytes,
        pub depositor: AccountId,
        pub dest_token: Bytes,
    }

    #[ink(event)]
    pub struct FundsDepositedWithMessage {
        pub partner_id: u128,
        pub amount: u128,
        #[ink(topic)]
        pub dest_chain_id_bytes: Bytes32,
        pub dest_amount: u128,
        pub deposit_id: u128,
        #[ink(topic)]
        pub src_token: AccountId,
        pub recipient: Bytes,
        pub depositor: AccountId,
        pub dest_token: Bytes,
        pub message: Bytes,
    }

    #[ink(event)]
    pub struct FundsPaid {
        #[ink(topic)]
        pub message_hash: Bytes32,
        pub forwarder: AccountId,
        pub nonce: u128,
        pub deposit_id: u128,
        #[ink(topic)]
        pub src_chain_id: Bytes32,
        pub dest_token: AccountId,
        pub dest_amount: u128,
        pub forwarder_router_address: String,
    }

    #[ink(event)]
    pub struct FundsPaidWithMessage {
        #[ink(topic)]
        pub message_hash: Bytes32,
        pub forwarder: AccountId,
        pub nonce: u128,
        pub deposit_id: u128,
        pub exec_flag: bool,
        pub exec_data: Bytes,
        #[ink(topic)]
        pub src_chain_id: Bytes32,
        pub dest_token: AccountId,
        pub dest_amount: u128,
        pub forwarder_router_address: String,
    }

    /// Event emitted when the valset is updated
    #[ink(event)]
    pub struct DepositInfoUpdate {
        #[ink(topic)]
        pub src_token: AccountId,
        pub fee_amount: u128,
        #[ink(topic)]
        pub deposit_id: u128,
        pub event_nonce: u128,
        pub initiate_withdrawal: bool,
        pub depositor: AccountId,
    }

    #[ink(storage)]
    pub struct AssetForwarder {
        // chain_id of this chain
        pub(crate) chain_id: String,
        // router_chain_id: utf8 bytes
        pub(crate) router_chain_id: Bytes,
        // keccak256(bytes(router_middleware_address))
        pub(crate) router_middleware_base: Bytes32,
        // address of gateway contract on this chain
        pub(crate) gateway: AccountId,
        // native_token
        pub(crate) native_token: AccountId,
        // deposit nonce counter
        pub(crate) deposit_nonce: u128,
        // hash -> is_executed?
        pub(crate) execute_record: Mapping<Bytes32, bool>,
        // mapping to store roles for access control
        pub(crate) roles: Mapping<InkVec<u8>, RoleData>,
        // bool suggesting if the contract is paused
        pub(crate) paused: bool,
        // contract info, use for migrating
        pub(crate) ver: (String, String), // (name,version)
    }

    impl AssetForwarder {
        /// Constructor that initializes the `Gateway Upgradeable Contract`.
        #[ink(constructor, selector = 0x9bae9d5e)]
        pub fn new(
            chain_id: String,
            router_chain_id: Bytes,
            router_middleware_base: String,
            gateway: AccountId,
        ) -> Self {
            let mut this: AssetForwarder = Self {
                chain_id,
                router_chain_id,
                router_middleware_base: keccak256(&router_middleware_base.as_bytes().to_vec()),
                gateway,
                native_token: NATIVE_TOKEN.into(),
                deposit_nonce: 0u128,
                execute_record: Mapping::default(),
                roles: Mapping::default(),
                paused: false,
                ver: (String::from(CONTRACT_NAME), String::from(VERSION)),
            };

            let members: InkVec<AccountId> = vec![Self::env().caller()];
            let admin_role_data: RoleData = RoleData {
                members: members.clone(),
                admin_role: ADMIN_ROLE.to_vec(),
            };
            let pauser_role_data: RoleData = RoleData {
                members: members.clone(),
                admin_role: ADMIN_ROLE.to_vec(),
            };
            let resource_setter_data: RoleData = RoleData {
                members,
                admin_role: ADMIN_ROLE.to_vec(),
            };

            this.roles.insert(ADMIN_ROLE.to_vec(), &admin_role_data);
            this.roles.insert(PAUSER_ROLE.to_vec(), &pauser_role_data);
            this.roles
                .insert(&RESOURCE_SETTER.to_vec(), &resource_setter_data);

            this
        }

        ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        ///  Internal
        ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

        fn _balance_of(&self, token: AccountId, address: AccountId) -> u128 {
            let mut token: ink::contract_ref!(PSP22) = token.into();
            let token_builder = token.call_mut();
            token_builder.balance_of(address).call_v1().invoke()
        }

        fn _transfer(
            &self,
            token: AccountId,
            to: AccountId,
            amount: u128,
            data: &[u8],
        ) -> Result<()> {
            let mut token: ink::contract_ref!(PSP22) = token.into();
            let token_builder = token.call_mut();
            let res = token_builder
                .transfer(to, amount, data.to_vec())
                .call_v1()
                .invoke();
            if res.is_err() {
                return Err(Error::Custom(format!("{:?}", res.err())));
            }
            Ok(())
        }

        fn _transfer_from(
            &self,
            token: AccountId,
            from: AccountId,
            to: AccountId,
            amount: u128,
            data: &[u8],
        ) -> Result<()> {
            let mut token: ink::contract_ref!(PSP22) = token.into();
            let token_builder = token.call_mut();
            let res = token_builder
                .transfer_from(from, to, amount, data.to_vec())
                .call_v1()
                .invoke();
            if res.is_err() {
                return Err(Error::Custom(format!("{:?}", res.err())));
            }
            Ok(())
        }

        fn _transfer_native(&mut self, to: AccountId, amount: u128) -> Result<()> {
            let res = self.env().transfer(to, amount);
            if res.is_err() {
                return Err(Error::NativeTransferFailed());
            }
            Ok(())
        }

        fn _pull_or_transfer(
            &mut self,
            token: AccountId,
            from: AccountId,
            to: AccountId,
            amount: u128,
        ) -> Result<()> {
            if token == self.native_token {
                if from == self.env().caller() {
                    if amount != Self::env().transferred_value() {
                        return Err(Error::InvalidAmount());
                    }
                }
                if to != self.env().account_id() {
                    return self._transfer_native(to, amount);
                }
                Ok(())
            } else if from == self.env().account_id() {
                self._transfer(token, to, amount, &[])
            } else {
                self._transfer_from(token, from, to, amount, &[])
            }
        }
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Interactions
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    impl AssetForwarder {
        #[ink(message, payable, selector = 0x6022c00b)]
        pub fn i_deposit_info_update(
            &mut self,
            src_token: AccountId,
            fee_amount: u128,
            deposit_id: u128,
            initiate_withdrawal: bool,
        ) -> Result<u128> {
            self.deposit_nonce = _checked_add(self.deposit_nonce, 1u128)?;
            if initiate_withdrawal {
                self.env().emit_event(DepositInfoUpdate {
                    src_token,
                    fee_amount: 0,
                    deposit_id,
                    event_nonce: self.deposit_nonce,
                    initiate_withdrawal,
                    depositor: self.env().caller(),
                });
                return Ok(self.deposit_nonce);
            }
            modifiers::_is_in_limit(fee_amount)?;
            self._pull_or_transfer(
                src_token,
                self.env().caller(),
                self.env().account_id(),
                fee_amount,
            )?;
            self.env().emit_event(DepositInfoUpdate {
                src_token,
                fee_amount,
                deposit_id,
                event_nonce: self.deposit_nonce,
                initiate_withdrawal,
                depositor: self.env().caller(),
            });
            Ok(self.deposit_nonce)
        }

        #[ink(message, payable, selector = 0xb82eb775)]
        pub fn i_deposit(
            &mut self,
            deposit_data: DepositData,
            dst_token: Bytes,
            recipient: Bytes,
        ) -> Result<u128> {
            modifiers::_when_not_paused(self)?;
            modifiers::_is_in_limit(deposit_data.amount)?;
            self._pull_or_transfer(
                deposit_data.src_token,
                self.env().caller(),
                self.env().account_id(),
                deposit_data.amount,
            )?;
            self.deposit_nonce = _checked_add(self.deposit_nonce, 1u128)?;
            self.env().emit_event(FundsDeposited {
                partner_id: deposit_data.partner_id,
                amount: deposit_data.amount,
                dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
                dest_amount: deposit_data.dest_amount,
                deposit_id: self.deposit_nonce,
                src_token: deposit_data.src_token,
                recipient,
                depositor: deposit_data.refund_recipient,
                dest_token: dst_token,
            });
            Ok(self.deposit_nonce)
        }

        #[ink(message, payable, selector = 0x8df3c14b)]
        pub fn i_deposit_message(
            &mut self,
            deposit_data: DepositData,
            dst_token: Bytes,
            recipient: Bytes,
            message: Bytes,
        ) -> Result<u128> {
            modifiers::_when_not_paused(self)?;
            modifiers::_is_in_limit(deposit_data.amount)?;
            self._pull_or_transfer(
                deposit_data.src_token,
                self.env().caller(),
                self.env().account_id(),
                deposit_data.amount,
            )?;
            self.deposit_nonce = _checked_add(self.deposit_nonce, 1u128)?;
            self.env().emit_event(FundsDepositedWithMessage {
                partner_id: deposit_data.partner_id,
                amount: deposit_data.amount,
                dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
                dest_amount: deposit_data.dest_amount,
                deposit_id: self.deposit_nonce,
                src_token: deposit_data.src_token,
                recipient,
                depositor: deposit_data.refund_recipient,
                dest_token: dst_token,
                message,
            });
            Ok(self.deposit_nonce)
        }

        #[ink(message, payable, selector = 0x0d84373f)]
        pub fn i_relay(
            &mut self,
            relay_data: RelayData,
            forwarder_router_address: String,
        ) -> Result<u128> {
            modifiers::_when_not_paused(self)?;
            modifiers::_is_in_limit(relay_data.amount)?;

            let msg_hash: Bytes32 = get_i_relay_msg_hash(&relay_data, &self.env().account_id())?;
            modifiers::_is_not_executed(self, msg_hash)?;
            self.execute_record.insert(msg_hash, &true);

            let caller = self.env().caller();
            let recipient = get_account_id_from_vec(relay_data.recipient)?;
            self._pull_or_transfer(relay_data.dest_token, caller, recipient, relay_data.amount)?;

            self.deposit_nonce = _checked_add(self.deposit_nonce, 1u128)?;
            self.env().emit_event(FundsPaid {
                message_hash: msg_hash,
                forwarder: caller,
                nonce: self.deposit_nonce,
                deposit_id: relay_data.deposit_id,
                src_chain_id: relay_data.src_chain_id,
                dest_token: relay_data.dest_token,
                dest_amount: relay_data.amount,
                forwarder_router_address,
            });
            Ok(self.deposit_nonce)
        }

        #[ink(message, payable, selector = 0x65d1672b)]
        pub fn i_relay_message(
            &mut self,
            relay_data: RelayDataMessage,
            forwarder_router_address: String,
        ) -> Result<u128> {
            modifiers::_when_not_paused(self)?;
            modifiers::_is_in_limit(relay_data.amount)?;

            let msg_hash = get_i_relay_message_msg_hash(&relay_data, &self.env().account_id())?;
            modifiers::_is_not_executed(self, msg_hash)?;
            self.execute_record.insert(msg_hash, &true);

            let caller = self.env().caller();
            let recipient = get_account_id_from_vec(relay_data.recipient)?;
            self._pull_or_transfer(relay_data.dest_token, caller, recipient, relay_data.amount)?;

            let (exec_flag, exec_data) = call_handle_message(
                recipient,
                relay_data.dest_token,
                relay_data.amount,
                relay_data.message,
            );

            self.deposit_nonce = _checked_add(self.deposit_nonce, 1u128)?;
            self.env().emit_event(FundsPaidWithMessage {
                message_hash: msg_hash,
                forwarder: caller,
                nonce: self.deposit_nonce,
                deposit_id: relay_data.deposit_id,
                src_chain_id: relay_data.src_chain_id,
                dest_token: relay_data.dest_token,
                dest_amount: relay_data.amount,
                exec_flag,
                exec_data,
                forwarder_router_address,
            });
            Ok(self.deposit_nonce)
        }

        //NOTE: Using Panic As Gateway Expect Return Type As Bytes [Will Panic, Not Returning Error]
        #[ink(message, selector = 0x258404e2)]
        pub fn i_receive(
            &mut self,
            request_sender: Bytes,
            packet: Bytes,
            src_chain_id: Bytes,
        ) -> Bytes {
            modifiers::_only_gateway(self).unwrap();
            modifiers::_when_not_paused(self).unwrap();
            modifiers::_is_expected_sender(self, &request_sender).unwrap();
            modifiers::_only_from_router_chain(self, src_chain_id).unwrap();

            let (recipient, tokens_array, amounts_array) = decode_ireceive_packet(&packet);
            if tokens_array.len() != amounts_array.len() {
                panic!("InvalidRefundData");
            }
            for idx in 0..tokens_array.len() {
                if amounts_array[idx] > 0 {
                    self._pull_or_transfer(
                        tokens_array[idx],
                        self.env().account_id(),
                        recipient,
                        amounts_array[idx],
                    )
                    .unwrap();
                }
            }
            vec![]
        }
        //TODO: Should Be Removed In Production
        #[ink(message, selector = 0xa9e88bae)]
        pub fn rescue(
            &mut self,
            token: AccountId,
            recipient: AccountId,
            amount: u128,
        ) -> Result<()> {
            modifiers::_when_not_paused(self)?;
            modifiers::_only_admin(self)?;

            let mut namount = amount;
            if token == self.native_token {
                if namount == 0 {
                    namount = self.env().balance();
                }
                self._transfer_native(recipient, namount)
            } else {
                if namount == 0 {
                    namount = self._balance_of(token, self.env().account_id());
                }
                self._transfer(token, recipient, namount, &[])
            }
        }
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Setters
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    impl AssetForwarder {
        #[ink(message)]
        pub fn pause(&mut self) -> Result<bool> {
            modifiers::_only_pauser(self)?;
            modifiers::_when_not_paused(self)?;
            self.paused = true;
            Ok(true)
        }

        #[ink(message)]
        pub fn unpause(&mut self) -> Result<bool> {
            modifiers::_only_pauser(self)?;
            modifiers::_when_paused(self)?;
            self.paused = false;
            Ok(true)
        }

        /// Grant role to the account.
        #[ink(message)]
        pub fn grant_role(&mut self, role: InkVec<u8>, account: AccountId) -> Result<()> {
            let caller: AccountId = self.env().caller();
            let admin_role = self.get_role_admin(role.clone())?;
            let has_admin_role = self.has_role(admin_role, caller);
            if !has_admin_role {
                return Err(Error::SenderMustBeAnAdmin());
            }
            let account_has_role = self.has_role(role.clone(), account);
            if account_has_role {
                return Err(Error::AccountAlreadyHasTheRole());
            }
            let mut role_data = self.roles.get(role.clone()).unwrap();
            role_data.members.push(account);
            self.roles.insert(role, &role_data);
            Ok(())
        }

        /// Grant role of the account.
        #[ink(message)]
        pub fn revoke_role(&mut self, role: InkVec<u8>, account: AccountId) -> Result<()> {
            let caller: AccountId = self.env().caller();
            let admin_role = self.get_role_admin(role.clone())?;
            let has_admin_role = self.has_role(admin_role, caller);
            if !has_admin_role {
                return Err(Error::SenderMustBeAnAdmin());
            }
            let account_has_role = self.has_role(role.clone(), account);
            if !account_has_role {
                return Err(Error::AccountDoesNotHasTheRole());
            }
            let mut role_data = self.roles.get(role.clone()).unwrap();
            role_data.members.retain(|addr| addr != &account);
            self.roles.insert(role, &role_data);
            Ok(())
        }

        #[ink(message)]
        pub fn set_router_middleware_base(&mut self, router_middleware_base: String) -> Result<()> {
            modifiers::_only_resource_setter(self)?;
            self.router_middleware_base = keccak256(&router_middleware_base.as_bytes().to_vec());
            Ok(())
        }

        #[ink(message)]
        pub fn set_chain_id(&mut self, chain_id: String) -> Result<()> {
            modifiers::_only_resource_setter(self)?;
            self.chain_id = chain_id;
            Ok(())
        }

        #[ink(message)]
        pub fn set_gateway(&mut self, gateway: AccountId) -> Result<()> {
            modifiers::_only_resource_setter(self)?;
            self.gateway = gateway;
            Ok(())
        }

        #[ink(message)]
        pub fn set_code_hash(&mut self, code_hash: Hash) -> Result<()> {
            modifiers::_only_admin(self)?;
            let ver = self.get_contract_ver();
            // ensure we are migrating from an allowed contract
            if ver.0 != String::from(CONTRACT_NAME) {
                return Err(Error::InvalidContractType());
            }
            // note: better to do proper semver compare, but string compare *usually* works
            if ver.1 >= String::from(VERSION) {
                return Err(Error::InvalidVersion());
            }

            let res = self.env().set_code_hash(&code_hash);
            if res.is_err() {
                return Err(Error::Custom(format!(
                    "Failed to `set_code_hash` to {:?} due to {:?}",
                    code_hash,
                    res.err()
                )));
            }
            Ok(())
        }
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Getters
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    impl AssetForwarder {
        #[ink(message)]
        pub fn get_pause_value(&self) -> bool {
            self.paused
        }

        /// Simply returns the current value of our `src_chain_id`.
        #[ink(message)]
        pub fn get_chain_id(&self) -> String {
            self.chain_id.clone()
        }

        #[ink(message)]
        pub fn get_router_chain_id(&self) -> Bytes {
            self.router_chain_id.clone()
        }

        #[ink(message)]
        pub fn get_deposit_nonce(&self) -> u128 {
            self.deposit_nonce
        }

        #[ink(message)]
        pub fn get_execute_record(&self, message_hash: Bytes32) -> bool {
            self.execute_record.get(message_hash).unwrap_or(false)
        }

        /// Returns `true` if `account` has been granted `role`.
        #[ink(message)]
        pub fn has_role(&self, role: InkVec<u8>, account: AccountId) -> bool {
            let is_role_data = self.roles.get(role);
            if is_role_data.is_none() {
                return false;
            }
            let role_data: RoleData = is_role_data.unwrap();
            role_data.members.contains(&account)
        }

        /// To change a role's admin, use {set_role_admin}.
        #[ink(message)]
        pub fn get_role_admin(&self, role: InkVec<u8>) -> Result<InkVec<u8>> {
            let is_role_data = self.roles.get(role);
            if is_role_data.is_none() {
                return Err(Error::RoleIsNotPresent());
            }
            Ok(is_role_data.unwrap().admin_role.clone())
        }

        #[ink(message)]
        pub fn get_router_middleware_base(&self) -> Bytes32 {
            self.router_middleware_base
        }

        #[ink(message)]
        pub fn get_gateway(&self) -> AccountId {
            self.gateway
        }

        #[ink(message)]
        pub fn get_contract_ver(&self) -> (String, String) {
            self.ver.clone()
        }
    }
}
