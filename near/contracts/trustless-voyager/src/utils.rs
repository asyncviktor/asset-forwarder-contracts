use std::str::FromStr;

use crate::types::{
    Bytes32, IDepositArgs, IDepositInfoUpdateArgs, IDepositMessageArgs, RelayData, RelayDataMessage,
};
use near_sdk::{env, json_types::U128, AccountId};
use router_wasm_bindings::ethabi::{decode, ParamType, Token};

pub(crate) fn add_u128(a: U128, b: U128) -> U128 {
    U128::from(u128::from(a) + u128::from(b))
}

pub(crate) fn decode_i_relay_args(amount: U128, payload: Vec<u8>) -> (RelayData, String) {
    let decoded_data = decode(
        &[
            ParamType::Uint(64),
            ParamType::Tuple(vec![
                ParamType::FixedBytes(32), //src_chain_id
                ParamType::Uint(128),      //deposit_id
                ParamType::String,         //dest_token
                ParamType::Bytes,          //recipient
                ParamType::Bytes,          //depositor
                ParamType::Bytes,          //router_address
            ]),
            ParamType::String,
        ],
        &payload,
    );

    if decoded_data.is_err() {
        let format_str: String = format!(
            "i_relay: could not decode payload into relay data, error: {:?}",
            decoded_data.unwrap_err()
        );
        env::panic_str(&format_str);
    }
    let decoded_data: Vec<Token> = decoded_data.unwrap();

    let data: Option<Vec<Token>> = decoded_data[1].clone().into_tuple();
    if data.is_none() {
        let format_str: String = format!("i_relay: could not decode decoded data into tuple");
        env::panic_str(&format_str);
    }
    let data: Vec<Token> = data.unwrap();

    let src_chain_id: Option<Vec<u8>> = data[0].clone().into_fixed_bytes();
    if src_chain_id.is_none() {
        let format_str: String = format!("i_relay: could not decode src_chain_id in relay data");
        env::panic_str(&format_str);
    }
    let src_chain_id: Result<Bytes32, Vec<u8>> = src_chain_id.unwrap().try_into();
    if src_chain_id.is_err() {
        let format_str: String = format!(
            "i_relay: invalid src_chain_id, error: {:?}",
            src_chain_id.unwrap_err()
        );
        env::panic_str(&format_str);
    }

    let src_chain_id: Bytes32 = src_chain_id.unwrap();
    let deposit_id = U128(data[1].clone().into_uint().unwrap().as_u128());

    let dest_token: Option<String> = data[2].clone().into_string();
    if dest_token.is_none() {
        let format_str: String = format!("i_relay: could not decode dest_token in relay data");
        env::panic_str(&format_str);
    }
    let dest_token = dest_token.unwrap().parse();
    if dest_token.is_err() {
        let format_str: String = format!(
            "i_relay: could not decode dest_token in relay data to account id, error: {:?}",
            dest_token.unwrap_err()
        );
        env::panic_str(&format_str);
    }
    let dest_token: AccountId = dest_token.unwrap();

    let recipient: Option<Vec<u8>> = data[3].clone().into_bytes();
    if recipient.is_none() {
        let format_str: String = format!("i_relay: could not decode recipient in relay data");
        env::panic_str(&format_str);
    }
    let recipient: Vec<u8> = recipient.unwrap();

    let depositor: Option<Vec<u8>> = data[4].clone().into_bytes();
    if depositor.is_none() {
        let format_str: String = format!("i_relay: could not decode depositor in relay data");
        env::panic_str(&format_str);
    }
    let depositor: Vec<u8> = depositor.unwrap();

    let router_address: Option<Vec<u8>> = data[5].clone().into_bytes();
    if router_address.is_none() {
        let format_str: String = format!("i_relay: could not decode router_address in relay data");
        env::panic_str(&format_str);
    }
    let router_address: Vec<u8> = router_address.unwrap();

    let forwarder_router_address = decoded_data[2].clone().into_string().unwrap();
    let relay_data: RelayData = RelayData {
        amount,
        src_chain_id,
        deposit_id,
        dest_token,
        recipient,
        depositor,
        router_address,
    };

    return (relay_data, forwarder_router_address);
}

