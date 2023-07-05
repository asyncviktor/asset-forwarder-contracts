use std::str::FromStr;

use crate::{
    constants::{ADMIN_ROLE, MAX_TRANSFER_SIZE, TGAS},
    contract::*,
    events::{
        EventLog,
        EventLogVariant::{FundsDeposited, FundsPaid},
        FundsDepositedEvent, FundsPaidEvent,
    },
    external::token,
    types::{Bytes32, RelayData},
    utils::{add_u128, get_relay_data_params},
};
use near_sdk::{
    env, json_types::U128, log, near_bindgen, AccountId, Gas, Promise, PromiseOrValue,
    PromiseResult,
};
use router_wasm_bindings::ethabi::{decode, encode, ethereum_types::U256, ParamType, Token};

#[near_bindgen]
impl Voyager {
    // TODO: Add non reentrancy
    // TODO: Handle native token
    #[payable]
    pub fn ft_on_transfer(
        &mut self,
        sender_id: AccountId,
        amount: U128,
        msg: String,
    ) -> PromiseOrValue<U128> {
        if self.paused {
            env::panic_str("ft_on_transfer: contract is paused");
        }

        if amount > U128::from(MAX_TRANSFER_SIZE) {
            env::panic_str("ft_on_transfer: invalid amount");
        }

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
            1 => Self::deposit(self, sender_id, amount, payload),
            2 => return Self::i_relay(self, sender_id, amount, payload),
            _ => env::panic_str("ft_on_transfer: invalid request_type"),
        }

