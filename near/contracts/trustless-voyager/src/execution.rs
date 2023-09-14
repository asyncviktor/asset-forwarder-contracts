use std::str::FromStr;

use crate::{
    constants::{ADMIN_ROLE, MAX_TRANSFER_SIZE, TGAS},
    contract::*,
    events::{
        DepositInfoUpdateEvent, EventLog,
        EventLogVariant::{
            DepositInfoUpdate, FundsDeposited, FundsDepositedWithMessage, FundsPaid,
            FundsPaidWithMessage,
        },
        FundsDepositedEvent, FundsDepositedWithMessageEvent, FundsPaidEvent,
        FundsPaidWithMessageEvent,
    },
    external::{interactor, token},
    types::{Bytes32, RelayData, RelayDataMessage},
    utils::{
        add_u128, decode_i_relay_args, decode_ideposit_with_message, decode_irelay_with_message,
        decode_refund_forwarder, get_account_id,
    },
    utils::{decode_ideposit, decode_ideposit_info_update},
};
use near_sdk::{
    env, json_types::U128, log, near_bindgen, require, AccountId, Gas, Promise, PromiseOrValue,
    PromiseResult,
};

use router_wasm_bindings::ethabi::{decode, encode, ethereum_types::U256, ParamType, Token};

#[near_bindgen]
impl Voyager {
    #[payable]
    // even for sending near, this fn can be used
    pub fn ft_on_transfer(
        &mut self,
        sender_id: AccountId,
        amount: U128,
        msg: String,
    ) -> PromiseOrValue<U128> {
        self.when_not_paused();
        require!(
            amount < U128::from(MAX_TRANSFER_SIZE),
            "ft_on_transfer: invalid amount"
        );

        let mut payload_msg: String = msg.clone();
        if payload_msg.starts_with("0x") {
            payload_msg = String::from(&payload_msg[2..]);
        }
        let payload: Vec<u8> =
            hex::decode(payload_msg).expect("ft_on_transfer: could not decode the msg");
        let decoded: Vec<Token> = decode(&[ParamType::Uint(64)], &payload)
            .expect("ft_on_transfer: could not decode payload");
        let request_type: u64 = decoded[0]
            .clone()
            .into_uint()
            .expect("ft_on_transfer: could not decode payload into request type")
            .as_u64();

        match request_type {
            1 => {
                // iDeposit
                let isend_args = decode_ideposit(amount, payload);
                Self::i_deposit(
                    self,
                    isend_args.partner_id,
                    isend_args.dest_chain_id_bytes,
                    isend_args.recipient,
                    isend_args.src_token,
                    isend_args.amount,
                    isend_args.dest_amount,
                )
            }
            2 => {
                // iDepositWithMessage
                let ideposit_args = decode_ideposit_with_message(amount, payload);
                Self::i_deposit_with_message(
                    self,
                    ideposit_args.partner_id,
                    ideposit_args.dest_chain_id_bytes,
                    ideposit_args.recipient,
                    ideposit_args.src_token,
                    ideposit_args.amount,
                    ideposit_args.dest_amount,
                    ideposit_args.message,
                )
            }
            3 => {
                // iDepositInfoUpdate
                let deposit_info_args = decode_ideposit_info_update(amount, payload);
                Self::ideposit_info_update(
                    self,
                    deposit_info_args.src_token,
                    deposit_info_args.fee_amount,
                    deposit_info_args.deposit_id,
                    deposit_info_args.initiate_withdrawal,
                )
            }
            4 => {
                // iRelay
                let (relay_data, forwarder_router_address) = decode_i_relay_args(amount, payload);
                return Self::i_relay(self, relay_data, forwarder_router_address);
            }
            5 => {
                // iRelayMessage
                let (relay_data, forwarder_router_address) =
                    decode_irelay_with_message(amount, payload);
                Self::i_relay_with_message(self, relay_data, forwarder_router_address)
            }
            _ => env::panic_str("ft_on_transfer: invalid request_type"),
        }
    }