pub(crate) fn decode_irelay_with_message(
    amount: U128,
    payload: Vec<u8>,
) -> (RelayDataMessage, String) {
    let decoded_data = decode(
        &[
            ParamType::Uint(64),
            ParamType::Tuple(vec![
                ParamType::FixedBytes(32), //src_chain_id
                ParamType::Uint(128),      //deposit_id
                ParamType::String,         //dest_token
                ParamType::Bytes,          //recipient
                ParamType::Bytes,          //depositor
                ParamType::Bytes,          //router_address
                ParamType::Bytes,          //message
            ]),
            ParamType::String,
        ],
        &payload,
    );

    if decoded_data.is_err() {
        let format_str: String = format!(
            "i_relay: could not decode payload into relay data, error: {:?}",
            decoded_data.unwrap_err()
        );
        env::panic_str(&format_str);
    }
    let decoded_data: Vec<Token> = decoded_data.unwrap();

    let data: Option<Vec<Token>> = decoded_data[1].clone().into_tuple();
    if data.is_none() {
        let format_str: String = format!("i_relay: could not decode decoded data into tuple");
        env::panic_str(&format_str);
    }
    let data: Vec<Token> = data.unwrap();

    let src_chain_id: Option<Vec<u8>> = data[0].clone().into_fixed_bytes();
    if src_chain_id.is_none() {
        let format_str: String = format!("i_relay: could not decode src_chain_id in relay data");
        env::panic_str(&format_str);
    }
    let src_chain_id: Result<Bytes32, Vec<u8>> = src_chain_id.unwrap().try_into();
    if src_chain_id.is_err() {
        let format_str: String = format!(
            "i_relay: invalid src_chain_id, error: {:?}",
            src_chain_id.unwrap_err()
        );
        env::panic_str(&format_str);
    }

    let src_chain_id: Bytes32 = src_chain_id.unwrap();
    let deposit_id = U128(data[1].clone().into_uint().unwrap().as_u128());

    let dest_token: Option<String> = data[2].clone().into_string();
    if dest_token.is_none() {
        let format_str: String = format!("i_relay: could not decode dest_token in relay data");
        env::panic_str(&format_str);
    }
    let dest_token = dest_token.unwrap().parse();
    if dest_token.is_err() {
        let format_str: String = format!(
            "i_relay: could not decode dest_token in relay data to account id, error: {:?}",
            dest_token.unwrap_err()
        );
        env::panic_str(&format_str);
    }
    let dest_token: AccountId = dest_token.unwrap();

    let recipient: Option<Vec<u8>> = data[3].clone().into_bytes();
    if recipient.is_none() {
        let format_str: String = format!("i_relay: could not decode recipient in relay data");
        env::panic_str(&format_str);
    }
    let recipient: Vec<u8> = recipient.unwrap();

    let depositor: Option<Vec<u8>> = data[4].clone().into_bytes();
    if depositor.is_none() {
        let format_str: String = format!("i_relay: could not decode depositor in relay data");
        env::panic_str(&format_str);
    }
    let depositor: Vec<u8> = depositor.unwrap();

    let router_address: Option<Vec<u8>> = data[5].clone().into_bytes();
    if router_address.is_none() {
        let format_str: String = format!("i_relay: could not decode router_address in relay data");
        env::panic_str(&format_str);
    }
    let router_address: Vec<u8> = router_address.unwrap();

    let message: Option<Vec<u8>> = data[6].clone().into_bytes();
    if message.is_none() {
        let format_str: String = format!("i_relay: could not decode message in relay data");
        env::panic_str(&format_str);
    }
    let message: Vec<u8> = message.unwrap();

    let forwarder_router_address = decoded_data[2].clone().into_string().unwrap();
    let relay_data: RelayDataMessage = RelayDataMessage {
        amount,
        src_chain_id,
        deposit_id,
        dest_token,
        recipient,
        depositor,
        router_address,
        message,
    };

    return (relay_data, forwarder_router_address);
}

