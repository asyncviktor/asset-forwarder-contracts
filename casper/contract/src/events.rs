extern crate alloc;
use crate::{
    constants::EVENTS,
    types::{Bytes, Bytes32},
};
use alloc::{string::String, vec::Vec};
use casper_contract::{contract_api::runtime, unwrap_or_revert::UnwrapOrRevert};
use casper_event_standard::{emit, Event, Schemas};
use casper_types::{U128, U512};
use serde::{Deserialize, Serialize};

pub fn record_event_dictionary(event: Event) {
    runtime::emit_message(EVENTS, &alloc::format!("{event:?}").into()).unwrap_or_revert()
}

#[derive(Debug)]
pub enum Event {
    FundsDepositedEventLog(FundsDepositedEventLog),
    FundsPaidEventLog(FundsPaidEventLog),
    FundsDepositedWithMessageEventLog(FundsDepositedWithMessageEventLog),
    FundsPaidWithMessageEventLog(FundsPaidWithMessageEventLog),
}

#[derive(Event, Serialize, Deserialize, Debug)]
pub struct FundsDepositedEventLog {
    pub partner_id: U128,
    pub amount: U512,
    pub dest_chain_id: String,
    pub dest_amount: U128,
    pub deposit_id: U128,
    pub src_token: Bytes,
    pub recipient: Bytes,
    pub refund_recipient: Bytes,
    pub dest_token: Bytes,
}

#[derive(Event, Serialize, Deserialize, Debug)]
pub struct FundsDepositedWithMessageEventLog {
    pub partner_id: U128,
    pub amount: U512,
    pub dest_chain_id: String,
    pub dest_amount: U128,
    pub deposit_id: U128,
    pub src_token: Bytes,
    pub recipient: Bytes,
    pub refund_recipient: Bytes,
    pub dest_token: Bytes,
    pub message: String,
}

#[derive(Event, Serialize, Deserialize, Debug)]
pub struct FundsPaidEventLog {
    pub message_hash: String,
    pub forwarder: String,
    pub nonce: U128,
    pub deposit_id: U128,
    pub src_chain_id: Bytes32,
    pub dest_token: String,
    pub dest_amount: U128,
    pub forwarder_router_address: String,
}

#[derive(Event, Serialize, Deserialize, Debug)]
pub struct FundsPaidWithMessageEventLog {
    pub message_hash: Bytes,
    pub forwarder: String,
    pub nonce: U128,
    pub deposit_id: U128,
    // pub exec_flag: bool,
    // pub exec_data: Vec<u8>,
    pub src_chain_id: Bytes32,
    pub dest_token: Bytes,
    pub dest_amount: U128,
    pub forwarder_router_address: String,
}

pub fn emit_event(event: Event) {
    match event {
        Event::FundsDepositedEventLog(ev) => emit(ev),
        Event::FundsPaidEventLog(ev) => emit(ev),
        Event::FundsDepositedWithMessageEventLog(ev) => emit(ev),
        Event::FundsPaidWithMessageEventLog(ev) => emit(ev),
    }
}

pub fn init_events() {
    let schemas = Schemas::new()
        .with::<FundsDepositedEventLog>()
        .with::<FundsPaidEventLog>()
        .with::<FundsDepositedWithMessageEventLog>()
        .with::<FundsPaidWithMessageEventLog>();
    casper_event_standard::init(schemas);
}
