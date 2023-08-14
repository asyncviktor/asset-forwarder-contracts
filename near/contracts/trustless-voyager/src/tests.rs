use std::str::FromStr;

use crate::{
    constants::{ADMIN_ROLE, MAX_TRANSFER_SIZE, PAUSER, RESOURCE_SETTER},
    contract::Voyager,
    types::{Bytes32, RelayData, RelayDataMessage},
};
use near_sdk::{
    env, json_types::U128, test_utils::VMContextBuilder, testing_env, AccountId, Balance,
};
use router_wasm_bindings::ethabi::{encode, ethereum_types::U256, Token};

pub const CHAIN_ID: &str = "near-testnet";
pub const ROUTER_MIDDLEWARE_BASE: &str = "middleware";
pub const GATEWAY: &str = "gateway";
pub const CHAIN_ID_VEC: [u8; 32] = [
    1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1,
    2,
];

fn init_voyager() -> Voyager {
    let voyager: Voyager = Voyager::new(
        CHAIN_ID.to_string(),
        ROUTER_MIDDLEWARE_BASE.to_string(),
        AccountId::from_str(GATEWAY).unwrap(),
    );

    voyager
}

// Auxiliar fn: create a mock context
fn set_context(predecessor: &str, amount: Balance) {
    let mut builder = VMContextBuilder::new();
    builder.predecessor_account_id(predecessor.parse().unwrap());
    builder.attached_deposit(amount);

    testing_env!(builder.build());
}

fn get_msg_hash(relay_data: RelayData, contract_address: AccountId) -> Bytes32 {
    let amount_token: Token = Token::Uint(U256::from(u128::from(relay_data.amount.clone())));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
    let dest_token_token: Token = Token::String(relay_data.dest_token.to_string());
    let recipient_token: Token = Token::Bytes(relay_data.recipient);
    let depositor_token: Token = Token::Bytes(relay_data.depositor);
    let contract_address_token: Token = Token::Bytes(contract_address.as_bytes().to_vec());

    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        contract_address_token.clone(),
    ]);

    return env::keccak256(&encoded_data).try_into().unwrap();
}

fn get_msg_hash_irelay_message(
    relay_data: RelayDataMessage,
    contract_address: AccountId,
) -> Bytes32 {
    let amount_token: Token = Token::Uint(U256::from(u128::from(relay_data.amount.clone())));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
    let dest_token_token: Token = Token::String(relay_data.dest_token.to_string());
    let recipient_token: Token = Token::Bytes(relay_data.recipient);
    let depositor_token: Token = Token::Bytes(relay_data.depositor);
    let contract_address_token: Token = Token::Bytes(contract_address.as_bytes().to_vec());
    let msg_token: Token = Token::Bytes(relay_data.message);

    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        contract_address_token,
        msg_token,
    ]);

    return env::keccak256(&encoded_data).try_into().unwrap();
}

fn get_isend_payload(
    partner_id: U128,
    dest_chain_id_bytes: Bytes32,
    recipient: Vec<u8>,
    src_token: AccountId,
    dest_amount: U128,
) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(1u32));
    let partner_id_token: Token = Token::Uint(U256::from(u128::from(partner_id.clone())));
    let dest_chain_id_bytes_token: Token = Token::FixedBytes(dest_chain_id_bytes.to_vec());
    let recipient_token: Token = Token::Bytes(recipient);
    let src_token_token: Token = Token::String(src_token.to_string());
    let dest_amount_token: Token = Token::Uint(U256::from(u128::from(dest_amount.clone())));

    encode(&[
        request_type_token,
        partner_id_token,
        dest_chain_id_bytes_token,
        recipient_token,
        src_token_token,
        dest_amount_token,
    ])
}