    #[payable]
    fn i_deposit(
        &mut self,
        partner_id: U128,
        dest_chain_id_bytes: Bytes32,
        recipient: Vec<u8>,
        src_token: AccountId,
        amount: U128,
        dest_amount: U128,
    ) -> PromiseOrValue<U128> {
        require!(
            dest_amount <= amount,
            "i_send: invalid amount, dest_amount > amount"
        );
        require!(
            !self.deposit_lock,
            "i_send: deposit locked, please don't try to reenter"
        );
        Self::set_deposit_lock(self);

        let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
        self.deposit_nonce = new_nonce.clone();

        let funds_deposit_event: EventLog =
            EventLog::new(FundsDeposited(vec![FundsDepositedEvent {
                partner_id,
                amount,
                dest_chain_id_bytes,
                dest_amount,
                deposit_id: new_nonce,
                src_token: src_token.clone(),
                recipient,
                depositor: env::signer_account_id(),
            }]));

        env::log_str(&funds_deposit_event.to_string());
        if src_token == AccountId::from_str("native").unwrap() {
            require!(
                amount == U128::from(env::attached_deposit()),
                "i_send: invalid amount",
            );
            Self::set_deposit_lock(self);
            return PromiseOrValue::Value(U128::from(0));
        }
        //TODO: any body reach this point and emit false fund_deposit_event
        require!(
            src_token == env::predecessor_account_id(),
            "i_send: not called src contract"
        );

        Self::set_deposit_lock(self);
        return PromiseOrValue::Value(U128::from(0));
    }

    #[payable]
    fn i_deposit_with_message(
        &mut self,
        partner_id: U128,
        dest_chain_id_bytes: Bytes32,
        recipient: Vec<u8>,
        src_token: AccountId,
        amount: U128,
        dest_amount: U128,
        message: Vec<u8>,
    ) -> PromiseOrValue<U128> {
        require!(
            dest_amount <= amount,
            "ideposit_with_message: invalid amount, dest_amount > amount"
        );
        require!(
            !self.deposit_with_message_lock,
            "ideposit_with_message: deposit with message locked"
        );
        Self::set_deposit_with_message_lock(self);

        let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
        self.deposit_nonce = new_nonce.clone();

        let funds_deposit_with_message_event: EventLog =
            EventLog::new(FundsDepositedWithMessage(vec![
                FundsDepositedWithMessageEvent {
                    partner_id,
                    amount,
                    dest_chain_id_bytes,
                    dest_amount,
                    deposit_id: new_nonce,
                    src_token: src_token.clone(),
                    recipient,
                    depositor: env::signer_account_id(),
                    message,
                },
            ]));
        env::log_str(&funds_deposit_with_message_event.to_string());

        if src_token == AccountId::from_str("native").unwrap() {
            require!(
                amount == U128::from(env::attached_deposit()),
                "i_send: invalid amount",
            );
            Self::set_deposit_lock(self);
            return PromiseOrValue::Value(U128::from(0));
        }
        //TODO: any body reach this point and emit false funds_deposit_with_message_event
        require!(
            src_token == env::predecessor_account_id(),
            "i_send: not called src contract"
        );

        Self::set_deposit_with_message_lock(self);
        return PromiseOrValue::Value(U128::from(0));
    }

    #[payable]
    fn ideposit_info_update(
        &mut self,
        src_token: AccountId,
        fee_amount: U128,
        deposit_id: U128,
        initiate_withdrawal: bool,
    ) -> PromiseOrValue<U128> {
        require!(!self.deposit_info_lock, "ideposit_info_update: locked");
        Self::set_deposit_info_lock(self);

        let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
        self.deposit_nonce = new_nonce.clone();

        let mut funds_event = DepositInfoUpdateEvent {
            src_token: src_token.clone(),
            fee_amount,
            deposit_id,
            event_nonce: new_nonce,
            initiate_withdrawal,
            depositor: env::predecessor_account_id(),
        };
        if initiate_withdrawal {
            require!(
                U128(0u128) == U128::from(env::attached_deposit()),
                "i_send: attached amount should be 0",
            );
            Self::set_deposit_lock(self);
            funds_event.fee_amount = U128(0u128);
            let funds_deposit_event: EventLog = EventLog::new(DepositInfoUpdate(vec![funds_event]));
            env::log_str(&funds_deposit_event.to_string());
            return PromiseOrValue::Value(U128::from(0));
        }

        let funds_deposit_event: EventLog = EventLog::new(DepositInfoUpdate(vec![funds_event]));
        env::log_str(&funds_deposit_event.to_string());

        if src_token == AccountId::from_str("native").unwrap() {
            require!(
                fee_amount == U128::from(env::attached_deposit()),
                "i_send: invalid amount",
            );
            Self::set_deposit_info_lock(self);
            return PromiseOrValue::Value(U128::from(0));
        }

        //TODO: any body reach this point and emit false fund_deposit_event
        require!(
            src_token == env::predecessor_account_id(),
            "i_send: not called src contract"
        );

        Self::set_deposit_info_lock(self);
        return PromiseOrValue::Value(U128::from(0));
    }

