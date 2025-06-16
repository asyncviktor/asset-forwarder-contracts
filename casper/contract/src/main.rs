#![no_std]
#![no_main]
#![feature(core_intrinsics)]

#[cfg(not(target_arch = "wasm32"))]
compile_error!("target arch should be wasm32: compile with '--target wasm32-unknown-unknown'");
// We need to explicitly import the std alloc crate and `alloc::string::String` as we're in a
// `no_std` environment.
extern crate alloc;

use alloc::{
    boxed::Box,
    format,
    string::{String, ToString},
    vec,
    vec::Vec,
};

#[allow(unused_imports, clippy::single_component_path_imports)]
use casper_contract::{
    contract_api::{runtime, storage},
    unwrap_or_revert::UnwrapOrRevert,
};
use casper_types::{
    account::AccountHash,
    addressable_entity::{EntityKindTag, NamedKeys},
    bytesrepr::{Bytes, FromBytes, ToBytes},
    contracts::ContractHash,
    runtime_args, AddressableEntityHash, ApiError, CLTyped, CLValue, EntityAddr, Key, URef, U128,
    U256, U512,
};
use contract::{
    constants::{
        self,
        contract::{ACCESS_UREF, CONTRACT_NAME, PACKAGE_NAME, VERSION_KEY},
        MAX_TRANSFER_SIZE, TRANSFER_FROM_ENTRYPOINT,
    },
    errors::AssetForwarderError,
    events::{FundsDepositedEventLog, FundsDepositedWithMessageEventLog, FundsPaidEventLog},
    types::{Bytes32, DestDetails},
};
use contract::{entry_points::entry_points, events};
use ethabi::{encode, ethereum_types::Address, ParamType, Token};
use sha3::{Digest, Keccak256};

use core::panic::PanicInfo;
#[panic_handler]
pub fn panic(_info: &core::panic::PanicInfo) -> ! {
    core::intrinsics::abort();
}

fn store_result<T: CLTyped + ToBytes>(result: T) {
    match runtime::get_key("result") {
        Some(Key::URef(uref)) => storage::write(uref, result),
        Some(_) => unreachable!(),
        None => {
            let new_uref = storage::new_uref(result);
            runtime::put_key("result", new_uref.into());
        }
    }
}

pub fn keccak256(data: &[u8]) -> Box<[u8]> {
    let mut hasher = Keccak256::new();
    hasher.update(data);
    let result = hasher.finalize();
    result.to_vec().into_boxed_slice()
}

pub fn get_stored_value<T: FromBytes + CLTyped>(key_name: &str) -> T {
    let uref: URef = runtime::get_key(key_name)
        .unwrap_or_else(|| runtime::revert(ApiError::GetKey))
        .into_uref()
        .unwrap_or_else(|| runtime::revert(ApiError::UnexpectedKeyVariant));

    storage::read(uref)
        .unwrap_or_revert_with(ApiError::Read)
        .unwrap_or_revert_with(ApiError::ValueNotFound)
}

pub fn get_uref(name: &str) -> URef {
    let key = runtime::get_key(name).unwrap_or_else(|| runtime::revert(ApiError::GetKey));
    key.into_uref()
        .unwrap_or_else(|| runtime::revert(ApiError::UnexpectedKeyVariant))
}