fn get_isend_payload_with_message(
    partner_id: U128,
    dest_chain_id_bytes: Bytes32,
    recipient: Vec<u8>,
    src_token: AccountId,
    dest_amount: U128,
    message: Vec<u8>,
) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(2u32));
    let partner_id_token: Token = Token::Uint(U256::from(u128::from(partner_id.clone())));
    let dest_chain_id_bytes_token: Token = Token::FixedBytes(dest_chain_id_bytes.to_vec());
    let recipient_token: Token = Token::Bytes(recipient);
    let src_token_token: Token = Token::String(src_token.to_string());
    let dest_amount_token: Token = Token::Uint(U256::from(u128::from(dest_amount.clone())));
    let message_token: Token = Token::Bytes(message);

    encode(&[
        request_type_token,
        partner_id_token,
        dest_chain_id_bytes_token,
        recipient_token,
        src_token_token,
        dest_amount_token,
        message_token,
    ])
}

fn get_irelay_payload(relay_data: RelayData, forwarder_router_address: String) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(4u32));

    let src_chain_id_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
    let dest_token: Token = Token::String(relay_data.dest_token.clone().to_string());
    let recipient_token: Token = Token::Bytes(relay_data.recipient.clone());
    let depositor_token: Token = Token::Bytes(relay_data.depositor);
    let router_address_token: Token = Token::Bytes(relay_data.router_address);
    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_token,
        deposit_id_token,
        dest_token,
        recipient_token,
        depositor_token,
        router_address_token,
    ]);

    let forwarder_router_address_token: Token = Token::String(forwarder_router_address);

    encode(&[
        request_type_token,
        relay_data_token,
        forwarder_router_address_token,
    ])
}

fn get_irelay_message_payload(
    relay_data: RelayDataMessage,
    forwarder_router_address: String,
) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(5u32));

    let src_chain_id_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
    let dest_token: Token = Token::String(relay_data.dest_token.clone().to_string());
    let recipient_token: Token = Token::Bytes(relay_data.recipient.clone());
    let depositor_token: Token = Token::Bytes(relay_data.depositor);
    let router_address_token: Token = Token::Bytes(relay_data.router_address);
    let message_token: Token = Token::Bytes(relay_data.message);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_token,
        deposit_id_token,
        dest_token,
        recipient_token,
        depositor_token,
        router_address_token,
        message_token,
    ]);

    let forwarder_router_address_token: Token = Token::String(forwarder_router_address);

    encode(&[
        request_type_token,
        relay_data_token,
        forwarder_router_address_token,
    ])
}

#[test]
fn test_basic_getters() {
    let voyager: Voyager = init_voyager();
    let chain_id: String = voyager.get_chain_id();
    let middleware: Bytes32 = voyager.get_router_middleware_base();
    let gateway: AccountId = voyager.get_gateway();
    let deposit_nonce: U128 = voyager.get_deposit_nonce();
    let paused: bool = voyager.is_paused();
    let has_admin_role: bool = voyager.has_role(ADMIN_ROLE.to_vec(), env::predecessor_account_id());
    let has_resource_setter_role: bool =
        voyager.has_role(RESOURCE_SETTER.to_vec(), env::predecessor_account_id());
    let has_pauser_role: bool = voyager.has_role(PAUSER.to_vec(), env::predecessor_account_id());

    let router_middleware: Bytes32 = env::keccak256(ROUTER_MIDDLEWARE_BASE.as_bytes())
        .try_into()
        .unwrap();

    assert_eq!(&chain_id, CHAIN_ID);
    assert_eq!(middleware, router_middleware);
    assert_eq!(gateway.to_string(), GATEWAY);
    assert_eq!(deposit_nonce.0, 0);
    assert_eq!(paused, false);
    assert_eq!(has_admin_role, true);
    assert_eq!(has_resource_setter_role, true);
    assert_eq!(has_pauser_role, true);
}

