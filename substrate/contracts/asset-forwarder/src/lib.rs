#![cfg_attr(not(feature = "std"), no_std, no_main)]

mod constants;
mod tests;
mod types;
mod utils;

#[ink::contract]
pub mod asset_forwarder {
    use crate::types::types::{
        Bytes, Bytes32, DepositData, Error, RelayData, RelayDataMessage, Result, RoleData,
    };
    use crate::utils::utils::{
        decode_ireceive_packet, get_account_id_from_str, get_account_id_to_vec,
        get_str_from_account_id, keccak256,
    };

    use core::result::Result::Err;
    use core::result::Result::Ok;
    use core::str::FromStr;
    use ethabi::ethereum_types::U256;
    use ethabi::{encode, Token};
    use ink::env::call::{build_call, ExecutionInput, Selector};
    use ink::env::{debug_println, set_code_hash, DefaultEnvironment};
    use ink::prelude::string::String as InkString;
    use ink::prelude::vec;
    use ink::prelude::vec::Vec as InkVec;
    // use ink::primitives::AccountId;
    use crate::constants::{ADMIN_ROLE, MAX_TRANSFER_SIZE, PAUSER_ROLE, RESOURCE_SETTER};
    use ink::storage::Mapping;

    #[ink(event)]
    pub struct FundsDeposited {
        #[ink(topic)]
        pub partner_id: u128,
        pub amount: u128,
        #[ink(topic)]
        pub dest_chain_id_bytes: Bytes32,
        pub dest_amount: u128,
        #[ink(topic)]
        pub deposit_id: u128,
        #[ink(topic)]
        pub src_token: AccountId,
        pub recipient: Bytes,
        pub depositor: AccountId,
        pub dest_token: Bytes,
    }

    #[ink(event)]
    pub struct FundsDepositedWithMessage {
        #[ink(topic)]
        pub partner_id: u128,
        pub amount: u128,
        #[ink(topic)]
        pub dest_chain_id_bytes: Bytes32,
        pub dest_amount: u128,
        #[ink(topic)]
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
        #[ink(topic)]
        pub nonce: u128,
        #[ink(topic)]
        pub deposit_id: u128,
        #[ink(topic)]
        pub src_chain_id: Bytes32,
        pub dest_token: AccountId,
        pub dest_amount: u128,
    }

    #[ink(event)]
    pub struct FundsPaidWithMessage {
        #[ink(topic)]
        pub message_hash: Bytes32,
        pub forwarder: AccountId,
        #[ink(topic)]
        pub nonce: u128,
        #[ink(topic)]
        pub deposit_id: u128,
        pub exec_flag: bool,
        pub exec_data: Bytes,
        #[ink(topic)]
        pub src_chain_id: Bytes32,
        pub dest_token: AccountId,
        pub dest_amount: u128,
    }

    /// Event emitted when the valset is updated
    #[ink(event)]
    pub struct DepositInfoUpdate {
        #[ink(topic)]
        pub src_token: AccountId,
        pub fee_amount: u128,
        #[ink(topic)]
        pub deposit_id: u128,
        #[ink(topic)]
        pub event_nonce: u128,
        pub initiate_withdrawal: bool,
        pub depositor: AccountId,
    }

    #[ink(storage)]
    pub struct AssetForwarder {
        // chain_id of this chain
        pub chain_id: InkString,
        // keccak256(bytes(router_middleware_address))
        pub router_middleware_base: Bytes32,
        // address of gateway contract on this chain
        pub gateway: AccountId,
        // native_token
        pub native_token: AccountId,
        // deposit nonce counter
        pub deposit_nonce: u128,
        // hash -> is_executed?
        pub execute_record: Mapping<Bytes32, bool>,
        // mapping to store roles for access control
        pub roles: Mapping<InkVec<u8>, RoleData>,
        // bool suggesting if the contract is paused
        pub paused: bool,
    }