#[no_mangle]
pub extern "C" fn set_dest_details() {
    check_admin_account();
    let dest_chain_id: Vec<String> = runtime::get_named_arg("dest_chain_id");
    let domain_ids: Vec<U128> = runtime::get_named_arg("domain_ids");
    let fees: Vec<U256> = runtime::get_named_arg("fees");
    let is_set: Vec<bool> = runtime::get_named_arg("is_set");

    // Ensure all input vectors have the same length
    if domain_ids.len() != fees.len()
        || fees.len() != is_set.len()
        || is_set.len() != domain_ids.len()
    {
        runtime::revert(AssetForwarderError::InvalidArgumentLength);
    }

    let dest_details_uref = get_uref(constants::DEST_DETAILS_KEY);

    // Update the dest_details dictionary
    for i in 0..dest_chain_id.len() {
        let new_detail = DestDetails {
            domain_id: domain_ids[i],
            fee: fees[i],
            is_set: is_set[i],
        };

        storage::dictionary_put(dest_details_uref, &dest_chain_id[i], new_detail.clone());
        let data = storage::dictionary_get::<DestDetails>(dest_details_uref, &dest_chain_id[i])
            .unwrap_or_revert()
            .unwrap_or(new_detail);
        let format_string: String = format!(
            "dest_chain_id: {}, domain_id: {}, fee: {}, is_set: {}",
            dest_chain_id[i].clone(),
            data.domain_id,
            data.fee,
            data.is_set
        );
        let uref = runtime::get_key("log").unwrap_or_revert_with(ApiError::GetKey);
        let verify_res_uref = uref
            .into_uref()
            .unwrap_or_revert_with(ApiError::UnexpectedKeyVariant);
        storage::write(verify_res_uref, &format_string);
    }
}

#[no_mangle]
pub extern "C" fn pause() {
    // Verify caller is admin
    check_admin_account();

    let pause_key = runtime::get_key(constants::IS_PAUSED)
        .unwrap_or_revert_with(ApiError::GetKey)
        .into_uref()
        .unwrap_or_revert_with(ApiError::UnexpectedKeyVariant);

    storage::write(pause_key, true);
}

#[no_mangle]
pub extern "C" fn unpause() {
    check_admin_account();
    let pause_key = runtime::get_key(constants::IS_PAUSED)
        .unwrap_or_revert_with(ApiError::GetKey)
        .into_uref()
        .unwrap_or_revert_with(ApiError::UnexpectedKeyVariant);
    storage::write(pause_key, false);
}

#[no_mangle]
pub extern "C" fn i_deposit() {
    let is_paused: bool = get_stored_value(constants::IS_PAUSED);
    if is_paused {
        runtime::revert(AssetForwarderError::ContractPaused);
    }
    let partner_id: U128 = runtime::get_named_arg("partner_id");
    let src_token_hash: AddressableEntityHash = runtime::get_named_arg::<Key>("src_token")
        .into_entity_hash()
        .unwrap_or_revert_with(AssetForwarderError::InvalidContractHash);
    let amount: U512 = runtime::get_named_arg("amount");
    let refund_recipient: Key = runtime::get_named_arg("refund_recipient");
    let dest_chain_id: String = runtime::get_named_arg("dest_chain_id");
    let dest_token: Key = runtime::get_named_arg("dest_token");
    let dest_amount: U128 = runtime::get_named_arg("dest_amount");
    let recipient: Key = runtime::get_named_arg("recipient");
    let sender = contract::utils::get_immediate_caller_address()
        .unwrap_or_revert_with(AssetForwarderError::FailedToRetrieveImmediateCaller);

    if amount.as_u128() > MAX_TRANSFER_SIZE {
        runtime::revert(AssetForwarderError::AmountTooLarge);
    }

    let deposit_nonce_uref = get_uref(constants::DEPOSIT_NONCE_KEY);

    let current_nonce: U256 = storage::read(deposit_nonce_uref)
        .unwrap_or_else(|_| runtime::revert(ApiError::Read))
        .unwrap_or_default();
    let new_nonce = current_nonce + U256::one();
    storage::write(deposit_nonce_uref, new_nonce);
    let deposit_nonce: U128 = get_stored_value(constants::DEPOSIT_NONCE_KEY);
    let recipient = recipient.into_bytes().unwrap();
    let refund_recipient = refund_recipient.into_bytes().unwrap();
    let src_token = src_token_hash.into_bytes().unwrap();
    let dest_token = dest_token.into_bytes().unwrap();

    let transfer_from_args = runtime_args! {
        "owner" => sender,
        "recipient" => recipient.clone(),
        "amount" => amount,
    };

    let _ =
        runtime::call_contract::<()>(src_token_hash, TRANSFER_FROM_ENTRYPOINT, transfer_from_args);

    events::emit_event(events::Event::FundsDepositedEventLog(
        FundsDepositedEventLog {
            partner_id,
            amount,
            dest_chain_id,
            dest_amount,
            deposit_id: deposit_nonce,
            src_token,
            recipient,
            refund_recipient,
            dest_token,
        },
    ))
}