pub(crate) fn decode_ideposit(amount: U128, payload: Vec<u8>) -> IDepositArgs {
    // partner_id, dest_chain_id_bytes: Bytes32, recipient: Vec<u8>, dest_amount: U128
    let decoded_data = decode(
        &[
            ParamType::Uint(64),       // request_type
            ParamType::Uint(128),      // partner_id
            ParamType::FixedBytes(32), // dest_chain_id_bytes
            ParamType::Bytes,          // recipient
            ParamType::String,         // src_token
            ParamType::Uint(128),      // dest_amount
        ],
        &payload,
    );

    if decoded_data.is_err() {
        let format_str: String = format!("deposit: could not decode payload into request_type,partner_id, dest_chain_id_bytes, recipient, and dest_amount. Error in decoding: {:?}", decoded_data.unwrap_err());
        env::panic_str(&format_str);
    }
    let decoded_data = decoded_data.unwrap();
    let dest_chain_id_bytes: Option<Vec<u8>> = decoded_data[2].clone().into_fixed_bytes();
    let dest_chain_id_bytes: Result<Bytes32, Vec<u8>> = dest_chain_id_bytes.unwrap().try_into();
    if dest_chain_id_bytes.is_err() {
        let format_str: String = format!(
            "deposit: dest_chain_id_bytes is invalid. Error in getting dest_chain_id_bytes: {:?}",
            dest_chain_id_bytes.unwrap_err()
        );
        env::panic_str(&format_str);
    }
    let dest_chain_id_bytes: Bytes32 = dest_chain_id_bytes.unwrap();
    let partner_id = U128(decoded_data[1].clone().into_uint().unwrap().as_u128());
    let recipient = decoded_data[3].clone().into_bytes();
    if recipient.is_none() {
        let format_str: String = format!("deposit: error in getting recipient");
        env::panic_str(&format_str);
    }
    let recipient = recipient.unwrap();
    let src_token = AccountId::from_str(&decoded_data[4].clone().into_string().unwrap());
    if src_token.is_err() {
        let format_str: String = format!("deposit: error in getting src token");
        env::panic_str(&format_str);
    }
    let src_token = src_token.unwrap();
    let dest_amount = U128(decoded_data[5].clone().into_uint().unwrap().as_u128());

    return IDepositArgs {
        partner_id,
        dest_chain_id_bytes,
        recipient,
        src_token,
        amount,
        dest_amount,
    };
}

pub(crate) fn decode_ideposit_with_message(amount: U128, payload: Vec<u8>) -> IDepositMessageArgs {
    // partner_id, dest_chain_id_bytes: Bytes32, recipient: Vec<u8>, dest_amount: U128, message: Vec<u8>
    let decoded_data = decode(
        &[
            ParamType::Uint(64),       // request_type
            ParamType::Uint(128),      // partner_id
            ParamType::FixedBytes(32), // dest_chain_id_bytes
            ParamType::Bytes,          // recipient
            ParamType::String,         // src_token
            ParamType::Uint(128),      // dest_amount
            ParamType::Bytes,          // message
        ],
        &payload,
    );

    if decoded_data.is_err() {
        let format_str: String = format!("deposit: could not decode payload into request_type,partner_id, dest_chain_id_bytes, recipient, and dest_amount. Error in decoding: {:?}", decoded_data.unwrap_err());
        env::panic_str(&format_str);
    }
    let decoded_data = decoded_data.unwrap();
    let dest_chain_id_bytes: Option<Vec<u8>> = decoded_data[2].clone().into_fixed_bytes();
    let dest_chain_id_bytes: Result<Bytes32, Vec<u8>> = dest_chain_id_bytes.unwrap().try_into();
    if dest_chain_id_bytes.is_err() {
        let format_str: String = format!(
            "deposit: dest_chain_id_bytes is invalid. Error in getting dest_chain_id_bytes: {:?}",
            dest_chain_id_bytes.unwrap_err()
        );
        env::panic_str(&format_str);
    }
    let dest_chain_id_bytes: Bytes32 = dest_chain_id_bytes.unwrap();
    let partner_id = U128(decoded_data[1].clone().into_uint().unwrap().as_u128());
    let recipient = decoded_data[3].clone().into_bytes();
    if recipient.is_none() {
        let format_str: String = format!("deposit: error in getting recipient");
        env::panic_str(&format_str);
    }
    let recipient = recipient.unwrap();
    let src_token = AccountId::from_str(&decoded_data[4].clone().into_string().unwrap());
    if src_token.is_err() {
        let format_str: String = format!("deposit: error in getting src token");
        env::panic_str(&format_str);
    }
    let src_token = src_token.unwrap();
    let dest_amount = U128(decoded_data[5].clone().into_uint().unwrap().as_u128());
    let message = decoded_data[6].clone().into_bytes().unwrap();

    return IDepositMessageArgs {
        partner_id,
        dest_chain_id_bytes,
        recipient,
        src_token,
        amount,
        dest_amount,
        message,
    };
}

