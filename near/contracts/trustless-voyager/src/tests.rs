use std::str::FromStr;

use crate::{
    constants::{ADMIN_ROLE, MAX_TRANSFER_SIZE, PAUSER, RESOURCE_SETTER},
    contract::Voyager,
    types::Bytes32,
};
use near_sdk::{
    env, json_types::U128, test_utils::VMContextBuilder, testing_env, AccountId, Balance,
};
use router_wasm_bindings::ethabi::{encode, ethereum_types::U256, Token};

pub const CHAIN_ID: &str = "near-testnet";
pub const ROUTER_MIDDLEWARE_BASE: &str = "middleware";
pub const GATEWAY: &str = "gateway";
pub const DEPOSIT_FEE: u128 = 10_u128.pow(24);
pub const RELAY_FEE: u128 = 10_u128.pow(24);

fn init_voyager() -> Voyager {
    let voyager: Voyager = Voyager::new(
        CHAIN_ID.to_string(),
        ROUTER_MIDDLEWARE_BASE.to_string(),
        AccountId::from_str(GATEWAY).unwrap(),
        U128::from(DEPOSIT_FEE),
        U128::from(RELAY_FEE),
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

#[test]
fn test_basic_getters() {
    let voyager: Voyager = init_voyager();
    let chain_id: String = voyager.get_chain_id();
    let middleware: Bytes32 = voyager.get_router_middleware_base();
    let gateway: AccountId = voyager.get_gateway();
    let deposit_nonce: U128 = voyager.get_deposit_nonce();
    let paused: bool = voyager.is_paused();
    let deposit_fee: U128 = voyager.get_deposit_fee();
    let relay_fee: U128 = voyager.get_relay_fee();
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
    assert_eq!(deposit_fee.0, DEPOSIT_FEE);
    assert_eq!(relay_fee.0, RELAY_FEE);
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
    let deposit_fee_new: u128 = 10_u128.pow(10);
    let relay_fee_new: u128 = 10_u128.pow(10);

    voyager.set_chain_id(chain_id_new.to_string());
    voyager.set_router_middleware_base(router_middleware_new.to_string());
    voyager.set_gateway(AccountId::from_str(gateway_new).unwrap());
    voyager.set_deposit_fee(U128::from(deposit_fee_new));
    voyager.set_relay_fee(U128::from(relay_fee_new));
    voyager.pause();
    voyager.grant_role(
        ADMIN_ROLE.to_vec(),
        AccountId::from_str(gateway_new).unwrap(),
    );

    let chain_id: String = voyager.get_chain_id();
    let middleware: Bytes32 = voyager.get_router_middleware_base();
    let gateway: AccountId = voyager.get_gateway();
    let paused: bool = voyager.is_paused();
    let deposit_fee: U128 = voyager.get_deposit_fee();
    let relay_fee: U128 = voyager.get_relay_fee();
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
    assert_eq!(deposit_fee.0, deposit_fee_new);
    assert_eq!(relay_fee.0, relay_fee_new);
    assert_eq!(has_admin_role, true);
}

#[test]
fn test_near_deposit() {
    let mut voyager: Voyager = init_voyager();

    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> =
        encode(&[chain_id_bytes_token, recipient_token, relayer_fee_pct_token]);

    set_context(
        &env::predecessor_account_id().to_string(),
        DEPOSIT_FEE + 1000000_u128,
    );
    voyager.deposit_near(encoded_payload);

    let deopsit_nonce: U128 = voyager.get_deposit_nonce();
    assert_eq!(deopsit_nonce.0, 1);
}

#[test]
#[should_panic(expected = "deposit_near: contract is paused")]
fn cannot_deposit_near_on_paused_contract() {
    let mut voyager: Voyager = init_voyager();
    voyager.pause();

    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> =
        encode(&[chain_id_bytes_token, recipient_token, relayer_fee_pct_token]);

    set_context(
        &env::predecessor_account_id().to_string(),
        DEPOSIT_FEE + 1000000_u128,
    );
    voyager.deposit_near(encoded_payload);
}

#[test]
#[should_panic(expected = "deposit_near: insufficient fee")]
fn cannot_deposit_near_with_invalid_fee() {
    let mut voyager: Voyager = init_voyager();

    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> =
        encode(&[chain_id_bytes_token, recipient_token, relayer_fee_pct_token]);

    set_context(&env::predecessor_account_id().to_string(), DEPOSIT_FEE);
    voyager.deposit_near(encoded_payload);
}

#[test]
#[should_panic(
    expected = "deposit_near: could not decode payload into dest_chain_id_bytes, recipient, amount and relayer_fee_pct. Error in decoding: InvalidData"
)]
fn cannot_deposit_near_with_invalid_payload() {
    let mut voyager: Voyager = init_voyager();

    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[recipient_token, relayer_fee_pct_token]);

    set_context(
        &env::predecessor_account_id().to_string(),
        DEPOSIT_FEE + 1000000_u128,
    );
    voyager.deposit_near(encoded_payload);
}