#[test]
fn test_basic_setters() {
    let mut voyager: Voyager = init_voyager();
    let chain_id_new: &str = "chain_id";
    let router_middleware_new: &str = "router_middleware";
    let gateway_new: &str = "gateway_new";

    voyager.set_chain_id(chain_id_new.to_string());
    voyager.set_router_middleware_base(router_middleware_new.to_string());
    voyager.set_gateway(AccountId::from_str(gateway_new).unwrap());
    voyager.pause();
    voyager.grant_role(
        ADMIN_ROLE.to_vec(),
        AccountId::from_str(gateway_new).unwrap(),
    );

    let chain_id: String = voyager.get_chain_id();
    let middleware: Bytes32 = voyager.get_router_middleware_base();
    let gateway: AccountId = voyager.get_gateway();
    let paused: bool = voyager.is_paused();
    let has_admin_role: bool = voyager.has_role(
        ADMIN_ROLE.to_vec(),
        AccountId::from_str(gateway_new).unwrap(),
    );

    let router_middleware: Bytes32 = env::keccak256(router_middleware_new.as_bytes())
        .try_into()
        .unwrap();

    assert_eq!(&chain_id, chain_id_new);
    assert_eq!(middleware, router_middleware);
    assert_eq!(gateway.to_string(), gateway_new);
    assert_eq!(paused, true);
    assert_eq!(has_admin_role, true);
}

#[test]
fn test_near_deposit() {
    let mut voyager: Voyager = init_voyager();
    let partner_id: U128 = U128::from(1u128);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let native_token: AccountId = AccountId::from_str("native").unwrap();
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);

    set_context(&env::predecessor_account_id().to_string(), 1000000_u128);
    let amount = U128(1000000_u128);
    let dest_amount = U128(999999_u128);

    let msg = get_isend_payload(
        partner_id,
        chain_id_bytes,
        recipient,
        native_token.clone(),
        dest_amount,
    );

    voyager.ft_on_transfer(native_token, amount, hex::encode(msg));

    // let deposit_nonce: U128 = voyager.get_deposit_nonce();
    // assert_eq!(deposit_nonce.0, 1);
}

#[test]
#[should_panic(expected = "voyager: contract is paused")]
fn cannot_deposit_native_on_paused_contract() {
    let mut voyager: Voyager = init_voyager();
    voyager.pause();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let native_token: AccountId = AccountId::from_str("native").unwrap();
    let partner_id: U128 = U128::from(1u128);
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);

    set_context(&env::predecessor_account_id().to_string(), 1000000_u128);

    let amount = U128(1000000_u128);
    let dest_amount = U128(999999_u128);

    let msg = get_isend_payload(
        partner_id,
        chain_id_bytes,
        recipient,
        native_token.clone(),
        dest_amount,
    );

    voyager.ft_on_transfer(native_token, amount, hex::encode(msg));
}

#[test]
#[should_panic(expected = "i_send: invalid amount")]
fn cannot_deposit_native_with_invalid_amount() {
    let mut voyager: Voyager = init_voyager();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let partner_id: U128 = U128::from(1u128);
    let native_token: AccountId = AccountId::from_str("native").unwrap();
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);

    set_context(
        &env::predecessor_account_id().to_string(),
        MAX_TRANSFER_SIZE + 1,
    );
    let amount = U128(1000000_u128);
    let dest_amount = U128(999999_u128);

    let msg = get_isend_payload(
        partner_id,
        chain_id_bytes,
        recipient,
        native_token.clone(),
        dest_amount,
    );

    voyager.ft_on_transfer(native_token, amount, hex::encode(msg));
}

#[test]
fn test_token_deposit() {
    let mut voyager: Voyager = init_voyager();
    let amount: U128 = U128::from(1000000_u128);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let partner_id: U128 = U128::from(1u128);
    let native_token: AccountId = AccountId::from_str("native").unwrap();
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);

    let dest_amount = U128(999999_u128);
    set_context(&env::predecessor_account_id().to_string(), amount.into());

    let msg = get_isend_payload(
        partner_id,
        chain_id_bytes,
        recipient,
        native_token.clone(),
        dest_amount,
    );

    voyager.ft_on_transfer(native_token, amount, hex::encode(msg));

    // let deposit_nonce: U128 = voyager.get_deposit_nonce();
    // assert_eq!(deposit_nonce.0, 1);
}