    #[payable]
    fn i_relay(
        &mut self,
        relay_data: RelayData,
        forwarder_router_address: String,
    ) -> PromiseOrValue<U128> {
        require!(
            !self.relay_lock,
            "i_relay: relay locked, please don't try to reenter",
        );
        Self::set_relay_lock(self);

        let data: RelayData = relay_data.clone();
        let amount_token: Token = Token::Uint(U256::from(u128::from(data.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(data.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(data.deposit_id)));
        let dest_token: Token = Token::String(data.dest_token.clone().to_string());
        let recipient_token: Token = Token::Bytes(data.recipient.clone());
        let depositor_token: Token = Token::Bytes(data.depositor);
        let contract_address: Token = Token::Bytes(env::current_account_id().as_bytes().to_vec());

        let encoded_data: Vec<u8> = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_token,
            recipient_token,
            depositor_token,
            contract_address,
        ]);

        let msg_hash: Result<Bytes32, Vec<u8>> = env::keccak256(&encoded_data).try_into();
        if msg_hash.is_err() {
            Self::set_relay_lock(self);
            let format_str: String = format!(
                "i_relay: could not get msg hash in bytes32, error: {:?}",
                msg_hash.unwrap_err()
            );
            env::panic_str(&format_str);
        }
        let msg_hash: Bytes32 = msg_hash.unwrap();
        let exec_record: bool = self.get_execute_record(msg_hash.clone());
        if exec_record {
            Self::set_relay_lock(self);
            env::panic_str("i_relay: msg already executed");
        }
        self.execute_record.insert(&msg_hash, &true);
        let recipient: AccountId = get_account_id(data.recipient);

        // if dst token is native token which is near
        if data.dest_token.clone() == AccountId::from_str("native").unwrap() {
            require!(
                data.amount == U128::from(env::attached_deposit()),
                "i_send: invalid amount"
            );
            return Promise::new(recipient)
                .transfer(u128::from(data.amount))
                .then(Self::ext(env::current_account_id()).i_relay_callback(
                    relay_data.dest_token,
                    relay_data.amount,
                    msg_hash,
                    env::signer_account_id(),
                    forwarder_router_address,
                ))
                .into();
        }

        if data.dest_token.clone() != env::predecessor_account_id() {
            env::panic_str(
                "i_relay: dest token is not the same as the token transferred by the forwarder",
            );
        }
        //TODO: how to verify amount sent via token contract == relay_data.amount, else anybody can defeat
        token::ext(data.dest_token)
            .with_attached_deposit(1)
            .with_static_gas(Gas(10 * TGAS))
            .ft_transfer(recipient, data.amount, None)
            .then(Self::ext(env::current_account_id()).i_relay_callback(
                relay_data.dest_token,
                relay_data.amount,
                msg_hash,
                env::signer_account_id(),
                forwarder_router_address,
            ))
            .into()
    }