#[test]
#[should_panic(expected = "deposit_near: invalid amount")]
fn cannot_deposit_near_with_invalid_amount() {
    let mut voyager: Voyager = init_voyager();

    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> =
        encode(&[chain_id_bytes_token, recipient_token, relayer_fee_pct_token]);

    set_context(
        &env::predecessor_account_id().to_string(),
        DEPOSIT_FEE + MAX_TRANSFER_SIZE + 1,
    );
    voyager.deposit_near(encoded_payload);
}

#[test]
fn test_token_deposit() {
    let mut voyager: Voyager = init_voyager();

    let sender_id: AccountId = env::predecessor_account_id();
    let amount: U128 = U128::from(1000000_u128);

    let tx_type: u64 = 1;
    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[
        tx_type_token,
        chain_id_bytes_token,
        recipient_token,
        relayer_fee_pct_token,
    ]);

    set_context(&env::predecessor_account_id().to_string(), DEPOSIT_FEE);
    voyager.ft_on_transfer(sender_id, amount, hex::encode(encoded_payload));

    let deopsit_nonce: U128 = voyager.get_deposit_nonce();
    assert_eq!(deopsit_nonce.0, 1);
}

#[test]
#[should_panic(expected = "deposit: insufficient fee")]
fn cannot_deposit_with_invalid_fee() {
    let mut voyager: Voyager = init_voyager();

    let sender_id: AccountId = env::predecessor_account_id();
    let amount: U128 = U128::from(1000000_u128);

    let tx_type: u64 = 1;
    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[
        tx_type_token,
        chain_id_bytes_token,
        recipient_token,
        relayer_fee_pct_token,
    ]);

    set_context(&env::predecessor_account_id().to_string(), DEPOSIT_FEE + 1);
    voyager.ft_on_transfer(sender_id, amount, hex::encode(encoded_payload));

    let deopsit_nonce: U128 = voyager.get_deposit_nonce();
    assert_eq!(deopsit_nonce.0, 1);
}

#[test]
#[should_panic(
    expected = "deposit: could not decode payload into request_type, dest_chain_id_bytes, recipient and relayer_fee_pct. Error in decoding: InvalidData"
)]
fn cannot_deposit_with_invalid_payload() {
    let mut voyager: Voyager = init_voyager();

    let sender_id: AccountId = env::predecessor_account_id();
    let amount: U128 = U128::from(1000000_u128);

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, recipient_token, relayer_fee_pct_token]);

    set_context(&env::predecessor_account_id().to_string(), DEPOSIT_FEE);
    voyager.ft_on_transfer(sender_id, amount, hex::encode(encoded_payload));

    let deopsit_nonce: U128 = voyager.get_deposit_nonce();
    assert_eq!(deopsit_nonce.0, 1);
}

#[test]
#[should_panic(expected = "ft_on_transfer: invalid request_type")]
fn cannot_deposit_with_invalid_tx_type() {
    let mut voyager: Voyager = init_voyager();

    let sender_id: AccountId = env::predecessor_account_id();
    let amount: U128 = U128::from(1000000_u128);

    let tx_type: u64 = 10;
    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[
        tx_type_token,
        chain_id_bytes_token,
        recipient_token,
        relayer_fee_pct_token,
    ]);

    set_context(&env::predecessor_account_id().to_string(), DEPOSIT_FEE);
    voyager.ft_on_transfer(sender_id, amount, hex::encode(encoded_payload));

    let deopsit_nonce: U128 = voyager.get_deposit_nonce();
    assert_eq!(deopsit_nonce.0, 1);
}

#[test]
fn test_i_relay() {
    let mut voyager: Voyager = init_voyager();

    let sender_id: AccountId = env::predecessor_account_id();
    let amount: U128 = U128::from(1000000_u128);

    let tx_type: u64 = 2;
    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = env::predecessor_account_id().to_string();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let amount_token: Token = Token::Uint(U256::from(amount.0));
    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        relayer_fee_pct_token,
    ]);

    let msg_hash: Bytes32 = env::keccak256(&encoded_data).try_into().unwrap();

    let exec_status: bool = voyager.get_execute_record(msg_hash.clone());
    assert_eq!(exec_status, false);

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);

    set_context(&env::predecessor_account_id().to_string(), RELAY_FEE);
    voyager.ft_on_transfer(sender_id, amount, hex::encode(encoded_payload));

    let exec_status: bool = voyager.get_execute_record(msg_hash);
    assert_eq!(exec_status, true);
}