        PromiseOrValue::Value(U128::from(0))
    }

    #[payable]
    fn deposit(&mut self, sender_id: AccountId, amount: U128, payload: Vec<u8>) {
        if env::attached_deposit() != u128::from(self.get_deposit_fee()) {
            env::panic_str("deposit: insufficient fee");
        }

        let decoded_data: Vec<Token> = decode(
            &[
                ParamType::Uint(64),
                ParamType::FixedBytes(32),
                ParamType::Bytes,
                ParamType::Uint(64),
            ],
            &payload,
        ).expect("deposit: could not decode payload into request_type, dest_chain_id_bytes, recipient and relayer_fee_pct");

        let src_token: AccountId = env::predecessor_account_id();

        let dest_chain_id_bytes: Vec<u8> = decoded_data[1]
            .clone()
            .into_fixed_bytes()
            .expect("deposit: error in getting dest_chain_id_bytes");

        let dest_chain_id_bytes: Bytes32 = dest_chain_id_bytes
            .try_into()
            .expect("deposit: dest_chain_id_bytes is invalid");

        let recipient: Vec<u8> = decoded_data[2]
            .clone()
            .into_bytes()
            .expect("deposit: error in getting recipient");

        let relayer_fee_pct: U128 = U128::from(u128::from(
            decoded_data[3]
                .clone()
                .into_uint()
                .expect("deposit: error in getting relayer fee pct")
                .as_u64(),
        ));

        // if relayer_fee_pct > U128::from(u128::from(5_u64.pow(17))) {
        //     env::panic_str("deposit: invalid relayer fee pct");
        // }

        let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
        self.deposit_nonce = new_nonce.clone();

        let funds_deposit_event: EventLog =
            EventLog::new(FundsDeposited(vec![FundsDepositedEvent {
                amount,
                dest_chain_id_bytes,
                relayer_fee_pct,
                deposit_id: new_nonce,
                src_token,
                recipient,
                depositor: sender_id,
            }]));

        env::log_str(&funds_deposit_event.to_string());
    }

    #[payable]
    pub fn deposit_near(&mut self, payload: Vec<u8>) {
        if self.paused {
            env::panic_str("ft_on_transfer: contract is paused");
        }

        // dest_chain_id_bytes: Bytes32, recipient: Vec<u8>, amount: U128, relayer_fee_pct: U128
        let decoded_data: Vec<Token> = decode(
            &[
                ParamType::FixedBytes(32),
                ParamType::Bytes,
                ParamType::Uint(128),
                ParamType::Uint(128)
            ],
            &payload,
        ).expect("deposit_near: could not decode payload into dest_chain_id_bytes, recipient, amount and relayer_fee_pct");

        let src_token: AccountId = AccountId::from_str("native").expect("deposit_near: could not parse native token as src token");

        let dest_chain_id_bytes: Vec<u8> = decoded_data[0]
            .clone()
            .into_fixed_bytes()
            .expect("deposit_near: error in getting dest_chain_id_bytes");

        let dest_chain_id_bytes: Bytes32 = dest_chain_id_bytes
            .try_into()
            .expect("deposit_near: dest_chain_id_bytes is invalid");

        let recipient: Vec<u8> = decoded_data[1]
            .clone()
            .into_bytes()
            .expect("deposit_near: error in getting recipient");

        let amount: U128 = U128::from(u128::from(
            decoded_data[2]
                .clone()
                .into_uint()
                .expect("deposit_near: error in getting amount")
                .as_u64(),
        ));

        let relayer_fee_pct: U128 = U128::from(u128::from(
            decoded_data[3]
                .clone()
                .into_uint()
                .expect("deposit_near: error in getting relayer fee pct")
                .as_u64(),
        ));

        if env::attached_deposit() != u128::from(self.get_deposit_fee()) + u128::from(amount.clone()) {
            env::panic_str("deposit_near: insufficient fee");
        }

        if amount > U128::from(MAX_TRANSFER_SIZE) {
            env::panic_str("ft_on_transfer: invalid amount");
        }

        // if relayer_fee_pct > U128::from(u128::from(5_u64.pow(17))) {
        //     env::panic_str("deposit: invalid relayer fee pct");
        // }

        let new_nonce: U128 = add_u128(self.deposit_nonce, U128::from(1));
        self.deposit_nonce = new_nonce.clone();

        let funds_deposit_event: EventLog =
            EventLog::new(FundsDeposited(vec![FundsDepositedEvent {
                amount,
                dest_chain_id_bytes,
                relayer_fee_pct,
                deposit_id: new_nonce,
                src_token,
                recipient,
                depositor: env::predecessor_account_id(),
            }]));

        env::log_str(&funds_deposit_event.to_string());
    }

    // TODO: Add non reentrancy
    #[payable]
    fn i_relay(
        &mut self,
        sender_id: AccountId,
        amount: U128,
        payload: Vec<u8>,
    ) -> PromiseOrValue<U128> {
        if env::attached_deposit() != u128::from(self.get_relay_fee()) {
            env::panic_str("i_relay: insufficient fee");
        }

        let native_token: AccountId = AccountId::from_str("native").expect("i_relay: could not parse native token into account id");

        let decoded_data: Vec<Token> =
            decode(&[ParamType::Uint(64), get_relay_data_params()], &payload)
                .expect("i_relay: could not decode payload into relay data");
        
        let data: Vec<Token> = decoded_data[1]
            .clone()
            .into_tuple()
            .expect("i_relay: could not decode decoded data into tuple");

        let src_chain_id: Bytes32 = data[0]
            .clone()
            .into_fixed_bytes()
            .expect("i_relay: could not decode src_chain_id in relay data")
            .try_into()
            .expect("i_relay: invalid src_chain_id");

        let relayer_fee_pct: U128 = U128::from(
            data[1]
                .clone()
                .into_uint()
                .expect("i_relay: could not decode relayer_fee_pct in relay data")
                .as_u128(),
        );

        let deposit_id: U128 = U128::from(
            data[2]
                .clone()
                .into_uint()
                .expect("i_relay: could not decode deposit_id in relay data")
                .as_u128(),
        );

        let dest_token: AccountId = data[3]
            .clone()
            .into_string()
            .expect("i_relay: could not decode dest_token in relay data")
            .parse()
            .expect("i_relay: could not decode dest_token in relay data to account id");

        let recipient: Vec<u8> = data[4]
            .clone()
            .into_bytes()
            .expect("i_relay: could not decode recipient in relay data");

        let depositor: Vec<u8> = data[5]
            .clone()
            .into_bytes()
            .expect("i_relay: could not decode depositor in relay data");

        let router_address: Vec<u8> = data[6]
            .clone()
            .into_bytes()
            .expect("i_relay: could not decode router_address in relay data");

        let relay_data: RelayData = RelayData {
            amount,
            src_chain_id,
            relayer_fee_pct,
            deposit_id,
            dest_token,
            recipient,
            depositor,
            router_address,
        };

        let data: RelayData = relay_data.clone();

        let amount_token: Token = Token::Uint(U256::from(u128::from(data.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(data.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(data.deposit_id)));
        let dest_token_token: Token = Token::String(data.dest_token.clone().to_string());
        let recipient_token: Token = Token::Bytes(data.recipient.clone());
        let depositor_token: Token = Token::Bytes(data.depositor);
        let relayer_fee_pct_token: Token =
            Token::Uint(U256::from(u128::from(data.relayer_fee_pct)));

        let encoded_data: Vec<u8> = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_token_token,
            recipient_token,
            depositor_token,
            relayer_fee_pct_token,
        ]);

        let msg_hash: Bytes32 = env::keccak256(&encoded_data)
            .try_into()
            .expect("i_relay: could not get msg hash in bytes32");

        let exec_record: bool = self.get_execute_record(msg_hash.clone());

        if exec_record {
            env::panic_str("i_relay: msg already executed");
        }

        self.execute_record.insert(&msg_hash, &true);
        let recipient: AccountId = String::from_utf8(data.recipient)
            .expect("i_relay: could not decode recipient into string")
            .parse()
            .expect("i_relay: could not decode recipient into account id");

        if data.dest_token.clone() != native_token.clone() {
            token::ext(data.dest_token)
                .with_static_gas(Gas(10 * TGAS))
                .ft_transfer(recipient, data.amount, None)
                .then(
                    Self::ext(env::current_account_id())
                        .i_relay_token_transfer_callback(relay_data, msg_hash, sender_id),
                )
                .into()
        } else {
            Promise::new(recipient).transfer(u128::from(data.amount)).into()
        }
    }

    #[private]
    pub fn i_relay_token_transfer_callback(
        &mut self,
        relay_data: RelayData,
        msg_hash: Bytes32,
        token_payer: AccountId,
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
                let funds_paid_event: EventLog = EventLog::new(FundsPaid(vec![FundsPaidEvent {
                    message_hash: msg_hash,
                    forwarder: token_payer,
                    nonce: new_nonce,
                }]));

                env::log_str(&funds_paid_event.to_string());

                PromiseOrValue::Value(U128::from(0))
            }
            PromiseResult::Failed => token::ext(relay_data.dest_token)
                .ft_transfer(token_payer, relay_data.amount, None)
                .into(),
        }
    }

    pub fn i_receive(
        &mut self,
        request_sender: String,
        packet: Vec<u8>,
        src_chain_id: String,
    ) -> PromiseOrValue<Vec<u8>> {
        if env::predecessor_account_id() != self.get_gateway() {
            env::panic_str("i_receive: only gateway");
        }

        let request_sender: Bytes32 = env::keccak256(request_sender.as_bytes())
            .try_into()
            .expect("i_receive: couldn't hash the request sender address");

        if request_sender != self.get_router_middleware_base() {
            env::panic_str("i_receive: invalid request sender");
        }

        let decoded: Vec<Token> = decode(&[ParamType::Uint(64)], &packet)
            .expect("i_receive: could not get tx type while decoding packet");

        let tx_type: u64 = decoded[0]
            .clone()
            .into_uint()
            .expect("i_receive: could not get u64 tx type from packet")
            .as_u64();

        match tx_type {
            1 => return Self::refund_forwarder(self, packet),
            2 => return Self::handle_expired_tx(self, packet),
            _ => env::panic_str("i_receive: invalid tx type"),
        }
    }

    // TODO: handle refund failure scenario
    fn refund_forwarder(&mut self, packet: Vec<u8>) -> PromiseOrValue<Vec<u8>> {
        let native_token: AccountId = AccountId::from_str("native").expect("i_relay: could not parse native token into account id");

        let decoded: Vec<Token> = decode(
            &[
                ParamType::Uint(64),
                ParamType::Bytes,
                ParamType::Array(Box::new(ParamType::String)),
                ParamType::Array(Box::new(ParamType::Uint(128))),
            ],
            &packet,
        )
        .expect("refund_forwarder: could not decode the payload");

        let recipient: AccountId = decoded[1]
            .clone()
            .into_string()
            .expect("refund_forwarder: could not decode recipient address into string")
            .parse()
            .expect("refund_forwarder: could not get account id from recipient string");

        let tokens_array_token: Vec<Token> = decoded[2]
            .clone()
            .into_array()
            .expect("refund_forwarder: could not decode token addresses array from payload");
        let mut tokens_array: Vec<AccountId> = vec![];
        for i in 0..tokens_array_token.len() {
            tokens_array.push(
                tokens_array_token[i]
                    .clone()
                    .into_string()
                    .expect("refund_forwarder: could not get string out of token addresses vec")
                    .parse()
                    .expect("refund_forwarder: could not get account id from token address"),
            );
        }

        let amounts_token: Vec<Token> = decoded[3]
            .clone()
            .into_array()
            .expect("refund_forwarder: could not decode amounts array from payload");
        let mut amounts_array: Vec<U128> = vec![];
        for i in 0..amounts_token.len() {
            amounts_array.push(U128::from(
                amounts_token[i]
                    .clone()
                    .into_uint()
                    .expect("refund_forwarder: could not get uint out of amount vec")
                    .as_u128(),
            ));
        }

        if tokens_array.len() != amounts_array.len() {
            env::panic_str("refund_forwarder: array length mismatch");
        }

        let mut promise: Promise;
        if tokens_array[0] != native_token {            
            promise = token::ext(tokens_array[0].clone())
                .with_static_gas(Gas(10 * TGAS))
                .ft_transfer(recipient.clone(), amounts_array[0].clone(), None);
        } else {
            promise = Promise::new(recipient.clone()).transfer(u128::from(amounts_array[0].clone()));
        }

        for i in 1..tokens_array.len() {
            if tokens_array[i] != native_token {            
                promise = promise.and(
                    token::ext(tokens_array[i].clone())
                        .with_static_gas(Gas(10 * TGAS))
                        .ft_transfer(recipient.clone(), amounts_array[i].clone(), None),
                )
            } else {
                promise = promise.and(
                    Promise::new(recipient.clone()).transfer(u128::from(amounts_array[i].clone()))
                )
            }
        }

        promise.into()
    }

    fn handle_expired_tx(&mut self, payload: Vec<u8>) -> PromiseOrValue<Vec<u8>> {
        let native_token: AccountId = AccountId::from_str("native").expect("i_relay: could not parse native token into account id");

        let decoded: Vec<Token> = decode(
            &[
                ParamType::Uint(64),
                ParamType::Bytes,
                ParamType::String,
                ParamType::Uint(128),
            ],
            &payload,
        )
        .expect("handle_expired_tx: could not decode payload");

        let recipient: AccountId = String::from_utf8(
            decoded[1]
                .clone()
                .into_bytes()
                .expect("handle_expired_tx: could not decode recipient into bytes"),
        )
        .expect("handle_expired_tx: could not decode recipient bytes into string")
        .parse()
        .expect("handle_expired_tx: could not decode recipient string into account Id");

        let token_addr: AccountId = decoded[2]
            .clone()
            .into_string()
            .expect("handle_expired_tx: could not decode token address into string")
            .parse()
            .expect("handle_expired_tx: could not decode token address string into account Id");

        let amount: U128 = U128::from(
            decoded[3]
                .clone()
                .into_uint()
                .expect("handle_expired_tx: could not decode amount into uint")
                .as_u128(),
        );

        if token_addr != native_token {
            token::ext(token_addr)
                .with_static_gas(Gas(10 * TGAS))
                .ft_transfer(recipient, amount, None)
                .into()
        } else {
            Promise::new(recipient).transfer(u128::from(amount)).into()
        }
    }

    pub fn rescue_token(
        &self,
        token_addr: AccountId,
        amount: U128,
        recipient: AccountId,
    ) -> Promise {
        let caller: AccountId = env::predecessor_account_id();
        let has_admin_role: bool = self.has_role(ADMIN_ROLE.to_vec(), caller);

        if !has_admin_role {
            env::panic_str("rescue_token: sender must be an admin");
        }

        token::ext(token_addr)
            .with_static_gas(Gas(10 * TGAS))
            .ft_transfer(recipient, amount, None)
    }

    pub fn rescue_native(&self, recipient: AccountId) -> Promise {
        let caller: AccountId = env::predecessor_account_id();
        let has_admin_role: bool = self.has_role(ADMIN_ROLE.to_vec(), caller);

        if !has_admin_role {
            env::panic_str("rescue_native: sender must be an admin");
        }

        let balance: u128 = env::account_balance() - Self::total_storage_cost();
        Promise::new(recipient).transfer(balance)
    }

    pub fn total_storage_cost() -> u128 {
        u128::from(env::storage_usage()) * env::storage_byte_cost()
    }
}