    #[private]
    pub fn i_relay_callback(
        &mut self,
        dest_token: AccountId,
        amount: U128,
        msg_hash: Bytes32,
        token_payer: AccountId,
        forwarder_router_address: String,
    ) -> PromiseOrValue<U128> {
        match env::promise_result(0) {
            PromiseResult::NotReady => {
                log!(
                    "Unreachable code for: iRelay Token Transfer Request for msg hash {:?}",
                    msg_hash.clone()
                );
                Self::set_relay_lock(self);
                unreachable!();
            }
            PromiseResult::Successful(_) => {
                let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
                self.deposit_nonce = new_nonce.clone();
                let funds_paid_event: EventLog = EventLog::new(FundsPaid(vec![FundsPaidEvent {
                    message_hash: msg_hash,
                    forwarder: token_payer,
                    forwarder_router_address,
                    nonce: new_nonce,
                }]));
                env::log_str(&funds_paid_event.to_string());
                Self::set_relay_lock(self);
                PromiseOrValue::Value(U128::from(0))
            }
            PromiseResult::Failed => {
                self.execute_record.insert(&msg_hash, &false); //TODO: do i have to make it false here?
                let promise: PromiseOrValue<U128>;
                if dest_token == AccountId::from_str("native").unwrap() {
                    //if  native refund native
                    promise = Promise::new(token_payer)
                        .transfer(u128::from(amount))
                        .into();
                } else {
                    promise = token::ext(dest_token)
                        .with_attached_deposit(1)
                        .ft_transfer(token_payer, amount, None)
                        .into();
                }
                Self::set_relay_lock(self);
                promise
            }
        }
    }

    #[payable]
    fn i_relay_with_message(
        &mut self,
        relay_data: RelayDataMessage,
        forwarder_router_address: String,
    ) -> PromiseOrValue<U128> {
        require!(
            !self.relay_with_message_lock,
            "i_relay: relay with message locked, please don't try to reenter",
        );
        Self::set_relay_with_message_lock(self);

        let data: RelayDataMessage = relay_data.clone();
        let amount_token: Token = Token::Uint(U256::from(u128::from(data.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(data.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(data.deposit_id)));
        let dest_token: Token = Token::String(data.dest_token.clone().to_string());
        let recipient_token: Token = Token::Bytes(data.recipient.clone());
        let depositor_token: Token = Token::Bytes(data.depositor);
        let message_token: Token = Token::Bytes(data.message);
        let contract_address: Token = Token::Bytes(env::current_account_id().as_bytes().to_vec());

        let encoded_data: Vec<u8> = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_token,
            recipient_token,
            depositor_token,
            contract_address,
            message_token,
        ]);

        let msg_hash: Result<Bytes32, Vec<u8>> = env::keccak256(&encoded_data).try_into();
        if msg_hash.is_err() {
            Self::set_relay_lock(self);
            let format_str: String = format!(
                "i_relay_message: could not get msg hash in bytes32, error: {:?}",
                msg_hash.unwrap_err()
            );
            env::panic_str(&format_str);
        }
        let msg_hash: Bytes32 = msg_hash.unwrap();
        let exec_record: bool = self.get_execute_record(msg_hash.clone());
        if exec_record {
            Self::set_relay_lock(self);
            env::panic_str("i_relay: msg already executed");
        }
        self.execute_record.insert(&msg_hash, &true);
        let recipient: AccountId = get_account_id(data.recipient);

        // if dst token is native token which is near
        if data.dest_token.clone() == AccountId::from_str("native").unwrap() {
            require!(
                data.amount == U128::from(env::attached_deposit()),
                "i_send: invalid amount"
            );
            return Promise::new(recipient)
                .transfer(u128::from(data.amount))
                .then(
                    Self::ext(env::current_account_id()).irelay_transfer_callback(
                        relay_data,
                        msg_hash,
                        env::signer_account_id(),
                        forwarder_router_address,
                    ),
                )
                .into();
        }

        if data.dest_token.clone() != env::predecessor_account_id() {
            env::panic_str(
                "i_relay: dest token is not the same as the token transferred by the forwarder",
            );
        }
        //TODO: how to verify amount sent via token contract == relay_data.amount, else anybody can defeat
        token::ext(data.dest_token)
            .with_attached_deposit(1)
            .with_static_gas(Gas(10 * TGAS))
            .ft_transfer(recipient, data.amount, None)
            .then(
                Self::ext(env::current_account_id()).irelay_transfer_callback(
                    relay_data,
                    msg_hash,
                    env::signer_account_id(),
                    forwarder_router_address,
                ),
            )
            .into()
    }

