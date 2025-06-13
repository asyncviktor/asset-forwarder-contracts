extern crate alloc;
use crate::{
    constants,
    types::{bytes32_type, bytes_type},
};
use alloc::{boxed::Box, string::String, vec, vec::Vec};
use casper_types::{
    CLType, EntryPoint, EntryPointAccess, EntryPointPayment, EntryPointType, EntryPoints, Parameter,
};

pub fn init() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::init::ENTRYPOINT),
        Vec::new(),
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Called,
        casper_types::EntryPointPayment::Caller,
    )
}

pub fn set_dest_details() -> EntryPoint {
    EntryPoint::new(
        String::from("set_dest_details"),
        vec![
            Parameter::new("dest_chain_id", CLType::List(Box::new(CLType::String))),
            Parameter::new("domain_ids", CLType::List(Box::new(CLType::U128))),
            Parameter::new("fees", CLType::List(Box::new(CLType::U256))),
            Parameter::new("is_set", CLType::List(Box::new(CLType::Bool))),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Called,
        EntryPointPayment::Caller,
    )
}

pub fn i_deposit() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_DEPOSIT_ENTRYPOINT),
        vec![
            Parameter::new("partner_id", CLType::U128),
            Parameter::new("src_token", CLType::Key),
            Parameter::new("amount", CLType::U512),
            Parameter::new("refund_recipient", CLType::Key),
            Parameter::new("dest_chain_id", CLType::String),
            Parameter::new("dest_token", CLType::Key),
            Parameter::new("dest_amount", CLType::U128),
            Parameter::new("recipient", CLType::Key),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Called,
        casper_types::EntryPointPayment::Caller,
    )
}

pub fn i_deposit_with_message() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_DEPOSIT_WITH_MESSAGE_ENTRYPOINT),
        vec![
            Parameter::new("partner_id", CLType::U128),
            Parameter::new("src_token", CLType::Key),
            Parameter::new("amount", CLType::U512),
            Parameter::new("refund_recipient", CLType::Key),
            Parameter::new("dest_chain_id", CLType::String),
            Parameter::new("dest_token", CLType::Key),
            Parameter::new("dest_amount", CLType::U128),
            Parameter::new("recipient", CLType::Key),
            Parameter::new("message", bytes_type()),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Called,
        casper_types::EntryPointPayment::Caller,
    )
}

pub fn i_relay() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_RELAY_ENTRYPOINT),
        vec![
            Parameter::new("amount", CLType::U128),
            Parameter::new("src_chain_id", bytes32_type()),
            Parameter::new("deposit_id", CLType::U128),
            Parameter::new("dest_token", CLType::Key),
            Parameter::new("recipient", CLType::String),
            Parameter::new("forwarder_router_address", CLType::String),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Called,
        casper_types::EntryPointPayment::Caller,
    )
}

pub fn i_relay_with_message() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_RELAY_WITH_MESSAGE_ENTRYPOINT),
        vec![
            Parameter::new("amount", CLType::U128),
            Parameter::new("src_chain_id", bytes32_type()),
            Parameter::new("deposit_id", CLType::U128),
            Parameter::new("dest_token", CLType::Key),
            Parameter::new("recipient", CLType::String),
            Parameter::new("message", bytes_type()),
            Parameter::new("forwarder_router_address", CLType::String),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Called,
        casper_types::EntryPointPayment::Caller,
    )
}

pub fn i_receive() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_RECEIVE_ENTRYPOINT),
        vec![
            Parameter::new("request_sender", CLType::String),
            Parameter::new("packet", bytes_type()),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Called,
        casper_types::EntryPointPayment::Caller,
    )
}

pub fn get_execute_record() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::GET_EXECUTE_RECORD_ENTRYPOINT),
        vec![Parameter::new("message", bytes_type())],
        CLType::Bool,
        EntryPointAccess::Public,
        EntryPointType::Called,
        casper_types::EntryPointPayment::Caller,
    )
}

pub fn withdraw() -> EntryPoint {
    EntryPoint::new(
        String::from("withdraw_funds"),
        vec![
            Parameter::new("token", CLType::Key),
            Parameter::new("amount", CLType::U256),
            Parameter::new("recipient", CLType::Key),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Called,
        casper_types::EntryPointPayment::Caller,
    )
}

pub fn entry_points() -> EntryPoints {
    let mut entry_points = EntryPoints::new();
    entry_points.add_entry_point(init());
    entry_points.add_entry_point(get_execute_record());
    entry_points.add_entry_point(set_dest_details());
    entry_points.add_entry_point(i_deposit());
    entry_points.add_entry_point(i_deposit_with_message());
    entry_points.add_entry_point(i_relay());
    entry_points.add_entry_point(i_relay_with_message());
    entry_points.add_entry_point(i_receive());
    entry_points.add_entry_point(withdraw());
    entry_points
}
