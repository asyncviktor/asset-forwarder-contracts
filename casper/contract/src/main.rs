#![no_std]
#![no_main]

#[cfg(not(target_arch = "wasm32"))]
compile_error!("target arch should be wasm32: compile with '--target wasm32-unknown-unknown'");
// We need to explicitly import the std alloc crate and `alloc::string::String` as we're in a
// `no_std` environment.
extern crate alloc;

use alloc::{
    boxed::Box,
    collections::BTreeMap,
    format,
    string::{String, ToString},
    vec,
    vec::Vec,
};

use casper_contract::contract_api::{account as casper_account, system};
#[allow(unused_imports, clippy::single_component_path_imports)]
use casper_contract::{
    contract_api::{runtime, storage},
    unwrap_or_revert::UnwrapOrRevert,
};
use casper_types::{
    account::{self, AccountHash},
    bytesrepr::{Bytes, FromBytes, ToBytes},
    contracts::NamedKeys,
    runtime_args, ApiError, CLTyped, CLValue, ContractHash, ContractPackageHash, Key, Motes,
    RuntimeArgs, URef, U128, U256, U512,
};
use contract::{
    constants::{self, MAX_TRANSFER_SIZE},
    events::{FundsDepositedEventLog, FundsDepositedWithMessageEventLog, FundsPaidEventLog},
    types::{Bytes32, DepositData},
};
use contract::{entry_points::entry_points, events};
use ethabi::{encode, ParamType, Token};
use sha3::{Digest, Keccak256};

use core::panic::PanicInfo;
#[panic_handler]
fn panic(_info: &PanicInfo) -> ! {
    loop {}
}

// extern crate wee_alloc;
//
// #[global_allocator]
// static ALLOC: wee_alloc::WeeAlloc = wee_alloc::WeeAlloc::INIT;

pub fn keccak256(data: &[u8]) -> Box<[u8]> {
    let mut hasher = Keccak256::new();
    hasher.update(data);
    let result = hasher.finalize();
    result.to_vec().into_boxed_slice()
}

/// An error enum which can be converted to a `u16` so it can be returned as an `ApiError::User`.
#[repr(u16)]
enum Error {
    InvalidArgumentLength = 0,
    AmountTooLarge = 1,
    AlreadyDeployed = 2,
    AdminError = 3,
    FatalError = 4,
    InvalidContractHash = 5,
    InvalidRecipient = 6,
    MessageAlreadyExecuted = 7,
    InvalidRequestSender = 8,
    InvalidGateway = 9,
    InvalidRefundData = 10,
    DecodingError = 11,
    InvalidTokens = 12,
    InvalidAmounts = 13,
}