#[no_mangle]
pub extern "C" fn i_deposit_with_message() {
    let is_paused: bool = get_stored_value(constants::IS_PAUSED);
    if is_paused {
        runtime::revert(AssetForwarderError::ContractPaused);
    }
    let partner_id: U128 = runtime::get_named_arg("partner_id");
    let src_token_hash: AddressableEntityHash = runtime::get_named_arg::<Key>("src_token")
        .into_entity_hash()
        .unwrap_or_revert_with(AssetForwarderError::InvalidContractHash);
    let amount: U512 = runtime::get_named_arg("amount");
    let refund_recipient: Key = runtime::get_named_arg("refund_recipient");
    let dest_chain_id: String = runtime::get_named_arg("dest_chain_id");
    let dest_token: Key = runtime::get_named_arg("dest_token");
    let dest_amount: U128 = runtime::get_named_arg("dest_amount");
    let recipient: Key = runtime::get_named_arg("recipient");
    let message: Vec<u8> = runtime::get_named_arg("message");
    let sender = contract::utils::get_immediate_caller_address()
        .unwrap_or_revert_with(AssetForwarderError::FailedToRetrieveImmediateCaller);
    if amount.as_u128() > MAX_TRANSFER_SIZE {
        runtime::revert(AssetForwarderError::AmountTooLarge);
    }

    let deposit_nonce_uref = runtime::get_key(constants::DEPOSIT_NONCE_KEY)
        .unwrap_or_else(|| runtime::revert(ApiError::GetKey))
        .into_uref()
        .unwrap_or_else(|| runtime::revert(ApiError::UnexpectedKeyVariant));

    let current_nonce: U256 = storage::read(deposit_nonce_uref)
        .unwrap_or_else(|_| runtime::revert(ApiError::Read))
        .unwrap_or_default();
    let new_nonce = current_nonce + U256::one();
    storage::write(deposit_nonce_uref, new_nonce);

    let deposit_nonce = get_stored_value(constants::DEPOSIT_NONCE_KEY);

    let message_string = String::from_utf8_lossy(&message).into_owned();
    let recipient = recipient.into_bytes().unwrap();
    let refund_recipient = refund_recipient.into_bytes().unwrap();
    let src_token = src_token_hash.into_bytes().unwrap();
    let dest_token = dest_token.into_bytes().unwrap();

    let transfer_from_args = runtime_args! {
        "owner" => sender,
        "recipient" => recipient.clone(),
        "amount" => amount,
    };

    let _ = runtime::call_contract::<()>(
        src_token_hash.into(),
        TRANSFER_FROM_ENTRYPOINT,
        transfer_from_args,
    );

    events::emit_event(events::Event::FundsDepositedWithMessageEventLog(
        FundsDepositedWithMessageEventLog {
            partner_id,
            amount,
            dest_chain_id,
            dest_amount,
            deposit_id: deposit_nonce,
            src_token,
            recipient,
            refund_recipient,
            dest_token,
            message: message_string,
        },
    ))
}