#[test]
fn test_token_deposit_with_message() {
    let mut voyager: Voyager = init_voyager();
    let amount: U128 = U128::from(1000000_u128);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let partner_id: U128 = U128::from(1u128);
    let native_token: AccountId = AccountId::from_str("native").unwrap();
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);
    let message: Vec<u8> = vec![1, 2, 3, 4, 5, 6];

    let dest_amount = U128(999999_u128);
    set_context(&env::predecessor_account_id().to_string(), amount.into());

    let msg = get_isend_payload_with_message(
        partner_id,
        chain_id_bytes,
        recipient,
        native_token.clone(),
        dest_amount,
        message,
    );

    voyager.ft_on_transfer(native_token, amount, hex::encode(msg));
}

#[test]
fn test_i_relay() {
    let mut voyager: Voyager = init_voyager();
    let amount: U128 = U128::from(1000000_u128);

    let deposit_id: U128 = U128(1u128);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();
    let forwarder_router_address: String = String::from("fowarder_address");
    let alt_token: AccountId = env::predecessor_account_id(); //AccountId::from_str("alt-native").unwrap();
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);

    let relay_data = RelayData {
        amount,
        src_chain_id: chain_id_bytes,
        deposit_id,
        dest_token: alt_token.clone(),
        recipient,
        depositor,
        router_address,
    };

    let msg_hash = get_msg_hash(relay_data.clone(), env::current_account_id());
    let exec_status: bool = voyager.get_execute_record(msg_hash.clone());
    assert_eq!(exec_status, false);

    set_context(&env::predecessor_account_id().to_string(), 0);

    let msg = get_irelay_payload(relay_data, forwarder_router_address);
    voyager.ft_on_transfer(alt_token, amount, hex::encode(msg));

    // let exec_status: bool = voyager.get_execute_record(msg_hash);
    // assert_eq!(exec_status, true);
}

#[test]
#[should_panic(expected = "i_relay: msg already executed")]
fn cannot_relay_again() {
    let mut voyager: Voyager = init_voyager();

    let amount: U128 = U128::from(1000000_u128);
    let deposit_id: U128 = U128(1u128);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();
    let forwarder_router_address: String = String::from("fowarder_address");
    let alt_token: AccountId = env::predecessor_account_id(); //AccountId::from_str("alt-native").unwrap();
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);

    let relay_data = RelayData {
        amount,
        src_chain_id: chain_id_bytes,
        deposit_id,
        dest_token: alt_token.clone(),
        recipient,
        depositor,
        router_address,
    };
    let msg = get_irelay_payload(relay_data.clone(), forwarder_router_address);

    let msg_hash: Bytes32 = get_msg_hash(relay_data.clone(), env::current_account_id());
    let exec_status: bool = voyager.get_execute_record(msg_hash.clone());
    assert_eq!(exec_status, false);

    set_context(&env::predecessor_account_id().to_string(), 0);
    voyager.ft_on_transfer(alt_token.clone(), amount.clone(), hex::encode(msg.clone()));

    let exec_status: bool = voyager.get_execute_record(msg_hash);
    assert_eq!(exec_status, true);

    voyager.set_relay_lock();
    voyager.ft_on_transfer(alt_token, amount.clone(), hex::encode(msg.clone()));
}

#[test]
fn test_i_relay_native() {
    let mut voyager: Voyager = init_voyager();

    let amount: U128 = U128::from(1000000_u128);
    let deposit_id: U128 = U128(1u128);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();
    let forwarder_router_address: String = String::from("fowarder_address");
    let native_token: AccountId = AccountId::from_str("native").unwrap();
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);

    let relay_data = RelayData {
        amount,
        src_chain_id: chain_id_bytes,
        deposit_id,
        dest_token: native_token.clone(),
        recipient,
        depositor,
        router_address,
    };
    let msg_hash: Bytes32 = get_msg_hash(relay_data.clone(), env::current_account_id());
    let exec_status: bool = voyager.get_execute_record(msg_hash.clone());
    assert_eq!(exec_status, false);

    set_context(
        &env::predecessor_account_id().to_string(),
        relay_data.amount.into(),
    );
    let msg = get_irelay_payload(relay_data, forwarder_router_address);
    voyager.ft_on_transfer(native_token, amount.clone(), hex::encode(msg.clone()));

    let exec_status: bool = voyager.get_execute_record(msg_hash);
    assert_eq!(exec_status, true);
}

