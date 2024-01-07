use crate::{
    constants::{
        ADMIN_ROLE, GAS_FOR_FT_TRANSFER, GAS_FOR_HANDLE_MESSAGE_CALLBACK, GAS_FOR_IRELAY_CALLBACK,
        GAS_FOR_IRELAY_TRANSFER_CALLBACK, GAS_FOR_IRELAY_TRANSFER_CALLBACK_FN,
        GAS_FOR_IRELAY_WITHOUT_MESSAGE, GAS_FOR_IRELAY_WITH_MESSAGE, MAX_TRANSFER_SIZE, TGAS,
    },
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
    types::{Bytes32, ForwarderBalances, RelayData, RelayDataMessage},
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
impl AssetForwarder {
    #[payable]
    // even for sending near, this fn can be used
    pub fn ft_on_transfer(
        &mut self,
        mut sender_id: AccountId,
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
                let ideposit_args = decode_ideposit(amount, payload);
                if ideposit_args.src_token == self.native_token {
                    sender_id = env::predecessor_account_id();
                }
                Self::i_deposit(
                    self,
                    ideposit_args.partner_id,
                    ideposit_args.dest_chain_id_bytes,
                    ideposit_args.recipient,
                    ideposit_args.src_token,
                    ideposit_args.amount,
                    ideposit_args.dest_amount,
                    ideposit_args.dest_token,
                    sender_id,
                )
            }
            2 => {
                // iDepositWithMessage
                let ideposit_args = decode_ideposit_with_message(amount, payload);
                if ideposit_args.src_token == self.native_token {
                    sender_id = env::predecessor_account_id();
                }
                Self::i_deposit_with_message(
                    self,
                    ideposit_args.partner_id,
                    ideposit_args.dest_chain_id_bytes,
                    ideposit_args.recipient,
                    ideposit_args.src_token,
                    ideposit_args.amount,
                    ideposit_args.dest_amount,
                    ideposit_args.dest_token,
                    ideposit_args.message,
                    sender_id,
                )
            }
            3 => {
                // iDepositInfoUpdate
                let deposit_info_args = decode_ideposit_info_update(amount, payload);
                if deposit_info_args.src_token == self.native_token {
                    sender_id = env::predecessor_account_id();
                }
                Self::ideposit_info_update(
                    self,
                    deposit_info_args.src_token,
                    deposit_info_args.fee_amount,
                    deposit_info_args.deposit_id,
                    deposit_info_args.initiate_withdrawal,
                    sender_id,
                )
            }
            4 => {
                // iRelay
                require!(
                    env::prepaid_gas() >= GAS_FOR_IRELAY_WITHOUT_MESSAGE,
                    "More gas is required"
                );
                let (relay_data, forwarder_router_address) = decode_i_relay_args(amount, payload);
                if relay_data.dest_token == self.native_token {
                    sender_id = env::predecessor_account_id();
                }
                return Self::i_relay(self, relay_data, forwarder_router_address, sender_id);
            }
            5 => {
                // iRelayMessage
                require!(
                    env::prepaid_gas() >= GAS_FOR_IRELAY_WITH_MESSAGE,
                    format!(
                        "More gas is required, Passed: {} || Required: {}",
                        env::prepaid_gas().0,
                        GAS_FOR_IRELAY_WITH_MESSAGE.0
                    )
                );
                let (relay_data, forwarder_router_address) =
                    decode_irelay_with_message(amount, payload);
                if relay_data.dest_token == self.native_token {
                    sender_id = env::predecessor_account_id();
                }
                Self::i_relay_with_message(self, relay_data, forwarder_router_address, sender_id)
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
        dest_token: Vec<u8>,
        sender_id: AccountId,
    ) -> PromiseOrValue<U128> {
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
                depositor: sender_id,
                dest_token,
            }]));
        if src_token == self.native_token {
            require!(
                amount == U128::from(env::attached_deposit()),
                "i_deposit: invalid amount",
            );
            env::log_str(&funds_deposit_event.to_string());
            return PromiseOrValue::Value(U128::from(0));
        }
        require!(
            src_token == env::predecessor_account_id(),
            "i_deposit: not called src contract"
        );
        env::log_str(&funds_deposit_event.to_string());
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
        dest_token: Vec<u8>,
        message: Vec<u8>,
        sender_id: AccountId,
    ) -> PromiseOrValue<U128> {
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
                    depositor: sender_id,
                    dest_token,
                    message,
                },
            ]));
        if src_token == self.native_token {
            require!(
                amount == U128::from(env::attached_deposit()),
                "i_deposit_with_message: invalid amount",
            );
            env::log_str(&funds_deposit_with_message_event.to_string());
            return PromiseOrValue::Value(U128::from(0));
        }
        require!(
            src_token == env::predecessor_account_id(),
            "i_deposit_with_message: not called src contract"
        );
        env::log_str(&funds_deposit_with_message_event.to_string());
        return PromiseOrValue::Value(U128::from(0));
    }

    #[payable]
    fn ideposit_info_update(
        &mut self,
        src_token: AccountId,
        fee_amount: U128,
        deposit_id: U128,
        initiate_withdrawal: bool,
        sender_id: AccountId,
    ) -> PromiseOrValue<U128> {
        let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
        self.deposit_nonce = new_nonce.clone();

        let mut funds_event = DepositInfoUpdateEvent {
            src_token: src_token.clone(),
            fee_amount,
            deposit_id,
            event_nonce: new_nonce,
            initiate_withdrawal,
            depositor: sender_id,
        };
        if initiate_withdrawal {
            require!(
                U128(0u128) == U128::from(env::attached_deposit()),
                "ideposit_info_update: attached amount should be 0",
            );
            funds_event.fee_amount = U128(0u128);
            let funds_deposit_event: EventLog = EventLog::new(DepositInfoUpdate(vec![funds_event]));
            env::log_str(&funds_deposit_event.to_string());
            return PromiseOrValue::Value(U128::from(0));
        }

        let funds_deposit_event: EventLog = EventLog::new(DepositInfoUpdate(vec![funds_event]));
        if src_token == self.native_token {
            require!(
                fee_amount == U128::from(env::attached_deposit()),
                "ideposit_info_update: invalid amount",
            );
            env::log_str(&funds_deposit_event.to_string());
            return PromiseOrValue::Value(U128::from(0));
        }
        require!(
            src_token == env::predecessor_account_id(),
            "ideposit_info_update: not called src contract"
        );
        env::log_str(&funds_deposit_event.to_string());
        return PromiseOrValue::Value(U128::from(0));
    }

    #[payable]
    fn i_relay(
        &mut self,
        relay_data: RelayData,
        forwarder_router_address: String,
        sender_id: AccountId,
    ) -> PromiseOrValue<U128> {
        let data: RelayData = relay_data.clone();
        let amount_token: Token = Token::Uint(U256::from(u128::from(data.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(data.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(data.deposit_id)));
        let dest_token: Token = Token::String(data.dest_token.clone().to_string());
        let recipient_token: Token = Token::Bytes(data.recipient.clone());
        let contract_address: Token = Token::Bytes(env::current_account_id().as_bytes().to_vec());

        let encoded_data: Vec<u8> = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_token,
            recipient_token,
            contract_address,
        ]);
        let msg_hash: Result<Bytes32, Vec<u8>> = env::keccak256(&encoded_data).try_into();
        if msg_hash.is_err() {
            let format_str: String = format!(
                "i_relay: could not get msg hash in bytes32, error: {:?}",
                msg_hash.unwrap_err()
            );
            env::panic_str(&format_str);
        }
        let msg_hash: Bytes32 = msg_hash.unwrap();
        let exec_record: bool = self.get_execute_record(msg_hash.clone());
        if exec_record {
            env::panic_str("i_relay: msg already executed");
        }
        let recipient: AccountId = get_account_id(data.recipient);
        // if dst token is native token which is near
        if data.dest_token.clone() == self.native_token {
            require!(
                data.amount == U128::from(env::attached_deposit()),
                "i_relay: invalid amount"
            );
            return Promise::new(recipient)
                .transfer(u128::from(data.amount))
                .then(
                    Self::ext(env::current_account_id())
                        .with_static_gas(GAS_FOR_IRELAY_CALLBACK)
                        .i_relay_callback(
                            relay_data.deposit_id,
                            relay_data.src_chain_id,
                            relay_data.dest_token,
                            relay_data.amount,
                            msg_hash,
                            sender_id,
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

        token::ext(data.dest_token)
            .with_attached_deposit(1)
            .with_static_gas(GAS_FOR_FT_TRANSFER)
            .ft_transfer(recipient, data.amount, None)
            .then(
                Self::ext(env::current_account_id())
                    .with_static_gas(GAS_FOR_IRELAY_CALLBACK)
                    .i_relay_callback(
                        relay_data.deposit_id,
                        relay_data.src_chain_id,
                        relay_data.dest_token,
                        relay_data.amount,
                        msg_hash,
                        sender_id,
                        forwarder_router_address,
                    ),
            )
            .into()
    }

    #[private]
    pub fn i_relay_callback(
        &mut self,
        deposit_id: U128,
        src_chain_id: Bytes32,
        dest_token: AccountId,
        dest_amount: U128,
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
                unreachable!();
            }
            PromiseResult::Successful(_) => {
                let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
                self.deposit_nonce = new_nonce.clone();
                self.execute_record.insert(&msg_hash, &true);
                let funds_paid_event: EventLog = EventLog::new(FundsPaid(vec![FundsPaidEvent {
                    message_hash: msg_hash,
                    forwarder: token_payer,
                    forwarder_router_address,
                    nonce: new_nonce,
                    deposit_id,
                    src_chain_id,
                    dest_token,
                    dest_amount,
                }]));
                env::log_str(&funds_paid_event.to_string());
                PromiseOrValue::Value(U128::from(0))
            }
            PromiseResult::Failed => {
                let promise: PromiseOrValue<U128>;
                if dest_token == self.native_token {
                    //TODO: there is possibility till this promise execute forwarder withdraw token from contract and this tx will fail, need to handle it in callback
                    //if  native refund native
                    promise = Promise::new(token_payer)
                        .transfer(u128::from(dest_amount))
                        .into();
                } else {
                    promise = token::ext(dest_token)
                        .with_attached_deposit(1)
                        .with_static_gas(GAS_FOR_FT_TRANSFER)
                        .ft_transfer(token_payer, dest_amount, None)
                        .into();
                }
                promise
            }
        }
    }

    #[payable]
    fn i_relay_with_message(
        &mut self,
        relay_data: RelayDataMessage,
        forwarder_router_address: String,
        sender_id: AccountId,
    ) -> PromiseOrValue<U128> {
        let data: RelayDataMessage = relay_data.clone();
        let amount_token: Token = Token::Uint(U256::from(u128::from(data.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(data.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(data.deposit_id)));
        let dest_token: Token = Token::String(data.dest_token.clone().to_string());
        let recipient_token: Token = Token::Bytes(data.recipient.clone());
        let message_token: Token = Token::Bytes(data.message);
        let contract_address: Token = Token::Bytes(env::current_account_id().as_bytes().to_vec());

        let encoded_data: Vec<u8> = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_token,
            recipient_token,
            contract_address,
            message_token,
        ]);

        let msg_hash: Result<Bytes32, Vec<u8>> = env::keccak256(&encoded_data).try_into();
        if msg_hash.is_err() {
            let format_str: String = format!(
                "i_relay_with_message: could not get msg hash in bytes32, error: {:?}",
                msg_hash.unwrap_err()
            );
            env::panic_str(&format_str);
        }
        let msg_hash: Bytes32 = msg_hash.unwrap();
        let exec_record: bool = self.get_execute_record(msg_hash.clone());
        if exec_record {
            env::panic_str("i_relay_with_message: msg already executed");
        }
        let recipient: AccountId = get_account_id(data.recipient);

        // if dst token is native token which is near
        if data.dest_token.clone() == self.native_token {
            require!(
                data.amount == U128::from(env::attached_deposit()),
                "i_relay_with_message: invalid amount"
            );

            return Promise::new(recipient)
                .transfer(u128::from(data.amount))
                .then(
                    Self::ext(env::current_account_id())
                        .with_static_gas(GAS_FOR_IRELAY_TRANSFER_CALLBACK)
                        .irelay_transfer_callback(
                            relay_data,
                            msg_hash,
                            sender_id,
                            forwarder_router_address,
                        ),
                )
                .into();
        }

        if data.dest_token.clone() != env::predecessor_account_id() {
            env::panic_str(
                "i_relay_with_message: dest token is not the same as the token transferred by the forwarder",
            );
        }

        token::ext(data.dest_token)
            .with_attached_deposit(1)
            .with_static_gas(GAS_FOR_FT_TRANSFER)
            .ft_transfer(recipient, data.amount, None)
            .then(
                Self::ext(env::current_account_id())
                    .with_static_gas(GAS_FOR_IRELAY_TRANSFER_CALLBACK)
                    .irelay_transfer_callback(
                        relay_data,
                        msg_hash,
                        sender_id,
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
                unreachable!();
            }
            PromiseResult::Successful(_) => {
                let recipient: AccountId = get_account_id(relay_data.recipient.clone());
                let receiver_gas = env::prepaid_gas()
                    .0
                    .checked_sub(
                        GAS_FOR_HANDLE_MESSAGE_CALLBACK.0 + GAS_FOR_IRELAY_TRANSFER_CALLBACK_FN.0,
                    )
                    .unwrap_or_else(|| env::panic_str("Prepaid gas overflow"));

                return interactor::ext(recipient)
                    .with_static_gas(Gas(receiver_gas))
                    .handle_message(
                        relay_data.dest_token.clone(),
                        relay_data.amount.clone(),
                        relay_data.message.clone(),
                    )
                    .then(
                        Self::ext(env::current_account_id())
                            .with_static_gas(GAS_FOR_HANDLE_MESSAGE_CALLBACK)
                            .handle_message_callback(
                                relay_data,
                                msg_hash,
                                token_payer,
                                forwarder_router_address,
                            ),
                    );
            }
            PromiseResult::Failed => {
                let promise: Promise;
                if relay_data.dest_token == self.native_token {
                    // if native refund native
                    promise = Promise::new(token_payer)
                        .transfer(u128::from(relay_data.amount))
                        .into();
                } else {
                    promise = token::ext(relay_data.dest_token)
                        .with_attached_deposit(1)
                        .with_static_gas(GAS_FOR_FT_TRANSFER)
                        .ft_transfer(token_payer, relay_data.amount, None)
                        .into();
                }
                promise
            }
        }
    }

    #[private]
    pub fn handle_message_callback(
        &mut self,
        relay_data: RelayDataMessage,
        msg_hash: Bytes32,
        token_payer: AccountId,
        forwarder_router_address: String,
    ) -> PromiseOrValue<U128> {
        let mut exec_flag: bool = false;
        let mut exec_data: Vec<u8> = vec![];

        match env::promise_result(0) {
            PromiseResult::NotReady => {
                log!(
                    "Unreachable code for: iRelay Token Transfer Request for msg hash {:?}",
                    msg_hash.clone()
                );
                unreachable!();
            }
            PromiseResult::Successful(result) => {
                let exec_data_result = near_sdk::serde_json::from_slice::<Vec<u8>>(&result);
                if exec_data_result.is_err() {
                    log!(
                        "handle_message_callback: Cannot decode exec data for eventIdentifier: {:?}, src_chain_id: {:?}",
                        relay_data.deposit_id.clone(),
                        relay_data.src_chain_id.clone()
                    );
                } else {
                    exec_data = exec_data_result.unwrap();
                    exec_flag = true;
                }
            }
            PromiseResult::Failed => {
                exec_data = Vec::new();
            }
        }
        let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
        self.deposit_nonce = new_nonce.clone();
        self.execute_record.insert(&msg_hash, &true);
        let irelay_fund_paid_with_message: EventLog =
            EventLog::new(FundsPaidWithMessage(vec![FundsPaidWithMessageEvent {
                message_hash: msg_hash,
                forwarder: token_payer,
                forwarder_router_address,
                nonce: new_nonce,
                exec_data,
                exec_flag,
                deposit_id: relay_data.deposit_id,
                src_chain_id: relay_data.src_chain_id,
                dest_amount: relay_data.amount,
                dest_token: relay_data.dest_token,
            }]));

        env::log_str(&irelay_fund_paid_with_message.to_string());
        return PromiseOrValue::Value(U128(0u128));
    }

    pub fn i_receive(
        &mut self,
        request_sender: String,
        packet: Vec<u8>,
        src_chain_id: String,
    ) -> PromiseOrValue<Vec<u8>> {
        self.when_not_paused();
        self.only_gateway();

        let request_sender: Bytes32 = env::keccak256(request_sender.as_bytes())
            .try_into()
            .expect("i_receive: couldn't hash the request sender address");
        require!(
            request_sender == self.get_router_middleware_base(),
            "i_receive: invalid request sender"
        );

        let (recipient, tokens_array, amounts_array) = decode_refund_forwarder(&packet);
        require!(
            tokens_array.len() == amounts_array.len(),
            "i_receive: array length mismatch"
        );
        let (total_gas, callback_gas) =
            self.get_gas_for_ireceive_and_callback(tokens_array.len() as u64);
        require!(
            env::prepaid_gas() >= total_gas,
            format!(
                "More gas is required, Passed: {} || Required: {}",
                env::prepaid_gas().0,
                total_gas.0
            )
        );

        let mut token_and_amounts: Vec<(AccountId, U128)> = Vec::<(AccountId, U128)>::new();
        for i in 0..amounts_array.len() {
            token_and_amounts.push((tokens_array[i].clone(), amounts_array[i].clone()));
        }
        if token_and_amounts.len() == 0 {
            env::panic_str("refund_forwarder: no balances to withdraw");
        }
        let mut promise: Promise;
        if token_and_amounts[0].0 != self.native_token.clone() {
            promise = token::ext(token_and_amounts[0].0.clone())
                .with_static_gas(GAS_FOR_FT_TRANSFER)
                .with_attached_deposit(1)
                .ft_transfer(recipient.clone(), token_and_amounts[0].1.clone(), None);
        } else {
            promise = Promise::new(recipient.clone())
                .transfer(u128::from(token_and_amounts[0].1.clone()));
        }

        for i in 1..token_and_amounts.len() {
            if token_and_amounts[i].0 != self.native_token.clone() {
                promise = promise.and(
                    token::ext(token_and_amounts[i].0.clone())
                        .with_static_gas(GAS_FOR_FT_TRANSFER)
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
                    .with_static_gas(callback_gas)
                    .i_receive_callback(recipient, token_and_amounts),
            )
            .into()
    }

    #[private]
    pub fn i_receive_callback(
        &mut self,
        forwarder: AccountId,
        token_and_amounts: Vec<(AccountId, U128)>,
    ) -> PromiseOrValue<U128> {
        let count = token_and_amounts.len() as u64;
        require!(
            env::promise_results_count() == count,
            "Length of promise results does not match with length of tokens and amounts"
        );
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
        return PromiseOrValue::Value(U128(0));
    }

    pub fn forwarder_withdraw_refund(
        &mut self,
        token_and_amounts: Vec<(AccountId, U128)>,
    ) -> Promise {
        self.when_not_paused();
        let length = token_and_amounts.len();
        let (total_gas, callback_gas) = self.get_gas_for_ireceive_and_callback(length as u64);
        require!(
            env::prepaid_gas() >= total_gas,
            format!(
                "More gas is required, Passed: {} || Required: {}",
                env::prepaid_gas().0,
                total_gas.0
            )
        );
        require!(length > 0, "token_and_amounts length should be >0 && <= 20");

        let recipient: AccountId = env::predecessor_account_id();

        for (token, amt) in token_and_amounts.clone() {
            let key = ForwarderBalances {
                token: token.clone(),
                forwarder: recipient.clone(),
            };
            let balance = self.forwarder_balances.get(&key).unwrap_or(U128::from(0));
            require!(
                balance >= amt.clone(),
                format!(
                    "token balance < amt || Token: {} and Balance: {}",
                    token.to_string().clone(),
                    u128::from(balance)
                )
            );
            let final_amt: U128 = U128::from(u128::from(balance) - amt.0);
            if final_amt == U128(0) {
                self.forwarder_balances.remove(&key);
            } else {
                self.forwarder_balances.insert(&key, &final_amt);
            }
        }

        let mut promise: Promise;
        if token_and_amounts[0].0 != self.native_token.clone() {
            promise = token::ext(token_and_amounts[0].0.clone())
                .with_attached_deposit(1)
                .with_static_gas(GAS_FOR_FT_TRANSFER)
                .ft_transfer(recipient.clone(), token_and_amounts[0].1.clone(), None);
        } else {
            promise = Promise::new(recipient.clone())
                .transfer(u128::from(token_and_amounts[0].1.clone()));
        }

        for i in 1..token_and_amounts.len() {
            if token_and_amounts[i].0 != self.native_token.clone() {
                promise = promise.and(
                    token::ext(token_and_amounts[i].0.clone())
                        .with_attached_deposit(1)
                        .with_static_gas(GAS_FOR_FT_TRANSFER)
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
                    .with_static_gas(callback_gas)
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

        if token_addr == self.native_token {
            let balance: u128 = env::account_balance() - u128::from(Self::total_storage_cost());
            require!(balance >= u128::from(amount), "balance < amount");
            return Promise::new(recipient).transfer(u128::from(amount));
        }

        token::ext(token_addr)
            .with_attached_deposit(1)
            .with_static_gas(GAS_FOR_FT_TRANSFER)
            .ft_transfer(recipient, amount, None)
    }

    pub fn total_storage_cost() -> U128 {
        U128(u128::from(env::storage_usage()) * env::storage_byte_cost())
    }

    fn when_not_paused(&mut self) {
        require!(!self.paused, "asset-forwarder: contract is paused");
    }

    fn get_gas_for_ireceive_and_callback(&self, ft_transfer_len: u64) -> (Gas, Gas) {
        let gas_for_ireceive_callback = ft_transfer_len * (5 * TGAS);
        return (
            Gas(ft_transfer_len * GAS_FOR_FT_TRANSFER.0
                + gas_for_ireceive_callback
                + GAS_FOR_FT_TRANSFER.0), // added extra 10*TGAS for fn execution
            Gas(gas_for_ireceive_callback),
        );
    }

    fn only_gateway(&mut self) {
        require!(
            env::predecessor_account_id() == self.get_gateway(),
            "i_receive: only gateway"
        );
    }
}