#[no_mangle]
pub extern "C" fn i_relay() {
    let is_paused: bool = get_stored_value(constants::IS_PAUSED);
    if is_paused {
        runtime::revert(AssetForwarderError::ContractPaused);
    }
    let amount: U128 = runtime::get_named_arg("amount");
    let src_chain_id: Bytes32 = runtime::get_named_arg("src_chain_id");
    let deposit_id: U128 = runtime::get_named_arg("deposit_id");
    let dest_token_hash: AddressableEntityHash = runtime::get_named_arg::<Key>("dest_token")
        .into_entity_hash()
        .unwrap_or_revert_with(AssetForwarderError::InvalidContractHash);
    let recipient: String = runtime::get_named_arg("recipient");
    let forwarder_router_address = runtime::get_named_arg("forwarder_router_address");

    let sender = contract::utils::get_immediate_caller_address()
        .unwrap_or_revert_with(AssetForwarderError::FailedToRetrieveImmediateCaller);

    let amount_token: Token =
        Token::Uint(ethabi::ethereum_types::U256::from(amount.clone().as_u128()));
    let src_chain_id_token: Token = Token::FixedBytes(src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(ethabi::ethereum_types::U256::from(
        deposit_id.clone().as_u128(),
    ));

    let recipient_bytes: [u8; 32] = match AccountHash::from_formatted_str(&recipient) {
        Ok(account_hash) => account_hash.to_bytes().unwrap().try_into().unwrap(),
        Err(_) => runtime::revert(AssetForwarderError::InvalidRecipient),
    };

    // Take the last 20 bytes to create an Ethereum-compatible address
    let eth_address: Address = Address::from_slice(&recipient_bytes[12..]);
    let recipient_token: Token = Token::Address(eth_address);
    let encoded = encode(&[
        amount_token,
        src_chain_id_token,
        deposit_id_token,
        recipient_token,
    ]);
    let message = keccak256(&encoded).into_vec();

    let execute_record_uref = get_uref(constants::EXECUTE_RECORD_KEY);
    let key = Bytes::from(message.clone());
    let is_already_executed =
        storage::dictionary_get(execute_record_uref, &hex::encode(key.clone()))
            .unwrap_or_revert()
            .unwrap_or_default();
    if is_already_executed {
        runtime::revert(AssetForwarderError::MessageAlreadyExecuted)
    }
    write_execute_record(&key, true);

    let transfer_from_args = runtime_args! {
        "owner" => sender,
        "recipient" => recipient,
        "amount" => amount,
    };

    let _ = runtime::call_contract::<()>(
        dest_token_hash.into(),
        TRANSFER_FROM_ENTRYPOINT,
        transfer_from_args,
    );

    let deposit_nonce_uref = runtime::get_key(constants::DEPOSIT_NONCE_KEY)
        .unwrap_or_else(|| runtime::revert(ApiError::GetKey))
        .into_uref()
        .unwrap_or_else(|| runtime::revert(ApiError::UnexpectedKeyVariant));
    let current_nonce: U256 = storage::read(deposit_nonce_uref)
        .unwrap_or_else(|_| runtime::revert(ApiError::Read))
        .unwrap_or_default();
    let new_nonce = current_nonce + U256::one();
    storage::write(deposit_nonce_uref, new_nonce);

    let message_hex = hex::encode(message.clone());
    let dest_token = dest_token_hash.into_bytes().unwrap();
    let dest_token_hex = hex::encode(dest_token);
    let deposit_nonce: U128 = get_stored_value(constants::DEPOSIT_NONCE_KEY);
    events::emit_event(events::Event::FundsPaidEventLog(FundsPaidEventLog {
        message_hash: message_hex,
        forwarder: runtime::get_caller().to_string(),
        nonce: deposit_nonce,
        deposit_id,
        src_chain_id,
        dest_token: dest_token_hex,
        dest_amount: amount,
        forwarder_router_address,
    }))
}

#[no_mangle]
pub extern "C" fn i_relay_with_message() {
    let is_paused: bool = get_stored_value(constants::IS_PAUSED);
    if is_paused {
        runtime::revert(AssetForwarderError::ContractPaused);
    }
    let amount: U128 = runtime::get_named_arg("amount");
    let src_chain_id: Bytes32 = runtime::get_named_arg("src_chain_id");
    let deposit_id: U128 = runtime::get_named_arg("deposit_id");
    let dest_token_hash: AddressableEntityHash = runtime::get_named_arg::<Key>("dest_token")
        .into_entity_hash()
        .unwrap_or_revert_with(AssetForwarderError::InvalidContractHash);

    let recipient: String = runtime::get_named_arg("recipient");
    let message: Bytes = runtime::get_named_arg("message");
    let forwarder_router_address = runtime::get_named_arg("forwarder_router_address");
    let sender = contract::utils::get_immediate_caller_address()
        .unwrap_or_revert_with(AssetForwarderError::FailedToRetrieveImmediateCaller);

    // let recipient_bytes: [u8; 32] = match recipient {
    //     Key::Account(account_hash) => account_hash.value(),
    //     _ => runtime::revert(AssetForwarderError::InvalidRecipient),
    // };

    let recipient_bytes: [u8; 32] = match AddressableEntityHash::from_formatted_str(&recipient) {
        Ok(account_hash) => account_hash.to_bytes().unwrap().try_into().unwrap(),
        Err(_) => runtime::revert(AssetForwarderError::InvalidRecipient),
    };

    let recipient_hash = match AddressableEntityHash::from_formatted_str(&recipient) {
        Ok(hash) => hash,
        Err(_) => runtime::revert(AssetForwarderError::InvalidRecipient),
    };

    let amount_token: Token =
        Token::Uint(ethabi::ethereum_types::U256::from(amount.clone().as_u128()));
    let src_chain_id_token: Token = Token::FixedBytes(src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(ethabi::ethereum_types::U256::from(
        deposit_id.clone().as_u128(),
    ));
    let recipient_token: Token = Token::Bytes(recipient_bytes.clone().to_vec());
    let message_token: Token = Token::Bytes(message.clone().to_vec());

    let encoded = encode(&[
        amount_token,
        src_chain_id_token,
        deposit_id_token,
        recipient_token,
        message_token,
    ]);
    let message_hash = keccak256(&encoded).into_vec();
    let execute_record_uref = get_uref(constants::EXECUTE_RECORD_KEY);
    let key = Bytes::from(message_hash.clone());
    let is_already_executed =
        storage::dictionary_get(execute_record_uref, &hex::encode(key.clone()))
            .unwrap_or_revert()
            .unwrap_or_default();
    if is_already_executed {
        runtime::revert(AssetForwarderError::MessageAlreadyExecuted)
    }
    write_execute_record(&key, true);

    let transfer_from_args = runtime_args! {
        "owner" => sender,
        "recipient" => recipient,
        "amount" => amount,
    };

    runtime::call_contract::<()>(
        dest_token_hash,
        TRANSFER_FROM_ENTRYPOINT,
        transfer_from_args,
    );

    if !recipient_bytes.is_empty() && !message.is_empty() {
        let args = runtime_args! {
            "token_hash" => dest_token_hash,
            "amount" => amount,
            "message" => message.clone()
        };
        runtime::call_contract::<()>(recipient_hash, "handle_message", args);
    }
    let deposit_nonce_uref = runtime::get_key(constants::DEPOSIT_NONCE_KEY)
        .unwrap_or_else(|| runtime::revert(ApiError::GetKey))
        .into_uref()
        .unwrap_or_else(|| runtime::revert(ApiError::UnexpectedKeyVariant));

    let current_nonce: U256 = storage::read(deposit_nonce_uref)
        .unwrap_or_else(|_| runtime::revert(ApiError::Read))
        .unwrap_or_default();
    let new_nonce = current_nonce + U256::one();
    storage::write(deposit_nonce_uref, new_nonce);

    let deposit_nonce: U128 = get_stored_value(constants::DEPOSIT_NONCE_KEY);
    events::emit_event(events::Event::FundsPaidWithMessageEventLog(
        events::FundsPaidWithMessageEventLog {
            message_hash: message.into_bytes().unwrap(),
            forwarder: runtime::get_caller().to_string(),
            nonce: deposit_nonce,
            deposit_id,
            src_chain_id,
            dest_token: dest_token_hash.into_bytes().unwrap(),
            dest_amount: amount,
            forwarder_router_address,
        },
    ))
}

pub fn decode_packet(packet_bytes: Bytes) -> (Key, Vec<String>, Vec<U256>) {
    let param_types = vec![
        ParamType::String,
        ParamType::Array(Box::new(ParamType::String)),
        ParamType::Array(Box::new(ParamType::Uint(256))),
    ];

    let token_vec = match ethabi::decode(&param_types, &packet_bytes) {
        Ok(data) => data,
        Err(_) => runtime::revert(AssetForwarderError::DecodingError),
    };

    let recipient = match token_vec[0].clone() {
        Token::String(address) => AccountHash::from_formatted_str(&address)
            .map(|account_hash| Key::Account(account_hash))
            .unwrap_or_else(|_| runtime::revert(AssetForwarderError::InvalidRecipient)),
        _ => runtime::revert(AssetForwarderError::InvalidRecipient),
    };

    let tokens_array = match &token_vec[1].clone() {
        Token::Array(array) => array
            .iter()
            .filter_map(|token| {
                if let Token::String(hash) = token {
                    Some(hash.clone())
                } else {
                    None
                }
            })
            .collect::<Vec<String>>(),
        _ => runtime::revert(AssetForwarderError::InvalidTokens),
    };

    let amounts_array = match token_vec[0].clone().into_array() {
        Some(array) => array
            .into_iter()
            .map(|token| {
                let eth_u256 = token.into_uint().unwrap();
                U256::from(eth_u256.as_u128())
            })
            .collect::<Vec<U256>>(),
        None => runtime::revert(AssetForwarderError::InvalidAmounts),
    };
    (recipient, tokens_array, amounts_array)
}

#[no_mangle]
pub extern "C" fn i_receive() {
    let is_paused: bool = get_stored_value(constants::IS_PAUSED);
    if is_paused {
        runtime::revert(AssetForwarderError::ContractPaused);
    }
    let request_sender: String = runtime::get_named_arg("request_sender");
    let packet: Bytes = runtime::get_named_arg("packet");
    let caller = runtime::get_caller();
    let router_middleware_base: String = get_stored_value(constants::ROUTER_MIDDLEWARE_KEY);
    let gateway_contract: String = get_stored_value(constants::GATEWAY_CONTRACT_KEY);
    let gateway_contract_hash = ContractHash::from_formatted_str(&gateway_contract)
        .unwrap_or_else(|_| runtime::revert(AssetForwarderError::InvalidContractHash));
    if Key::from(caller) != Key::from(gateway_contract_hash) {
        runtime::revert(AssetForwarderError::InvalidGateway)
    }

    if keccak256(request_sender.as_bytes()) != router_middleware_base.as_bytes().into() {
        runtime::revert(AssetForwarderError::InvalidRequestSender)
    }

    let (recipient, tokens, amounts) = decode_packet(packet);
    if tokens.len() != amounts.len() {
        runtime::revert(AssetForwarderError::InvalidRefundData)
    }

    for (i, token) in tokens.iter().enumerate() {
        let amount = amounts[i];
        let token_contract = EntityAddr::from_formatted_str(token).unwrap();
        runtime::call_contract::<()>(
            token_contract.into(),
            "transfer",
            runtime_args! {
                "recipient" => recipient,
                "amount" => U512::from(amount.as_u128())
            },
        )
    }
}

#[no_mangle]
pub fn get_dest_details() -> Option<DestDetails> {
    let dest_details_uref = get_uref(constants::DEST_DETAILS_KEY);
    let dest_chain_id: Bytes32 = runtime::get_named_arg("dest_chain_id");

    let dest_chain_id_str = hex::encode(dest_chain_id.as_ref());
    let dest_details_dict =
        storage::dictionary_get(dest_details_uref, &dest_chain_id_str).unwrap_or_revert();
    dest_details_dict
}

#[no_mangle]
pub fn get_execute_record() -> bool {
    let message_hash: Bytes = runtime::get_named_arg("message");
    let execute_record_uref = get_uref(constants::EXECUTE_RECORD_KEY);
    let message_hash_str = bytes_to_hex_string(&message_hash);
    let execute_record_dict =
        storage::dictionary_get(execute_record_uref, &message_hash_str).unwrap_or_revert();
    let result = execute_record_dict.unwrap_or(false);
    runtime::ret(CLValue::from_t(result).unwrap_or_revert());
}

#[no_mangle]
pub extern "C" fn init() {
    ensure_not_init();

    runtime::put_key(constants::INITIALIZED, storage::new_uref(true).into());
    runtime::put_key(constants::IS_PAUSED, storage::new_uref(false).into());
    events::init_events();
}

fn ensure_not_init() {
    if let Some(initialized_key) = runtime::get_key(constants::INITIALIZED) {
        let initialized: bool = storage::read(initialized_key.into_uref().unwrap_or_revert())
            .unwrap_or_revert()
            .unwrap_or_default();

        if initialized {
            runtime::revert(AssetForwarderError::AlreadyInitialized);
        }
    }
}

// Helper function to read and write a dictionary
fn bytes_to_hex_string(bytes: &Bytes) -> String {
    hex::encode(bytes.as_ref())
}

pub fn read_execute_record(key: &Bytes) -> Option<bool> {
    let execute_dict = get_uref("execute_record");
    let key_str = bytes_to_hex_string(key);
    storage::dictionary_get(execute_dict, &key_str).unwrap_or_revert()
}

pub fn write_execute_record(key: &Bytes, value: bool) {
    let execute_dict = get_uref(constants::EXECUTE_RECORD_KEY);
    let key_str = bytes_to_hex_string(key);
    storage::dictionary_put(execute_dict, &key_str, value);
}

pub fn read_dest_details(key: &str) -> Option<DestDetails> {
    let dest_details_dict = get_uref(constants::DEST_DETAILS_KEY);
    storage::dictionary_get(dest_details_dict, key).unwrap_or_revert()
}

pub fn write_dest_details(key: &str, value: DestDetails) {
    let dest_details_dict = get_uref(constants::DEST_DETAILS_KEY);
    storage::dictionary_put(dest_details_dict, key, value);
}

#[no_mangle]
pub extern "C" fn call() {
    match runtime::get_key(&format!("{ACCESS_UREF}")) {
        Some(_) => {
            upgrade();
        }
        None => {
            install_contract();
        }
    }
}

pub fn upgrade() {
    let entry_points = entry_points();

    let contract_package_hash = runtime::get_key(&format!("{PACKAGE_NAME}"))
        .unwrap()
        .into_package_hash()
        .unwrap();

    let previous_contract_hash = runtime::get_key(&format!("{CONTRACT_NAME}"))
        .unwrap()
        .into_entity_hash()
        .unwrap();

    let (contract_hash, contract_version) = storage::add_contract_version(
        contract_package_hash,
        entry_points,
        NamedKeys::new(),
        Default::default(),
    );
    //
    storage::disable_contract_version(contract_package_hash, previous_contract_hash)
        .unwrap_or_revert_with(AssetForwarderError::FailedToDisableContractVersion);
    runtime::put_key(
        CONTRACT_NAME,
        Key::addressable_entity_key(EntityKindTag::SmartContract, contract_hash),
    );
    runtime::put_key(VERSION_KEY, storage::new_uref(contract_version).into());
}

fn install_contract() {
    let owner: AccountHash = runtime::get_caller();
    runtime::put_key(constants::OWNER, storage::new_uref(owner).into());

    let gateway_contract_key = runtime::get_named_arg::<Key>(constants::ARG_GATEWAY_CONTRACT);
    let gateway_contract_uref = storage::new_uref(gateway_contract_key.clone());

    // let token_messenger: ContractHash = runtime::get_named_arg(constants::ARG_TOKEN_MESSENGER);
    // let token_messenger_uref = storage::new_uref(token_messenger.clone());
    //
    let usdc_address_key = runtime::get_named_arg::<Key>(constants::ARG_USDC_ADDRESS);
    let usdc_address_uref = storage::new_uref(usdc_address_key.clone());
    //
    // let router_middleware: Key = runtime::get_named_arg(constants::ARG_ROUTER_MIDDLEWARE);
    // let router_middleware_address = router_middleware.to_string();
    // let hashed_router_middleware = keccak256(router_middleware_address.as_bytes());
    // let router_middleware_uref = storage::new_uref(hashed_router_middleware.to_vec());
    //
    // let min_gas_threshold: U256 = runtime::get_named_arg(constants::ARG_MIN_GAS_THRESHOLD);
    // let min_gas_threshold_uref = storage::new_uref(min_gas_threshold.clone());
    //
    let deposit_nonce: U128 = U128::one();
    let deposit_nonce_uref = storage::new_uref(deposit_nonce);

    let execute_record_dict = storage::new_dictionary("execute_record").unwrap_or_revert();
    let dest_details_dict = storage::new_dictionary("dest_details").unwrap_or_revert();

    let named_keys = {
        let mut named_keys = NamedKeys::new();
        named_keys.insert(constants::OWNER.to_string(), runtime::get_caller().into());
        // named_keys.insert(
        //     constants::MIN_GAS_THRESHOLD_KEY.to_string(),
        //     min_gas_threshold_uref.into(),
        // );
        named_keys.insert(
            constants::DEPOSIT_NONCE_KEY.to_string(),
            deposit_nonce_uref.into(),
        );
        // named_keys.insert(
        //     constants::EXECUTE_RECORD_KEY.to_string(),
        //     execute_record_uref.into(),
        // );
        // named_keys.insert(
        //     constants::DEST_DETAILS_KEY.to_string(),
        //     dest_details_uref.into(),
        // );
        // named_keys.insert(
        //     constants::ROUTER_MIDDLEWARE_KEY.to_string(),
        //     router_middleware_uref.into(),
        // );
        named_keys.insert(
            constants::USDC_ADDRESS_KEY.to_string(),
            usdc_address_uref.into(),
        );
        named_keys.insert(
            constants::GATEWAY_CONTRACT_KEY.to_string(),
            gateway_contract_uref.into(),
        );
        named_keys.insert(
            constants::EXECUTE_RECORD_KEY.to_string(),
            execute_record_dict.into(),
        );
        named_keys.insert(
            constants::DEST_DETAILS_KEY.to_string(),
            dest_details_dict.into(),
        );
        named_keys
    };

    let (contract_hash, contract_version) = storage::new_contract(
        entry_points(),
        Some(named_keys),
        Some(PACKAGE_NAME.to_string()),
        Some(ACCESS_UREF.to_string()),
        None,
    );

    let contract_hash_key =
        Key::addressable_entity_key(EntityKindTag::SmartContract, contract_hash);

    runtime::put_key(CONTRACT_NAME, contract_hash_key);
    runtime::put_key(VERSION_KEY, storage::new_uref(contract_version).into());
    runtime::call_contract::<()>(contract_hash, "init", runtime_args! {});
}

pub fn get_key<T: FromBytes + CLTyped>(name: &str) -> T {
    let key = runtime::get_key(name)
        .unwrap_or_revert_with(AssetForwarderError::FatalError)
        .try_into()
        .unwrap_or_revert_with(AssetForwarderError::FatalError);
    storage::read(key)
        .unwrap_or_revert_with(AssetForwarderError::FatalError)
        .unwrap_or_revert_with(AssetForwarderError::FatalError)
}

pub fn check_admin_account() {
    let admin = runtime::get_key(constants::OWNER).unwrap();

    let caller = contract::utils::get_immediate_caller_address()
        .unwrap_or_revert_with(AssetForwarderError::FailedToRetrieveImmediateCaller);

    if admin != caller {
        runtime::revert(AssetForwarderError::AdminError);
    }
}

#[no_mangle]
pub extern "C" fn withdraw_funds() {
    check_admin_account();
    let token: Key = runtime::get_named_arg("token");
    let token_address: AddressableEntityHash = token
        .into_entity_hash()
        .unwrap_or_revert_with(AssetForwarderError::InvalidContractHash);
    let amount: U256 = runtime::get_named_arg("amount");
    let recipient: Key = runtime::get_named_arg("recipient");
    let caller = contract::utils::get_immediate_caller_address()
        .unwrap_or_revert_with(AssetForwarderError::FailedToRetrieveImmediateCaller);
    let transfer_from_args = runtime_args! {
        "owner" => caller,
        "recipient" => recipient,
        "amount" => amount,
    };

    let _ = runtime::call_contract::<()>(token_address, "transfer_from", transfer_from_args);
}