    #[private]
    pub fn irelay_transfer_callback(
        &mut self,
        relay_data: RelayDataMessage,
        msg_hash: Bytes32,
        token_payer: AccountId,
        forwarder_router_address: String,
    ) -> Promise {
        match env::promise_result(0) {
            PromiseResult::NotReady => {
                log!(
                    "Unreachable code for: iRelay Token Transfer Request for msg hash {:?}",
                    msg_hash.clone()
                );
                Self::set_relay_with_message_lock(self);
                unreachable!();
            }
            PromiseResult::Successful(_) => {
                let recipient: AccountId = get_account_id(relay_data.recipient.clone());
                return interactor::ext(recipient)
                    .with_static_gas(Gas(5 * TGAS))
                    .handle_voyager_message(
                        relay_data.dest_token.clone(),
                        relay_data.amount.clone(),
                        relay_data.message.clone(),
                    )
                    .then(
                        Self::ext(env::current_account_id())
                            .with_static_gas(Gas(5 * TGAS))
                            .handle_voyager_message_callback(
                                relay_data,
                                msg_hash,
                                token_payer,
                                forwarder_router_address,
                            ),
                    )
                    .into();
            }
            PromiseResult::Failed => {
                self.execute_record.insert(&msg_hash, &false);
                let promise: Promise;
                if relay_data.dest_token == AccountId::from_str("native").unwrap() {
                    // if native refund native
                    promise = Promise::new(token_payer)
                        .transfer(u128::from(relay_data.amount))
                        .into();
                } else {
                    promise = token::ext(relay_data.dest_token)
                        .with_attached_deposit(1)
                        .ft_transfer(token_payer, relay_data.amount, None)
                        .into();
                }
                Self::set_relay_with_message_lock(self);
                promise
            }
        }
    }

    #[private]
    pub fn handle_voyager_message_callback(
        &mut self,
        relay_data: RelayDataMessage,
        msg_hash: Bytes32,
        token_payer: AccountId,
        forwarder_router_address: String,
    ) {
        let mut exec_flag: bool = false;
        let exec_data: Vec<u8>;

        match env::promise_result(0) {
            PromiseResult::NotReady => {
                log!(
                    "Unreachable code for: iRelay Token Transfer Request for msg hash {:?}",
                    msg_hash.clone()
                );
                Self::set_relay_with_message_lock(self);
                unreachable!();
            }
            PromiseResult::Successful(result) => {
                let exec_data_result = near_sdk::serde_json::from_slice::<Vec<u8>>(&result);
                if exec_data_result.is_err() {
                    Self::set_relay_with_message_lock(self);
                    let format_error_string: String = format!(
                        "i_receive: Cannot decode exec data for eventIdentifier: {:?}, src_chain_id: {:?}",
                        relay_data.deposit_id.clone(),
                        relay_data.src_chain_id.clone()
                    );
                    env::panic_str(&format_error_string); //TODO: should not panic else set_relay_with_message_lock will forever will be locked
                }

                exec_data = exec_data_result.unwrap();
                exec_flag = true;
            }
            PromiseResult::Failed => {
                exec_data = Vec::new();
            }
        }

        let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
        self.deposit_nonce = new_nonce.clone();
        let irelay_fund_paid_with_message: EventLog =
            EventLog::new(FundsPaidWithMessage(vec![FundsPaidWithMessageEvent {
                message_hash: msg_hash,
                forwarder: token_payer,
                forwarder_router_address,
                nonce: new_nonce,
                exec_data,
                exec_flag,
            }]));

        env::log_str(&irelay_fund_paid_with_message.to_string());
        Self::set_relay_with_message_lock(self);
    }

