extern crate alloc;
use crate::{
    constants,
    types::{bytes20_type, bytes32_type, bytes_type},
};
use alloc::{boxed::Box, string::String, vec, vec::Vec};
use casper_types::{CLType, EntryPoint, EntryPointAccess, EntryPointType, EntryPoints, Parameter};

pub fn init() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::init::ENTRYPOINT),
        Vec::new(),
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Contract,
    )
}

pub fn i_deposit() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_DEPOSIT_ENTRYPOINT),
        vec![
            Parameter::new("partner_id", CLType::U128),
            Parameter::new("amount", CLType::U512),
            Parameter::new("refund_recipient", CLType::String),
            Parameter::new("dest_chain_id_bytes", bytes_type()),
            Parameter::new("dest_token", bytes_type()),
            Parameter::new("dest_amount", CLType::U128),
            Parameter::new("recipient", bytes_type()),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Contract,
    )
}

pub fn i_deposit_with_message() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_DEPOSIT_WITH_MESSAGE_ENTRYPOINT),
        vec![
            Parameter::new("partner_id", CLType::U128),
            Parameter::new("src_token", CLType::String),
            Parameter::new("amount", CLType::U512),
            Parameter::new("refund_recipient", CLType::String),
            Parameter::new("dest_chain_id_bytes", bytes_type()),
            Parameter::new("dest_token", bytes_type()),
            Parameter::new("dest_amount", CLType::U128),
            Parameter::new("recipient", bytes_type()),
            Parameter::new("message", bytes_type()),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Contract,
    )
}

pub fn i_relay() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_RELAY_ENTRYPOINT),
        vec![
            Parameter::new("amount", CLType::U128),
            Parameter::new("src_chain_id", bytes32_type()),
            Parameter::new("deposit_id", CLType::U128),
            Parameter::new("dest_token", CLType::String),
            Parameter::new("recipient", bytes_type()),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Contract,
    )
}

pub fn i_relay_with_message() -> EntryPoint {
    EntryPoint::new(
        String::from(constants::I_RELAY_WITH_MESSAGE_ENTRYPOINT),
        vec![
            Parameter::new("amount", CLType::U128),
            Parameter::new("src_chain_id", bytes32_type()),
            Parameter::new("deposit_id", CLType::U128),
            Parameter::new("dest_token", CLType::String),
            Parameter::new("recipient", bytes_type()),
            Parameter::new("message", bytes_type()),
        ],
        CLType::Unit,
        EntryPointAccess::Public,
        EntryPointType::Contract,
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
        EntryPointType::Contract,
    )
}

pub fn entry_points() -> EntryPoints {
    let mut entry_points = EntryPoints::new();
    entry_points.add_entry_point(init());
    entry_points.add_entry_point(i_deposit());
    entry_points.add_entry_point(i_deposit_with_message());
    entry_points.add_entry_point(i_relay());
    entry_points.add_entry_point(i_relay_with_message());
    entry_points.add_entry_point(i_receive());
    entry_points
}