#[test]
fn test_i_relay_native_with_message() {
    let mut voyager: Voyager = init_voyager();

    let amount: U128 = U128::from(1000000_u128);
    let deposit_id: U128 = U128(1u128);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();
    let forwarder_router_address: String = String::from("fowarder_address");
    let native_token: AccountId = AccountId::from_str("native").unwrap();
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);
    let message: Vec<u8> = vec![1, 2, 3, 45];

    let relay_data = RelayDataMessage {
        amount,
        src_chain_id: chain_id_bytes,
        deposit_id,
        dest_token: native_token.clone(),
        recipient,
        depositor,
        router_address,
        message,
    };
    let msg_hash: Bytes32 =
        get_msg_hash_irelay_message(relay_data.clone(), env::current_account_id());
    let exec_status: bool = voyager.get_execute_record(msg_hash.clone());
    assert_eq!(exec_status, false);

    set_context(
        &env::predecessor_account_id().to_string(),
        relay_data.amount.into(),
    );
    let msg = get_irelay_message_payload(relay_data, forwarder_router_address);
    voyager.ft_on_transfer(native_token, amount.clone(), hex::encode(msg.clone()));

    let exec_status: bool = voyager.get_execute_record(msg_hash);
    assert_eq!(exec_status, true);
}

#[test]
#[should_panic(expected = "i_receive: only gateway")]
fn cannot_i_receive_only_gateway() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("recipient"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128, 1000_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    voyager.i_receive(
        ROUTER_MIDDLEWARE_BASE.to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );
}

#[test]
#[should_panic(expected = "i_receive: invalid request sender")]
fn cannot_i_receive_invalid_request_sender() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("recipient"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128, 1000_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    set_context(GATEWAY, 0);
    voyager.i_receive(
        "request_sender".to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );
}

#[test]
#[should_panic(expected = "i_receive: invalid tx type")]
fn cannot_i_receive_invalid_tx_type() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 3;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("recipient"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128, 1000_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    set_context(GATEWAY, 0);
    voyager.i_receive(
        ROUTER_MIDDLEWARE_BASE.to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );
}

#[test]
fn test_refund_forwarder() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("usdt"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128, 1000_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    set_context(GATEWAY, 2);
    voyager.i_receive(
        ROUTER_MIDDLEWARE_BASE.to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );

    assert_eq!(
        voyager
            .get_all_forwarder_balance(AccountId::from_str("recipient").unwrap())
            .len(),
        0
    );
}

#[test]
#[should_panic(expected = "refund_forwarder: no balances to withdraw")]
fn cannot_refund_forwarder_if_no_balances_to_withdraw() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![];
    let amounts: Vec<u128> = vec![];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    set_context(GATEWAY, 0);
    voyager.i_receive(
        ROUTER_MIDDLEWARE_BASE.to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );
}

#[test]
#[should_panic(expected = "refund_forwarder: could not decode the payload")]
fn cannot_refund_forwarder_invalid_payload() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("recipient"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128, 1000_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let _amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[tx_type_token, recipient_token, token_addrs_token]);

    set_context(GATEWAY, 0);
    voyager.i_receive(
        ROUTER_MIDDLEWARE_BASE.to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );
}

#[test]
#[should_panic(expected = "refund_forwarder: array length mismatch")]
fn cannot_refund_forwarder_array_length_mismatch() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("recipient"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    set_context(GATEWAY, 0);
    voyager.i_receive(
        ROUTER_MIDDLEWARE_BASE.to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );
}

#[test]
fn test_handle_expired_tx() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 2;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addr: String = String::from("usdc");
    let amount: u128 = 100_u128;

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);
    let token_addr_token: Token = Token::String(token_addr);
    let amount_token: Token = Token::Uint(U256::from(amount));

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addr_token,
        amount_token,
    ]);

    set_context(GATEWAY, 0);
    voyager.i_receive(
        ROUTER_MIDDLEWARE_BASE.to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );
}