    #[payable]
    pub fn i_receive(
        &mut self,
        request_sender: String,
        packet: Vec<u8>,
        src_chain_id: String,
    ) -> PromiseOrValue<Vec<u8>> {
        self.when_not_paused();
        self.only_gateway();

        require!(
            !self.withdraw_refund_lock,
            "forwarder_withdraw_refund: function locked, pls don't try to reenter"
        );
        Self::set_withdraw_refund_lock(self);

        let request_sender: Bytes32 = env::keccak256(request_sender.as_bytes())
            .try_into()
            .expect("i_receive: couldn't hash the request sender address");
        require!(
            request_sender == self.get_router_middleware_base(),
            "i_receive: invalid request sender"
        );

        let native_token: AccountId = AccountId::from_str("native").unwrap();
        let (recipient, tokens_array, amounts_array) = decode_refund_forwarder(&packet);
        require!(
            tokens_array.len() == amounts_array.len(),
            "i_receive: array length mismatch"
        );

        for i in 0..amounts_array.len() {
            Self::add_forwarder_balance(
                self,
                recipient.clone(),
                tokens_array[i].clone(),
                amounts_array[i].clone(),
            );
        }
        let token_and_amounts: Vec<(AccountId, U128)> =
            self.get_all_forwarder_balance(recipient.clone());
        if token_and_amounts.len() == 0 {
            env::panic_str("refund_forwarder: no balances to withdraw");
        }
        Self::reset_all_forwarder_balance(self, recipient.clone());
        let mut promise: Promise;
        // initialize promise by 0 idx
        if token_and_amounts[0].0 != native_token {
            promise = token::ext(token_and_amounts[0].0.clone())
                .with_static_gas(Gas(10 * TGAS))
                .with_attached_deposit(1)
                .ft_transfer(recipient.clone(), token_and_amounts[0].1.clone(), None);
        } else {
            promise = Promise::new(recipient.clone())
                .transfer(u128::from(token_and_amounts[0].1.clone()));
        }
        for i in 1..token_and_amounts.len() {
            if token_and_amounts[i].0 != native_token {
                promise = promise.and(
                    token::ext(token_and_amounts[i].0.clone())
                        .with_static_gas(Gas(10 * TGAS))
                        .with_attached_deposit(1)
                        .ft_transfer(recipient.clone(), token_and_amounts[i].1.clone(), None),
                )
            } else {
                promise = promise.and(
                    Promise::new(recipient.clone())
                        .transfer(u128::from(token_and_amounts[i].1.clone())),
                )
            }
        }
        promise
            .then(
                Self::ext(env::current_account_id())
                    .withdraw_callback(recipient, token_and_amounts),
            )
            .into()
    }

    #[payable]
    pub fn withdraw_refund(&mut self) -> Promise {
        self.when_not_paused();
        require!(
            !self.withdraw_refund_lock,
            "withdraw_refund: function locked, pls don't try to reenter"
        );
        Self::set_withdraw_refund_lock(self);
        let native_token: AccountId = AccountId::from_str("native").unwrap();
        let recipient: AccountId = env::predecessor_account_id();

        let token_and_amounts: Vec<(AccountId, U128)> =
            self.get_all_forwarder_balance(recipient.clone());

        if token_and_amounts.len() == 0 {
            Self::set_withdraw_refund_lock(self);
            env::panic_str("withdraw_refund: no balances left to withdraw");
        }

        Self::reset_all_forwarder_balance(self, recipient.clone());
        let mut promise: Promise;
        if token_and_amounts[0].0 != native_token {
            promise = token::ext(token_and_amounts[0].0.clone())
                .with_attached_deposit(1)
                .with_static_gas(Gas(10 * TGAS))
                .ft_transfer(recipient.clone(), token_and_amounts[0].1.clone(), None);
        } else {
            promise = Promise::new(recipient.clone())
                .transfer(u128::from(token_and_amounts[0].1.clone()));
        }

        for i in 1..token_and_amounts.len() {
            if token_and_amounts[i].0 != native_token {
                promise = promise.and(
                    token::ext(token_and_amounts[i].0.clone())
                        .with_attached_deposit(1)
                        .with_static_gas(Gas(10 * TGAS))
                        .ft_transfer(recipient.clone(), token_and_amounts[i].1.clone(), None),
                )
            } else {
                promise = promise.and(
                    Promise::new(recipient.clone())
                        .transfer(u128::from(token_and_amounts[i].1.clone())),
                )
            }
        }

        promise
            .then(
                Self::ext(env::current_account_id())
                    .i_receive_callback(recipient, token_and_amounts),
            )
            .into()
    }

