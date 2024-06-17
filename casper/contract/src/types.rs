use casper_types::{account::AccountHash, CLType, U128, U512};

use serde::{Deserialize, Serialize};
extern crate alloc;
use alloc::{boxed::Box, string::String, vec::Vec};

pub type Bytes20 = [u8; 20];
pub type Bytes32 = [u8; 32];
pub type Bytes = Vec<u8>;

pub fn bytes20_type() -> CLType {
    CLType::ByteArray(20)
}

pub fn bytes32_type() -> CLType {
    CLType::ByteArray(32)
}

pub fn bytes_type() -> CLType {
    CLType::List(Box::new(CLType::U8))
}

#[derive(Debug, Serialize, Deserialize, PartialEq, Eq, Clone)]
#[serde(rename_all = "snake_case")]
pub struct DepositData {
    pub partner_id: U128,
    pub amount: U512,
    pub dest_amount: U128,
    pub src_token: String,
    pub refund_recipient: AccountHash,
    pub dest_chain_id_bytes: Bytes,
}

#[derive(Debug, Serialize, Deserialize, PartialEq, Eq, Clone)]
#[serde(rename_all = "snake_case")]
pub struct RelayData {
    pub amount: U128,
    pub src_chain_id: Bytes32,
    pub deposit_id: U128,
    pub dest_token: String,
    pub recipient: Vec<u8>,
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub struct RelayDataMessage {
    pub amount: U128,
    pub src_chain_id: Bytes32,
    pub deposit_id: U128,
    pub dest_token: String,
    pub recipient: Vec<u8>,
    pub message: Vec<u8>,
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize, Clone)]
#[serde(rename_all = "snake_case")]
pub struct IDepositArgs {
    pub deposit_data: DepositData,
    pub dest_token: Vec<u8>,
    pub recipient: Vec<u8>,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
pub struct IDepositMessageArgs {
    pub deposit_data: DepositData,
    pub dest_token: Vec<u8>,
    pub recipient: Vec<u8>,
    pub message: Vec<u8>,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
pub struct IDepositInfoUpdateArgs {
    pub src_token: String,
    pub fee_amount: U128,
    pub deposit_id: U128,
    pub initiate_withdrawal: bool,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
pub struct ForwarderBalances {
    pub forwarder: AccountHash,
    pub token: String,
}