#[test]
#[should_panic(expected = "handle_expired_tx: could not decode payload")]
fn cannot_handle_expired_tx_invalid_payload() {
    let mut voyager: Voyager = init_voyager();

    let tx_type: u64 = 2;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addr: String = String::from("usdc");
    let amount: u128 = 100_u128;

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);
    let _token_addr_token: Token = Token::String(token_addr);
    let amount_token: Token = Token::Uint(U256::from(amount));

    let encoded_data: Vec<u8> = encode(&[tx_type_token, recipient_token, amount_token]);

    set_context(GATEWAY, 0);
    voyager.i_receive(
        ROUTER_MIDDLEWARE_BASE.to_string(),
        encoded_data,
        "router_9605-1".to_string(),
    );
}

#[test]
fn test_rescue_funds() {
    let voyager: Voyager = init_voyager();
    let token_addr: AccountId = AccountId::from_str("token").unwrap();
    let amount: U128 = U128::from(100_u128);
    let recipient: AccountId = env::predecessor_account_id();

    voyager.rescue_funds(token_addr, amount, recipient);

    // rescue native token
    let token_addr: AccountId = AccountId::from_str("native").unwrap();
    let amount: U128 = U128::from(100_u128);
    let recipient: AccountId = env::predecessor_account_id();

    voyager.rescue_funds(token_addr, amount, recipient);
}

#[test]
#[should_panic(expected = "rescue_token: sender must be an admin")]
fn cannot_rescue_funds_invalid_sender() {
    let voyager: Voyager = init_voyager();
    let token_addr: AccountId = AccountId::from_str("token").unwrap();
    let amount: U128 = U128::from(100_u128);
    let recipient: AccountId = env::predecessor_account_id();

    voyager.rescue_funds(token_addr, amount, recipient);

    // rescue native token
    let token_addr: AccountId = AccountId::from_str("native").unwrap();
    let amount: U128 = U128::from(100_u128);
    let recipient: AccountId = env::predecessor_account_id();

    set_context(GATEWAY, 0);
    voyager.rescue_funds(token_addr, amount, recipient);
}

#[test]
fn test_forwarder_withdraw_refund() {
    let mut voyager: Voyager = init_voyager();

    let recipient: AccountId = env::predecessor_account_id();
    let token1: AccountId = AccountId::from_str("usdc").unwrap();
    let amount1: U128 = U128::from(100_u128);
    let token2: AccountId = AccountId::from_str("usdt").unwrap();
    let amount2: U128 = U128::from(1000_u128);

    voyager.add_forwarder_balance(recipient.clone(), token1.clone(), amount1.clone());
    voyager.add_forwarder_balance(recipient.clone(), token2.clone(), amount2.clone());

    let forwarder_balances: Vec<(AccountId, U128)> = vec![
        (token1.clone(), amount1.clone()),
        (token2.clone(), amount2.clone()),
    ];

    assert_eq!(
        voyager.get_all_forwarder_balance(recipient.clone()),
        forwarder_balances
    );

    voyager.forwarder_withdraw_refund();

    assert_eq!(
        voyager.get_all_forwarder_balance(recipient.clone()).len(),
        0
    );
}

#[test]
#[should_panic(expected = "voyager: contract is paused")]
fn cannot_forwarder_withdraw_refund_if_paused() {
    let mut voyager: Voyager = init_voyager();
    voyager.pause();

    let recipient: AccountId = env::predecessor_account_id();
    let token1: AccountId = AccountId::from_str("usdc").unwrap();
    let amount1: U128 = U128::from(100_u128);

    voyager.add_forwarder_balance(recipient.clone(), token1.clone(), amount1.clone());

    voyager.forwarder_withdraw_refund();
}

#[test]
#[should_panic(expected = "forwarder_withdraw_refund: no balances left to withdraw")]
fn cannot_forwarder_withdraw_refund_if_no_balance_left() {
    let mut voyager: Voyager = init_voyager();
    voyager.forwarder_withdraw_refund();
}