    #[private]
    pub fn i_receive_callback(
        &mut self,
        forwarder: AccountId,
        token_and_amounts: Vec<(AccountId, U128)>,
    ) {
        let count: u64 = env::promise_results_count();
        if count != token_and_amounts.len() as u64 {
            log!("Length of promise results does not match with length of tokens and amounts");
        }

        log!("Token and amounts: {:?}", token_and_amounts.clone());

        for i in 0..count {
            match env::promise_result(i) {
                PromiseResult::NotReady => {
                    let idx: usize = i as usize;
                    log!("Unreachable code for: refund_forwarder",);

                    Self::add_forwarder_balance(
                        self,
                        forwarder.clone(),
                        token_and_amounts[idx].clone().0,
                        token_and_amounts[idx].clone().1,
                    );
                    unreachable!();
                }
                PromiseResult::Successful(_res) => {
                    log!(&format!(
                        "refund_forwarder: promise successful for index {}",
                        i
                    ));
                }
                PromiseResult::Failed => {
                    let idx: usize = i as usize;
                    log!(&format!(
                        "refund_forwarder: promise failed for index {}",
                        idx
                    ));
                    Self::add_forwarder_balance(
                        self,
                        forwarder.clone(),
                        token_and_amounts[idx].clone().0,
                        token_and_amounts[idx].clone().1,
                    );
                }
            }
        }
    }

    #[payable]
    pub fn forwarder_withdraw_refund(&mut self) -> Promise {
        self.when_not_paused();

        require!(
            !self.forwarder_withdraw_refund_lock,
            "forwarder_withdraw_refund: function locked, pls don't try to reenter"
        );

        Self::set_forwarder_withdraw_refund_lock(self);

        let native_token: AccountId = AccountId::from_str("native").unwrap();
        let recipient: AccountId = env::predecessor_account_id();

        let token_and_amounts: Vec<(AccountId, U128)> =
            self.get_all_forwarder_balance(recipient.clone());

        if token_and_amounts.len() == 0 {
            Self::set_forwarder_withdraw_refund_lock(self);
            env::panic_str("forwarder_withdraw_refund: no balances left to withdraw");
        }

        Self::reset_all_forwarder_balance(self, recipient.clone());

        let mut promise: Promise;
        if token_and_amounts[0].0 != native_token {
            promise = token::ext(token_and_amounts[0].0.clone())
                .with_attached_deposit(1)
                .with_static_gas(Gas(10 * TGAS))
                .ft_transfer(recipient.clone(), token_and_amounts[0].1.clone(), None);
        } else {
            promise = Promise::new(recipient.clone())
                .transfer(u128::from(token_and_amounts[0].1.clone()));
        }

        for i in 1..token_and_amounts.len() {
            if token_and_amounts[i].0 != native_token {
                promise = promise.and(
                    token::ext(token_and_amounts[i].0.clone())
                        .with_attached_deposit(1)
                        .with_static_gas(Gas(10 * TGAS))
                        .ft_transfer(recipient.clone(), token_and_amounts[i].1.clone(), None),
                )
            } else {
                promise = promise.and(
                    Promise::new(recipient.clone())
                        .transfer(u128::from(token_and_amounts[i].1.clone())),
                )
            }
        }

        Self::set_forwarder_withdraw_refund_lock(self);

        promise
            .then(
                Self::ext(env::current_account_id())
                    .i_receive_callback(recipient, token_and_amounts),
            )
            .into()
    }

    // TODO: do we need this? We should not have it like this as this will
    // not be decentralized. We should have withdraw fees instead using ireceive
    pub fn rescue_funds(
        &self,
        token_addr: AccountId,
        amount: U128,
        recipient: AccountId,
    ) -> Promise {
        require!(
            self.has_role(ADMIN_ROLE.to_vec(), env::predecessor_account_id()),
            "rescue_token: sender must be an admin"
        );

        if token_addr == AccountId::from_str("native").unwrap() {
            let balance: u128 = env::account_balance() - Self::total_storage_cost();
            return Promise::new(recipient).transfer(balance);
        }

        token::ext(token_addr)
            .with_attached_deposit(1)
            .with_static_gas(Gas(10 * TGAS))
            .ft_transfer(recipient, amount, None)
    }

    pub fn total_storage_cost() -> u128 {
        u128::from(env::storage_usage()) * env::storage_byte_cost()
    }

    fn when_not_paused(&mut self) {
        require!(!self.paused, "voyager: contract is paused");
    }

    fn only_gateway(&mut self) {
        require!(
            env::predecessor_account_id() == self.get_gateway(),
            "i_receive: only gateway"
        );
    }
}
