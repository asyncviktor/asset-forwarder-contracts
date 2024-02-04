use cosmwasm_std::{
    Binary, DepsMut, Env, Reply, Event, Response, StdError, SubMsg, Coin,
};
use crate::error::ContractError;

use cw_utils::parse_reply_execute_data;
use crate::state::{
    DEPOSIT_NONCE, FORWARDER, FORWARDER_ROUTER_ADDRESS, CHAIN_ID, MESSAGE_HASH, CHANNEL_ID, DEPOSIT_ID, DEST_AMOUNT, DEST_TOKEN, SRC_CHAIN_ID, VOYAGER_MODULE_ACCOUNT, INCENTIVE, RECIPIENT,
};
use crate::execution::{PACKET_LIFETIME, TRANSFER_PORT, NATIVE_DENOM};
use router_wasm_bindings::ethabi::{encode, Token};
use asset_forwarder_package::asset_nitro::EventPacket;
use ibc_tracking::msg::MsgTransfer;

pub const HANDLER_DISPATCH_ID: u64 = 1;

pub fn handle_reply(deps: DepsMut, env: Env, reply: Reply) -> Result<Response, ContractError> {
    match (reply.id, reply.clone().result) {
        (HANDLER_DISPATCH_ID, _) => handle_msg_reply(deps, env, reply),
        _ => {
            let err = StdError::generic_err("invalid reply id or result");
            return Err(ContractError::Std(err));
        }
    }
}

pub fn handle_msg_reply(
    deps: DepsMut,
    env: Env,
    reply: Reply,
) -> Result<Response, ContractError> {
    let execute_response = parse_reply_execute_data(reply);

    let exec_data: Binary;
    let exec_status: bool;

    match execute_response {
        Ok(res) => {
            exec_data = res.data.unwrap_or(Binary(vec![]));
            exec_status = true;
        }
        Err(err) => {
            let err_str = format!("{:?}", err);
            exec_data = abi_encode_string(&err_str);
            exec_status = false;
        }
    }

    let forwarder_router_address = FORWARDER_ROUTER_ADDRESS.load(deps.storage)?;
    let forwarder = FORWARDER.load(deps.storage)?;
    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    let chain_id = CHAIN_ID.load(deps.storage)?;

    let message_hash = MESSAGE_HASH.load(deps.storage)?;

    let packet_msg = EventPacket::FundPaidEventPacket { 
        src_chain_id: chain_id.clone(), 
        src_timestamp: env.block.time.seconds(), 
        contract: env.contract.address.to_string(), 
        event_nonce: deposit_nonce, 
        block_height: env.block.height, 
        message_hash: Binary(message_hash.clone()), 
        forwarder: forwarder.clone(), 
        forwarder_router_address: forwarder_router_address.clone(), 
        exec_data: exec_data.clone(), 
        exec_status,
    };

    let memo = serde_json_wasm::to_string(&packet_msg)
        .map_err(|_e| ContractError::InvalidMemo {})?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;
    let incentive = INCENTIVE.load(deps.storage)?;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: NATIVE_DENOM.to_string(), amount: incentive}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(PACKET_LIFETIME).nanos()),
        memo,
    };

    let message_hash_hex_str: String = hex::encode(message_hash);
    let deposit_id = DEPOSIT_ID.load(deps.storage)?;
    let dest_token = DEST_TOKEN.load(deps.storage)?;
    let amount = DEST_AMOUNT.load(deps.storage)?;
    let src_chain_id = SRC_CHAIN_ID.load(deps.storage)?;
    let recipient = RECIPIENT.load(deps.storage)?;

    let event = Event::new("FundsPaidWithMessage")
        .add_attribute("exec_flag", exec_status.to_string())
        .add_attribute("exec_data", exec_data.to_string())
        .add_attribute("message_hash", message_hash_hex_str)
        .add_attribute("forwarder_router_address", forwarder_router_address)
        .add_attribute("forwarder", forwarder)
        .add_attribute("nonce", deposit_nonce.to_string())
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_chain_id", src_chain_id)
        .add_attribute("dest_token", dest_token)
        .add_attribute("dest_amount", amount)
        .add_attribute("recipient_address", recipient);

    Ok(Response::new().add_submessage(SubMsg::new(ibc_transfer))
        .add_event(event))
}


pub fn abi_encode_string(stri: &String) -> Binary {
    let stri_token = Token::String(stri.clone());
    let enc = encode(&vec![stri_token]);
    return Binary::from(enc);
}