#[test]
#[should_panic(expected = "i_relay: insufficient fee")]
fn cannot_relay_with_invalid_fee() {
    let mut voyager: Voyager = init_voyager();

    let sender_id: AccountId = env::predecessor_account_id();
    let amount: U128 = U128::from(1000000_u128);

    let tx_type: u64 = 2;
    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = "usdc".to_string();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token,
        relayer_fee_pct_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        router_address_token,
    ]);

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);

    set_context(&env::predecessor_account_id().to_string(), RELAY_FEE - 1);
    voyager.ft_on_transfer(sender_id, amount, hex::encode(encoded_payload));
}

#[test]
#[should_panic(expected = "i_relay: could not decode payload into relay data, error: InvalidData")]
fn cannot_relay_with_invalid_data() {
    let mut voyager: Voyager = init_voyager();

    let sender_id: AccountId = env::predecessor_account_id();
    let amount: U128 = U128::from(1000000_u128);

    let tx_type: u64 = 2;
    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let deposit_id: u64 = 1;
    let dest_token: String = "usdc".to_string();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        router_address_token,
    ]);

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);

    set_context(&env::predecessor_account_id().to_string(), RELAY_FEE);
    voyager.ft_on_transfer(sender_id, amount, hex::encode(encoded_payload));
}

#[test]
#[should_panic(expected = "i_relay: msg already executed")]
fn cannot_relay_again() {
    let mut voyager: Voyager = init_voyager();

    let sender_id: AccountId = env::predecessor_account_id();
    let amount: U128 = U128::from(1000000_u128);

    let tx_type: u64 = 2;
    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = env::predecessor_account_id().to_string();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let amount_token: Token = Token::Uint(U256::from(amount.0));
    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        relayer_fee_pct_token,
    ]);

    let msg_hash: Bytes32 = env::keccak256(&encoded_data).try_into().unwrap();

    let exec_status: bool = voyager.get_execute_record(msg_hash.clone());
    assert_eq!(exec_status, false);

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);

    set_context(&env::predecessor_account_id().to_string(), RELAY_FEE);
    voyager.ft_on_transfer(
        sender_id.clone(),
        amount.clone(),
        hex::encode(encoded_payload.clone()),
    );

    let exec_status: bool = voyager.get_execute_record(msg_hash);
    assert_eq!(exec_status, true);

    voyager.set_relay_lock();
    voyager.ft_on_transfer(sender_id, amount, hex::encode(encoded_payload));
}

#[test]
fn test_i_relay_near() {
    let mut voyager: Voyager = init_voyager();
    let amount: U128 = U128::from(1000000_u128);

    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = "native".to_string();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let amount_token: Token = Token::Uint(U256::from(amount.0));
    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        relayer_fee_pct_token,
    ]);

    let msg_hash: Bytes32 = env::keccak256(&encoded_data).try_into().unwrap();

    let exec_status: bool = voyager.get_execute_record(msg_hash.clone());
    assert_eq!(exec_status, false);

    let encoded_payload: Vec<u8> = encode(&[relay_data_token]);

    set_context(
        &env::predecessor_account_id().to_string(),
        RELAY_FEE + amount.0,
    );
    voyager.i_relay_near(encoded_payload);

    let exec_status: bool = voyager.get_execute_record(msg_hash);
    assert_eq!(exec_status, true);
}

#[test]
#[should_panic(expected = "i_relay_near: could not decode payload into relay data, error: ")]
fn cannot_relay_near_with_invalid_data() {
    let mut voyager: Voyager = init_voyager();
    let amount: U128 = U128::from(1000000_u128);

    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let dest_token: String = "native".to_string();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let encoded_payload: Vec<u8> = encode(&[relay_data_token]);

    set_context(
        &env::predecessor_account_id().to_string(),
        RELAY_FEE + amount.0,
    );
    voyager.i_relay_near(encoded_payload);
}

#[test]
#[should_panic(expected = "i_relay_near: dest token should be native token")]
fn cannot_relay_near_with_ft_address() {
    let mut voyager: Voyager = init_voyager();
    let amount: U128 = U128::from(1000000_u128);

    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = "non-native".to_string();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let encoded_payload: Vec<u8> = encode(&[relay_data_token]);

    set_context(
        &env::predecessor_account_id().to_string(),
        RELAY_FEE + amount.0,
    );
    voyager.i_relay_near(encoded_payload.clone());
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
#[should_panic(expected = "forwarder_withdraw_refund: contract is paused")]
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

#[test]
fn hex_encode() {
    println!(
        "{:?}",
        hex::encode(vec![
            28, 213, 158, 162, 83, 93, 149, 71, 97, 181, 24, 150, 72, 206, 83, 251, 51, 143, 244,
            234
        ])
    );
    println!(
        "{:?}",
        hex::encode(vec![
            85, 47, 89, 197, 189, 16, 71, 56, 140, 128, 247, 42, 84, 203, 230, 180, 166, 153, 219,
            194
        ])
    );
    println!(
        "{:?}",
        hex::encode(vec![
            93, 122, 52, 248, 194, 16, 206, 53, 166, 164, 207, 107, 243, 119, 90, 21, 192, 236,
            246, 122
        ])
    );
}
