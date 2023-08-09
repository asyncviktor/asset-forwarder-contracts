use std::str::FromStr;

use near_sdk::{
    borsh::{self, BorshDeserialize, BorshSerialize},
    env,
    json_types::U128,
    serde::{Deserialize, Serialize},
    AccountId,
};
use router_wasm_bindings::ethabi::{decode, ParamType, Token};

use crate::types::{Bytes32, RelayData};

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct IRelayArgs {
    pub relay_data: RelayData,
    pub forwarder_router_address: String,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct ISendArgs {
    pub partner_id: U128,
    pub dest_chain_id_bytes: Bytes32,
    pub recipient: Vec<u8>,
    pub src_token: AccountId,
    pub amount: U128,
    pub dest_amount: U128,
}

pub(crate) fn add_u128(a: U128, b: U128) -> U128 {
    U128::from(u128::from(a) + u128::from(b))
}

pub(crate) fn decode_i_relay_args(amount: U128, payload: Vec<u8>) -> IRelayArgs {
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

    return IRelayArgs {
        relay_data,
        forwarder_router_address,
    };
}

pub(crate) fn decode_i_send(amount: U128, payload: Vec<u8>) -> ISendArgs {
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

    return ISendArgs {
        partner_id,
        dest_chain_id_bytes,
        recipient,
        src_token,
        amount,
        dest_amount,
    };
}