impl From<Error> for ApiError {
    fn from(error: Error) -> Self {
        ApiError::User(error as u16)
    }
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

// #[no_mangle]
// pub extern "C" fn set_dest_details() {
//     let dest_chain_id_bytes: Bytes = runtime::get_named_arg("dest_chain_id_bytes");
//     let domain_id: U128 = runtime::get_named_arg("domain_id");
//     let fee: U256 = runtime::get_named_arg("fee");
//     let is_set: bool = runtime::get_named_arg("is_set");
// }

#[no_mangle]
pub extern "C" fn i_deposit() {
    let partner_id: U128 = runtime::get_named_arg("partner_id");
    let amount: U512 = runtime::get_named_arg("amount");
    let refund_recipient: String = runtime::get_named_arg("refund_recipient");
    let dest_chain_id_bytes: Bytes = runtime::get_named_arg("dest_chain_id_bytes");
    let dest_token: Bytes = runtime::get_named_arg("dest_token");
    let dest_amount: U128 = runtime::get_named_arg("dest_amount");
    let recipient: Vec<u8> = runtime::get_named_arg("recipient");

    if amount.as_u128() > MAX_TRANSFER_SIZE {
        runtime::revert(Error::AmountTooLarge);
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

    let caller = casper_account::get_main_purse();
    let key: Key = runtime::get_key(constants::CONTRACT_PURSE).unwrap_or_revert();
    let contract_purse: URef = key.into_uref().unwrap_or_revert();
    system::transfer_from_purse_to_purse(caller, contract_purse, amount, None).unwrap();
    events::emit_event(events::Event::FundsDepositedEventLog(
        FundsDepositedEventLog {
            partner_id,
            amount,
            dest_chain_id_bytes: dest_chain_id_bytes.to_vec(),
            dest_amount,
            deposit_id: deposit_nonce,
            src_token: "native".to_string(),
            recipient,
            refund_recipient,
            dest_token: dest_token.to_vec(),
        },
    ))
}

#[no_mangle]
pub extern "C" fn i_deposit_erc20() {
    let partner_id: U128 = runtime::get_named_arg("partner_id");
    let src_token: String = runtime::get_named_arg("src_token");
    let amount: U512 = runtime::get_named_arg("amount");
    let refund_recipient: AccountHash = runtime::get_named_arg("refund_recipient");
    let dest_chain_id_bytes: Bytes = runtime::get_named_arg("dest_chain_id_bytes");
    let dest_token: Vec<u8> = runtime::get_named_arg("dest_token");
    let dest_amount: U128 = runtime::get_named_arg("dest_amount");
    let recipient: Vec<u8> = runtime::get_named_arg("recipient");

    if amount.as_u128() > MAX_TRANSFER_SIZE {
        runtime::revert(Error::AmountTooLarge);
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

    let src_token_hash = ContractHash::from_formatted_str(&src_token).unwrap_or_else(|_| {
        runtime::revert(Error::InvalidContractHash);
    });
    runtime::call_contract::<()>(
        src_token_hash,
        "transfer_from",
        runtime_args! {
          "owner" => runtime::get_caller(),
          "recipient" => AccountHash::new(recipient.clone().try_into().unwrap_or_else(|_| runtime::revert(Error::InvalidRecipient))),
          "amount" => amount,
        },
    );

    events::emit_event(events::Event::FundsDepositedEventLog(
        FundsDepositedEventLog {
            partner_id,
            amount,
            dest_chain_id_bytes: dest_chain_id_bytes.to_vec(),
            dest_amount,
            deposit_id: deposit_nonce,
            src_token,
            recipient,
            refund_recipient: refund_recipient.to_string(),
            dest_token,
        },
    ))
}

#[no_mangle]
pub extern "C" fn i_deposit_with_message() {
    let partner_id: U128 = runtime::get_named_arg("partner_id");
    let _src_token: String = runtime::get_named_arg("src_token");
    let amount: U512 = runtime::get_named_arg("amount");
    let refund_recipient: String = runtime::get_named_arg("refund_recipient");
    let dest_chain_id_bytes: Bytes = runtime::get_named_arg("dest_chain_id_bytes");
    let dest_token: Vec<u8> = runtime::get_named_arg("dest_token");
    let dest_amount: U128 = runtime::get_named_arg("dest_amount");
    let recipient: Vec<u8> = runtime::get_named_arg("recipient");
    let message: Vec<u8> = runtime::get_named_arg("message");

    if amount.as_u128() > MAX_TRANSFER_SIZE {
        runtime::revert(Error::AmountTooLarge);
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

    let caller = casper_account::get_main_purse();
    let key: Key = runtime::get_key(constants::CONTRACT_PURSE).unwrap_or_revert();
    let contract_purse: URef = key.into_uref().unwrap_or_revert();
    system::transfer_from_purse_to_purse(caller, contract_purse, amount, None).unwrap();
    events::emit_event(events::Event::FundsDepositedWithMessageEventLog(
        FundsDepositedWithMessageEventLog {
            partner_id,
            amount,
            dest_chain_id_bytes: dest_chain_id_bytes.to_vec(),
            dest_amount,
            deposit_id: deposit_nonce,
            src_token: "native".to_string(),
            recipient,
            refund_recipient: refund_recipient.to_string(),
            dest_token,
            message,
        },
    ))
}

#[no_mangle]
pub extern "C" fn i_relay() {
    let amount: U128 = runtime::get_named_arg("amount");
    let src_chain_id: Bytes32 = runtime::get_named_arg("src_chain_id");
    let deposit_id: U128 = runtime::get_named_arg("deposit_id");
    let dest_token: String = runtime::get_named_arg("dest_token");
    let recipient: Bytes = runtime::get_named_arg("recipient");
    let amount_token: Token =
        Token::Uint(ethabi::ethereum_types::U256::from(amount.clone().as_u128()));
    let src_chain_id_token: Token = Token::FixedBytes(src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(ethabi::ethereum_types::U256::from(
        deposit_id.clone().as_u128(),
    ));
    let recipient_token: Token = Token::Bytes(recipient.clone().to_vec());
    let encoded = encode(&[
        amount_token,
        src_chain_id_token,
        deposit_id_token,
        recipient_token,
    ]);
    let message = keccak256(&encoded).into_vec();
    let mut execute_record: BTreeMap<Bytes, bool> = get_stored_value(constants::EXECUTE_RECORD_KEY);
    let key = Bytes::from(message.clone());
    let is_already_executed = *execute_record.get(&key).unwrap_or(&false);
    if is_already_executed {
        runtime::revert(Error::MessageAlreadyExecuted)
    }
    execute_record.insert(key, true);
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
    events::emit_event(events::Event::FundsPaidEventLog(FundsPaidEventLog {
        message_hash: message,
        forwarder: runtime::get_caller().to_string(),
        nonce: deposit_nonce,
    }))
}

#[no_mangle]
pub extern "C" fn i_relay_with_message() {
    let amount: U128 = runtime::get_named_arg("amount");
    let src_chain_id: Bytes32 = runtime::get_named_arg("src_chain_id");
    let deposit_id: U128 = runtime::get_named_arg("deposit_id");
    let dest_token: String = runtime::get_named_arg("dest_token");
    let recipient: Bytes = runtime::get_named_arg("recipient");
    let message: Bytes = runtime::get_named_arg("message");

    let amount_token: Token =
        Token::Uint(ethabi::ethereum_types::U256::from(amount.clone().as_u128()));
    let src_chain_id_token: Token = Token::FixedBytes(src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(ethabi::ethereum_types::U256::from(
        deposit_id.clone().as_u128(),
    ));
    let recipient_token: Token = Token::Bytes(recipient.clone().to_vec());
    let message_token: Token = Token::Bytes(message.clone().to_vec());

    let encoded = encode(&[
        amount_token,
        src_chain_id_token,
        deposit_id_token,
        recipient_token,
        message_token,
    ]);
    let message_hash = keccak256(&encoded).into_vec();
    let mut execute_record: BTreeMap<Bytes, bool> = get_stored_value(constants::EXECUTE_RECORD_KEY);
    let key = Bytes::from(message_hash.clone());
    let is_already_executed = *execute_record.get(&key).unwrap_or(&false);
    if is_already_executed {
        runtime::revert(Error::MessageAlreadyExecuted)
    }
    execute_record.insert(key, true);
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
    events::emit_event(events::Event::FundsPaidEventLog(FundsPaidEventLog {
        message_hash: message.to_vec(),
        forwarder: runtime::get_caller().to_string(),
        nonce: deposit_nonce,
    }))
}

pub fn decode_packet(packet_bytes: Bytes) -> (String, Vec<String>, Vec<U256>) {
    let param_types = vec![
        ParamType::Address,
        ParamType::Array(Box::new(ParamType::Address)),
        ParamType::Array(Box::new(ParamType::Uint(256))),
    ];

    let token_vec = match ethabi::decode(&param_types, &packet_bytes) {
        Ok(data) => data,
        Err(_) => runtime::revert(Error::DecodingError),
    };
    let recipient = match token_vec[0].clone().into_address() {
        Some(address) => format!("{:?}", address),
        None => runtime::revert(Error::InvalidRecipient),
    };
    let tokens_array = match token_vec[1].clone().into_array() {
        Some(array) => array
            .into_iter()
            .map(|token| token.into_address().unwrap().to_string())
            .collect(),
        None => runtime::revert(Error::InvalidTokens),
    };

    let amounts_array = match token_vec[2].clone().into_array() {
        Some(array) => array
            .into_iter()
            .map(|token| {
                let eth_u256 = token.into_uint().unwrap();
                U256::from(eth_u256.as_u128())
            })
            .collect(),
        None => runtime::revert(Error::InvalidAmounts),
    };
    (recipient, tokens_array, amounts_array)
}

#[no_mangle]
pub extern "C" fn i_receive() {
    let request_sender: String = runtime::get_named_arg("request_sender");
    let packet: Bytes = runtime::get_named_arg("packet");
    let caller = runtime::get_caller();
    let router_middleware_base: String = get_stored_value(constants::ROUTER_MIDDLEWARE_KEY);
    let gateway_contract: String = get_stored_value(constants::GATEWAY_CONTRACT_KEY);
    let gateway_contract_hash = ContractHash::from_formatted_str(&gateway_contract)
        .unwrap_or_else(|_| runtime::revert(Error::InvalidContractHash));
    if Key::from(caller) != Key::from(gateway_contract_hash) {
        runtime::revert(Error::InvalidGateway)
    }

    if keccak256(request_sender.as_bytes()) != router_middleware_base.as_bytes().into() {
        runtime::revert(Error::InvalidRequestSender)
    }

    let (recipient, tokens, amounts) = decode_packet(packet);
    if tokens.len() != amounts.len() {
        runtime::revert(Error::InvalidRefundData)
    }

    for (i, token) in tokens.iter().enumerate() {
        let amount = amounts[i];
        let recipient_hash: [u8; 32] = recipient
            .as_bytes()
            .try_into()
            .unwrap_or_else(|_| runtime::revert(Error::InvalidRecipient));
        match ContractHash::from_formatted_str(token) {
            Ok(contract_hash) => runtime::call_contract::<()>(
                contract_hash,
                "transfer",
                runtime_args! {
                    "recipient" => AccountHash::new(recipient_hash),
                    "amount" => U512::from(amount.as_u128())
                },
            ),
            Err(_) => {
                let caller = casper_account::get_main_purse();
                let key: Key = runtime::get_key(constants::CONTRACT_PURSE).unwrap_or_revert();
                let contract_purse: URef = key.into_uref().unwrap_or_revert();
                system::transfer_from_purse_to_purse(
                    contract_purse,
                    caller,
                    U512::from(amount.as_u128()),
                    None,
                )
                .unwrap();
            }
        }
    }
}

// #[no_mangle]
// pub extern "C" fn i_deposit_usdc() {
//     let partner_id: U128 = runtime::get_named_arg("partner_id");
//     let dest_chain_id_bytes: Bytes = runtime::get_named_arg("dest_chain_id_bytes");
//     let recipient: Bytes = runtime::get_named_arg("recipient");
//     let amount: U128 = runtime::get_named_arg("amount");
//     if amount.as_u128() > MAX_TRANSFER_SIZE {
//         runtime::revert(Error::AmountTooLarge);
//     }
//     // let transfer_args = runtime_args ! {
//     //     "sender" => sender,
//     //     "recipient"
//     // }
// }

#[no_mangle]
pub extern "C" fn call() {
    // if runtime::get_key(constants::contract::ACCESS_UREF).is_some() {
    //     runtime::revert(Error::AlreadyDeployed)
    // }
    install_contract();
}

fn install_contract() {
    let named_keys = {
        let mut named_keys = NamedKeys::new();
        named_keys.insert(
            constants::init::INSTALLER.to_string(),
            runtime::get_caller().into(),
        );
        named_keys
    };

    let (contract_hash, contract_version) = storage::new_contract(
        entry_points(),
        Some(named_keys),
        Some(constants::contract::PACKAGE_NAME.to_string()),
        Some(constants::contract::ACCESS_UREF.to_string()),
    );
    runtime::put_key(constants::contract::KEY, contract_hash.into());
    runtime::put_key(
        constants::contract::VERSION_KEY,
        storage::new_uref(contract_version).into(),
    );
    // runtime::call_contract(
    //     contract_hash,
    //     constants::init::ENTRYPOINT,
    //     RuntimeArgs::new(),
    // )
    events::init_events();
}

pub fn get_key<T: FromBytes + CLTyped>(name: &str) -> T {
    let key = runtime::get_key(name)
        .unwrap_or_revert_with(Error::FatalError)
        .try_into()
        .unwrap_or_revert_with(Error::FatalError);
    storage::read(key)
        .unwrap_or_revert_with(Error::FatalError)
        .unwrap_or_revert_with(Error::FatalError)
}

pub fn check_admin_account() {
    let admin: AccountHash = get_key(constants::OWNER);
    let caller = runtime::get_caller();
    if admin != caller {
        runtime::revert(Error::AdminError);
    }
}

#[no_mangle]
pub extern "C" fn withdraw() {
    check_admin_account();

    let key: Key = runtime::get_key(constants::CONTRACT_PURSE).unwrap_or_revert();
    let contract_purse: URef = key.into_uref().unwrap_or_revert();
    let owner: AccountHash = runtime::get_caller();
    let balance: U512 = system::get_purse_balance(contract_purse).unwrap_or_revert();

    system::transfer_from_purse_to_account(contract_purse, owner, balance, None).unwrap();
}

#[no_mangle]
pub extern "C" fn init() {
    let owner: AccountHash = runtime::get_caller();
    runtime::put_key(constants::OWNER, storage::new_uref(owner).into());

    let gateway_contract: String = runtime::get_named_arg(constants::ARG_GATEWAY_CONTRACT);
    let gateway_contract_uref = storage::new_uref(gateway_contract.clone());
    runtime::put_key(
        constants::GATEWAY_CONTRACT_KEY,
        Key::URef(gateway_contract_uref),
    );

    // let token_messenger: ContractHash = runtime::get_named_arg(constants::ARG_TOKEN_MESSENGER);
    // let token_messenger_uref = storage::new_uref(token_messenger.clone());
    // runtime::put_key(
    //     constants::TOKEN_MESSENGER_KEY,
    //     Key::URef(token_messenger_uref),
    // );

    let usdc_address: ContractHash = runtime::get_named_arg(constants::ARG_USDC_ADDRESS);
    let usdc_address_uref = storage::new_uref(usdc_address.clone());
    runtime::put_key(constants::USDC_ADDRESS_KEY, Key::URef(usdc_address_uref));

    let router_middleware: String = runtime::get_named_arg(constants::ARG_ROUTER_MIDDLEWARE);
    let router_middleware_uref = storage::new_uref(router_middleware.clone());
    runtime::put_key(
        constants::ROUTER_MIDDLEWARE_KEY,
        Key::URef(router_middleware_uref),
    );

    let min_gas_threshold: U256 = runtime::get_named_arg(constants::ARG_MIN_GAS_THRESHOLD);
    let min_gas_threshold_uref = storage::new_uref(min_gas_threshold.clone());
    runtime::put_key(
        constants::MIN_GAS_THRESHOLD_KEY,
        Key::URef(min_gas_threshold_uref),
    );

    let deposit_nonce: U128 = U128::one();
    let deposit_nonce_uref = storage::new_uref(deposit_nonce);
    runtime::put_key(constants::DEPOSIT_NONCE_KEY, Key::URef(deposit_nonce_uref));

    let execute_record: BTreeMap<Bytes, bool> = BTreeMap::new();
    let execute_record_uref = storage::new_uref(execute_record);
    runtime::put_key(
        constants::EXECUTE_RECORD_KEY,
        Key::URef(execute_record_uref),
    );
    //let dest_details: BTreeMap<Bytes> = runtime::get_named_arg("dest_details");
}