pub(crate) fn decode_ideposit_info_update(
    amount: U128,
    payload: Vec<u8>,
) -> IDepositInfoUpdateArgs {
    // src_token,
    let decoded_data = decode(
        &[
            ParamType::Uint(64),  // request_type
            ParamType::String,    // src_token
            ParamType::Uint(128), // deposit id
            ParamType::Bool,      // initiate withdrawal
        ],
        &payload,
    );

    if decoded_data.is_err() {
        let format_str: String = format!("deposit: could not decode payload into request_type,partner_id, dest_chain_id_bytes, recipient, and dest_amount. Error in decoding: {:?}", decoded_data.unwrap_err());
        env::panic_str(&format_str);
    }
    let decoded_data = decoded_data.unwrap();

    let src_token = AccountId::from_str(&decoded_data[1].clone().into_string().unwrap());
    if src_token.is_err() {
        let format_str: String = format!("deposit: error in getting src token");
        env::panic_str(&format_str);
    }
    let src_token = src_token.unwrap();
    let deposit_id = U128(decoded_data[2].clone().into_uint().unwrap().as_u128());
    let initiate_withdrawal = decoded_data[3].clone().into_bool().unwrap();

    return IDepositInfoUpdateArgs {
        src_token,
        fee_amount: amount,
        deposit_id,
        initiate_withdrawal,
    };
}

pub(crate) fn decode_refund_forwarder(payload: &Vec<u8>) -> (AccountId, Vec<AccountId>, Vec<U128>) {
    let decoded_data = decode(
        &[
            ParamType::Uint(64), // request_type
            ParamType::Bytes,
            ParamType::Array(Box::new(ParamType::String)),
            ParamType::Array(Box::new(ParamType::Uint(128))),
        ],
        &payload,
    );

    if decoded_data.is_err() {
        let format_str: String = format!("deposit: could not decode payload into request_type,partner_id, dest_chain_id_bytes, recipient, and dest_amount. Error in decoding: {:?}", decoded_data.unwrap_err());
        env::panic_str(&format_str);
    }
    let decoded = decoded_data.unwrap();

    let recipient: AccountId = get_account_id(
        decoded[1]
            .clone()
            .into_bytes()
            .expect("refund_forwarder: could not decode recipient address into bytes"),
    );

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

    return (recipient, tokens_array, amounts_array);
}

pub(crate) fn get_account_id(account: Vec<u8>) -> AccountId {
    let account = String::from_utf8(account);
    if account.is_err() {
        let format_str: String = format!(
            "get_account_id: could not decode account into string, error: {:?}",
            account.unwrap_err()
        );
        env::panic_str(&format_str);
    }
    let account = account.unwrap().parse();
    if account.is_err() {
        let format_str: String = format!(
            "get_account_id: could not decode account into account id, error: {:?}",
            account.unwrap_err()
        );
        env::panic_str(&format_str);
    }
    account.unwrap()
}
