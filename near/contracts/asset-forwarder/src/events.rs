use near_sdk::{
    json_types::U128,
    serde::{Deserialize, Serialize},
    serde_json, AccountId,
};
use std::fmt;

use crate::constants::{CONTRACT_NAME, CONTRACT_VERSION};
use crate::types::Bytes32;

#[derive(Serialize, Deserialize, Debug)]
#[serde(tag = "event", content = "data")]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
#[non_exhaustive]
pub enum EventLogVariant {
    FundsDeposited(Vec<FundsDepositedEvent>),
    FundsDepositedWithMessage(Vec<FundsDepositedWithMessageEvent>),
    FundsPaid(Vec<FundsPaidEvent>),
    FundsPaidWithMessage(Vec<FundsPaidWithMessageEvent>),
    DepositInfoUpdate(Vec<DepositInfoUpdateEvent>),
}

#[derive(Serialize, Deserialize, Debug)]
#[serde(crate = "near_sdk::serde")]
pub struct EventLog {
    pub standard: String,
    pub version: String,

    // `flatten` to not have "event": {<EventLogVariant>} in the JSON, just have the contents of {<EventLogVariant>}.
    #[serde(flatten)]
    pub event: EventLogVariant,
}

impl EventLog {
    pub fn new(event: EventLogVariant) -> Self {
        Self {
            standard: CONTRACT_NAME.to_string(),
            version: CONTRACT_VERSION.to_string(),
            event,
        }
    }
}

impl fmt::Display for EventLog {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_fmt(format_args!(
            "EVENT_JSON:{}",
            &serde_json::to_string(self).map_err(|_| fmt::Error)?
        ))
    }
}

#[derive(Serialize, Deserialize, Debug)]
#[serde(crate = "near_sdk::serde")]
pub struct FundsDepositedEvent {
    pub partner_id: U128,
    pub amount: U128,
    pub dest_chain_id_bytes: Bytes32,
    pub dest_amount: U128,
    pub deposit_id: U128,
    pub src_token: AccountId,
    pub recipient: Vec<u8>,
    pub refund_recipient: AccountId,
    pub dest_token: Vec<u8>,
}

#[derive(Serialize, Deserialize, Debug)]
#[serde(crate = "near_sdk::serde")]
pub struct FundsPaidEvent {
    pub message_hash: Bytes32,
    pub forwarder: AccountId,
    pub nonce: U128,
    pub deposit_id: U128,
    pub src_chain_id: Bytes32,
    pub dest_token: AccountId,
    pub dest_amount: U128,
    pub forwarder_router_address: String,
}

#[derive(Serialize, Deserialize, Debug)]
#[serde(crate = "near_sdk::serde")]
pub struct FundsDepositedWithMessageEvent {
    pub partner_id: U128,
    pub amount: U128,
    pub dest_chain_id_bytes: Bytes32,
    pub dest_amount: U128,
    pub deposit_id: U128,
    pub src_token: AccountId,
    pub recipient: Vec<u8>,
    pub refund_recipient: AccountId,
    pub dest_token: Vec<u8>,
    pub message: Vec<u8>,
}

#[derive(Serialize, Deserialize, Debug)]
#[serde(crate = "near_sdk::serde")]
pub struct DepositInfoUpdateEvent {
    pub src_token: AccountId,
    pub fee_amount: U128,
    pub deposit_id: U128,
    pub event_nonce: U128,
    pub initiate_withdrawal: bool,
    pub depositor: AccountId,
}

#[derive(Serialize, Deserialize, Debug)]
#[serde(crate = "near_sdk::serde")]
pub struct FundsPaidWithMessageEvent {
    pub message_hash: Bytes32,
    pub forwarder: AccountId,
    pub nonce: U128,
    pub deposit_id: U128,
    pub exec_flag: bool,
    pub exec_data: Vec<u8>,
    pub src_chain_id: Bytes32,
    pub dest_token: AccountId,
    pub dest_amount: U128,
    pub forwarder_router_address: String,
}