    impl AssetForwarder {
        /// Constructor that initializes the `Gateway Upgradeable Contract`.
        #[ink(constructor, selector = 0x9bae9d5e)]
        pub fn new(
            chain_id: InkString,
            router_middleware_base: InkString,
            gateway: AccountId,
        ) -> Self {
            let owner = Self::env().caller();
            let mut this: AssetForwarder = Self {
                chain_id,
                router_middleware_base: keccak256(&router_middleware_base.as_bytes().to_vec())
                    .try_into()
                    .unwrap(),
                gateway,
                //TODO: for now keeping it as, need to correct this
                native_token: [
                    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
                    0, 0, 0, 0, 0, 0,
                ]
                .into(),
                deposit_nonce: 0u128,
                execute_record: Mapping::default(),
                roles: Mapping::default(),
                paused: false,
            };

            let mut members: InkVec<AccountId> = InkVec::new();
            members.push(owner);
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

        #[ink(message, payable)]
        pub fn i_deposit(&mut self, partner_id: u128, deposit_data: DepositData) -> Result<u128> {
            self.when_not_paused()?;

            if deposit_data.amount > MAX_TRANSFER_SIZE {
                return Err(Error::AmountToLarge());
            }
            let caller = self.env().caller();
            if deposit_data.src_token == self.native_token {
                let value = Self::env().transferred_value();
                if deposit_data.amount != value {
                    return Err(Error::InvalidAmount());
                }
            } else {
                build_call::<DefaultEnvironment>()
                    .call(deposit_data.src_token)
                    .exec_input(
                        ExecutionInput::new(Selector::new(ink::selector_bytes!("transfer_from")))
                            .push_arg(caller)
                            .push_arg(self.env().account_id())
                            .push_arg(deposit_data.amount),
                    )
                    .returns::<()>()
                    .invoke();
            }
            self.deposit_nonce = self.deposit_nonce + 1;
            self.env().emit_event(FundsDeposited {
                partner_id,
                amount: deposit_data.amount,
                dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
                dest_amount: deposit_data.dest_amount,
                deposit_id: self.deposit_nonce,
                src_token: deposit_data.src_token,
                recipient: deposit_data.recipient,
                depositor: Self::env().caller(),
                dest_token: deposit_data.dest_token,
            });
            Ok(self.deposit_nonce)
        }

        #[ink(message, payable)]
        pub fn i_deposit_message(
            &mut self,
            partner_id: u128,
            deposit_data: DepositData,
            message: Bytes,
        ) -> Result<u128> {
            self.when_not_paused()?;

            if deposit_data.amount > MAX_TRANSFER_SIZE {
                return Err(Error::AmountToLarge());
            }
            let caller = self.env().caller();
            if deposit_data.src_token == self.native_token {
                let value = Self::env().transferred_value();
                if deposit_data.amount != value {
                    return Err(Error::InvalidAmount());
                }
            } else {
                build_call::<DefaultEnvironment>()
                    .call(deposit_data.src_token)
                    .exec_input(
                        ExecutionInput::new(Selector::new(ink::selector_bytes!("transfer_from")))
                            .push_arg(caller)
                            .push_arg(self.env().account_id())
                            .push_arg(deposit_data.amount),
                    )
                    .returns::<()>()
                    .invoke();
            }
            self.deposit_nonce = self.deposit_nonce + 1;
            self.env().emit_event(FundsDepositedWithMessage {
                partner_id,
                amount: deposit_data.amount,
                dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
                dest_amount: deposit_data.dest_amount,
                deposit_id: self.deposit_nonce,
                src_token: deposit_data.src_token,
                recipient: deposit_data.recipient,
                depositor: Self::env().caller(),
                dest_token: deposit_data.dest_token,
                message,
            });
            Ok(self.deposit_nonce)
        }

        #[ink(message, payable)]
        pub fn i_relay(&mut self, relay_data: RelayData) -> Result<u128> {
            self.when_not_paused()?;

            if relay_data.amount > MAX_TRANSFER_SIZE {
                return Err(Error::AmountToLarge());
            }

            let amount_token: Token =
                Token::Uint(U256::from(u128::from(relay_data.amount.clone())));
            let src_chain_id_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
            let deposit_id_token: Token =
                Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
            let dest_token: Token =
                Token::String(get_str_from_account_id(&relay_data.dest_token.clone()));
            let recipient_token: Token = Token::Bytes(relay_data.recipient.clone());
            let contract_address: Token =
                Token::Bytes(get_account_id_to_vec(&self.env().account_id()).to_vec());

            let encoded_data: InkVec<u8> = encode(&[
                amount_token,
                src_chain_id_token,
                deposit_id_token,
                dest_token,
                recipient_token,
                contract_address,
            ]);

            let msg_hash = keccak256(&encoded_data).try_into();
            if msg_hash.is_err() {
                return Err(Error::MessageHashCalculateError());
            }
            let msg_hash: Bytes32 = msg_hash.unwrap();
            let exec_record: bool = self.get_execute_record(msg_hash.clone());
            if exec_record {
                return Err(Error::AlreadyExecuted());
            }

            let caller = self.env().caller();
            if relay_data.dest_token == self.native_token {
                let value = Self::env().transferred_value();
                if relay_data.amount != value {
                    return Err(Error::InvalidAmount());
                }
                let recipient: [u8; 32] = relay_data.recipient.try_into().unwrap();
                let recipient = AccountId::from(recipient);
                let res = self.env().transfer(recipient, relay_data.amount);
                if res.is_err() {
                    return Err(Error::TransferFailed());
                }
            } else {
                build_call::<DefaultEnvironment>()
                    .call(relay_data.dest_token)
                    .exec_input(
                        ExecutionInput::new(Selector::new(ink::selector_bytes!("transfer")))
                            .push_arg(self.env().account_id())
                            .push_arg(relay_data.amount),
                    )
                    .returns::<()>()
                    .invoke();
            }
            self.deposit_nonce = self.deposit_nonce + 1;
            self.env().emit_event(FundsPaid {
                message_hash: msg_hash,
                forwarder: caller,
                nonce: self.deposit_nonce,
                deposit_id: self.deposit_nonce,
                src_chain_id: relay_data.src_chain_id,
                dest_token: relay_data.dest_token,
                dest_amount: relay_data.amount,
            });
            Ok(self.deposit_nonce)
        }

        #[ink(message, payable)]
        pub fn i_relay_message(&mut self, relay_data: RelayDataMessage) -> Result<u128> {
            self.when_not_paused()?;

            if relay_data.amount > MAX_TRANSFER_SIZE {
                return Err(Error::AmountToLarge());
            }

            let amount_token: Token =
                Token::Uint(U256::from(u128::from(relay_data.amount.clone())));
            let src_chain_id_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
            let deposit_id_token: Token =
                Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
            let dest_token: Token =
                Token::String(get_str_from_account_id(&relay_data.dest_token.clone()));
            let recipient_token: Token = Token::Bytes(relay_data.recipient.clone());
            let contract_address: Token =
                Token::Bytes(get_account_id_to_vec(&self.env().account_id()).to_vec());
            let message_token: Token = Token::Bytes(relay_data.message.clone());

            let encoded_data: InkVec<u8> = encode(&[
                amount_token,
                src_chain_id_token,
                deposit_id_token,
                dest_token,
                recipient_token,
                contract_address,
                message_token,
            ]);

            let msg_hash = keccak256(&encoded_data).try_into();
            if msg_hash.is_err() {
                return Err(Error::MessageHashCalculateError());
            }
            let msg_hash: Bytes32 = msg_hash.unwrap();
            let exec_record: bool = self.get_execute_record(msg_hash.clone());
            if exec_record {
                return Err(Error::AlreadyExecuted());
            }

            let caller = self.env().caller();
            if relay_data.dest_token == self.native_token {
                let value = Self::env().transferred_value();
                if relay_data.amount != value {
                    return Err(Error::InvalidAmount());
                }
                let recipient: [u8; 32] = relay_data.recipient.try_into().unwrap();
                let recipient = AccountId::from(recipient);
                let res = self.env().transfer(recipient, relay_data.amount);
                if res.is_err() {
                    return Err(Error::TransferFailed());
                }
            } else {
                build_call::<DefaultEnvironment>()
                    .call(relay_data.dest_token)
                    .exec_input(
                        ExecutionInput::new(Selector::new(ink::selector_bytes!("transfer")))
                            .push_arg(self.env().account_id())
                            .push_arg(relay_data.amount),
                    )
                    .returns::<()>()
                    .invoke();
            }

            let res = build_call::<DefaultEnvironment>()
                .call(relay_data.dest_token)
                .exec_input(
                    ExecutionInput::new(Selector::new(ink::selector_bytes!("handle_message")))
                        .push_arg(relay_data.dest_token)
                        .push_arg(relay_data.amount)
                        .push_arg(relay_data.message),
                )
                .returns::<InkVec<u8>>()
                .try_invoke();
            let mut exec_flag = false;
            let mut exec_data: InkVec<u8> = vec![];
            if res.is_ok() {
                exec_flag = true;
                let res = res.unwrap();
                if res.is_ok() {
                    exec_data = res.unwrap();
                }
            }

            self.deposit_nonce = self.deposit_nonce + 1;
            self.env().emit_event(FundsPaidWithMessage {
                message_hash: msg_hash,
                forwarder: caller,
                nonce: self.deposit_nonce,
                deposit_id: self.deposit_nonce,
                src_chain_id: relay_data.src_chain_id,
                dest_token: relay_data.dest_token,
                dest_amount: relay_data.amount,
                exec_flag,
                exec_data,
            });
            Ok(self.deposit_nonce)
        }

        #[ink(message)]
        pub fn i_receive(
            &mut self,
            request_sender: InkString,
            packet: InkVec<u8>,
            src_chain_id: InkString,
        ) -> Result<InkVec<u8>> {
            self.when_not_paused()?;

            let (recipient, tokens_array, amounts_array) = decode_ireceive_packet(&packet);
            if tokens_array.len() != amounts_array.len() {
                return Err(Error::InvalidRefundData());
            }
            for idx in 0..tokens_array.len() {
                if tokens_array[idx] != self.native_token {
                    build_call::<DefaultEnvironment>()
                        .call(tokens_array[idx])
                        .exec_input(
                            ExecutionInput::new(Selector::new(ink::selector_bytes!("transfer")))
                                .push_arg(recipient)
                                .push_arg(tokens_array[idx]),
                        )
                        .returns::<()>()
                        .invoke();
                } else {
                    let res = self.env().transfer(recipient, amounts_array[idx]);
                    if res.is_err() {
                        return Err(Error::TransferFailed());
                    }
                }
            }
            Ok(vec![])
        }

        ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        ///  Setters
        ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        #[ink(message)]
        pub fn pause(&mut self) -> Result<bool> {
            let caller: AccountId = self.env().caller();
            let has_pauser_role: bool = self.has_role(PAUSER_ROLE.to_vec(), caller);
            if !has_pauser_role {
                panic!("sender must be pauser");
            }

            self.when_not_paused()?;
            self.paused = true;
            Ok(true)
        }

        #[ink(message)]
        pub fn unpause(&mut self) -> Result<bool> {
            let caller: AccountId = self.env().caller();
            let has_pauser_role: bool = self.has_role(PAUSER_ROLE.to_vec(), caller);
            if !has_pauser_role {
                panic!("sender must be pauser");
            }
            self.when_paused()?;
            self.paused = false;
            Ok(true)
        }

        /// Grant role to the account.
        #[ink(message, selector = 0x2aabfab5)]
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
        pub fn set_router_middleware_base(&mut self, router_middleware_base: InkString) {
            let caller = Self::env().caller();
            if !self.has_role(RESOURCE_SETTER.to_vec(), caller) {
                panic!("{}", "set_router_middleware_base: only resource setter");
            }
            self.router_middleware_base = keccak256(&router_middleware_base.as_bytes().to_vec())
                .try_into()
                .unwrap();
        }

        #[ink(message)]
        pub fn set_chain_id(&mut self, chain_id: InkString) {
            let caller = Self::env().caller();
            if !self.has_role(RESOURCE_SETTER.to_vec(), caller) {
                panic!("{}", "set_chain_id: only resource setter");
            }
            self.chain_id = chain_id;
        }

        #[ink(message)]
        pub fn set_gateway(&mut self, gateway: AccountId) {
            let caller = Self::env().caller();
            if !self.has_role(RESOURCE_SETTER.to_vec(), caller) {
                panic!("{}", "set_gateway: only resource setter");
            }
            self.gateway = gateway;
        }

        #[ink(message)]
        pub fn set_code(&mut self, code_hash: [u8; 32]) {
            set_code_hash(&code_hash).unwrap_or_else(|err| {
                panic!(
                    "Failed to `set_code_hash` to {:?} due to {:?}",
                    code_hash, err
                )
            });
            debug_println!("Switched code hash to {:?}.", code_hash);
        }

        ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        ///  Getters
        ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        #[ink(message)]
        pub fn get_contract_address(&self) -> Bytes32 {
            let address: AccountId = self.env().account_id();
            let byte_add: &Bytes32 = address.as_ref();
            byte_add.clone()
        }

        #[ink(message)]
        pub fn get_pause_value(&self) -> bool {
            self.paused
        }

        /// Simply returns the current value of our `src_chain_id`.
        #[ink(message)]
        pub fn get_chain_id(&self) -> InkString {
            self.chain_id.clone()
        }

        #[ink(message)]
        pub fn get_deposit_nonce(&self) -> u128 {
            self.deposit_nonce
        }

        #[ink(message)]
        pub fn get_execute_record(&self, message_hash: Bytes32) -> bool {
            self.execute_record.get(&message_hash).unwrap_or(false)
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
            self.router_middleware_base.clone()
        }

        #[ink(message)]
        pub fn get_gateway(&self) -> AccountId {
            self.gateway.clone()
        }

        ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
        ///  Modifiers
        ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

        /// Modifier to make a function callable only when the contract is not paused.
        fn is_self(&self) -> Result<()> {
            if self.env().caller() != self.env().account_id() {
                debug_println!("TheSenderIsMaliciousContract");
                return Err(Error::TheSenderIsMaliciousContract());
            }
            Ok(())
        }

        /// Modifier to make a function callable only when the contract is not paused.
        fn when_not_paused(&self) -> Result<()> {
            if self.get_pause_value() {
                debug_println!("the gateway contract is paused");
                return Err(Error::TheGatewayIsPaused());
            }
            Ok(())
        }

        /// Modifier to make a function callable only when the contract is not paused.
        fn when_paused(&self) -> Result<()> {
            if !self.get_pause_value() {
                return Err(Error::TheGatewayIsUnpaused());
            }
            Ok(())
        }
    }
}
