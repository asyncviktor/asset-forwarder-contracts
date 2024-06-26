use crate::error::ContractError;
use cosmwasm_std::{
    Binary, Coin, DepsMut, Env, Event, Reply, Response, StdError, SubMsg, SubMsgResponse,
    SubMsgResult,
};
use prost::Message;

use crate::execution::{PACKET_LIFETIME, TRANSFER_PORT};
use crate::state::{
    load_ibc_transfer_reply_state, store_awaiting_ibc_transfer, store_ibc_transfer_reply_state,
    IbcTransferState, CHAIN_ID, CHANNEL_ID, DENOM, DEPOSIT_ID, DEPOSIT_NONCE, DEST_AMOUNT,
    DEST_TOKEN, FORWARDER, FORWARDER_ROUTER_ADDRESS, INCENTIVE, MESSAGE_HASH, RECIPIENT,
    SRC_CHAIN_ID, VOYAGER_MODULE_ACCOUNT,
};
use asset_forwarder_package::asset_nitro::EventPacket;
use cw_utils::parse_reply_execute_data;
use enum_repr::EnumRepr;
use ibc_tracking::{
    msg::{MsgTransfer, MsgTransferResponse},
    util::insert_callback_key,
    IbcTrackingError,
};
use router_wasm_bindings::ethabi::{encode, Token};
use serde_cw_value::Value;

#[EnumRepr(type = "u64")]
pub enum MsgReplyId {
    HandleMsg = 1,
    IbcTransfer = 2,
    IbcTokenTransfer = 3,
}

pub fn handle_reply(deps: DepsMut, env: Env, reply: Reply) -> Result<Response, ContractError> {
    match MsgReplyId::from_repr(reply.id) {
        Some(MsgReplyId::HandleMsg) => handle_msg_reply(deps, env, reply),
        Some(MsgReplyId::IbcTransfer) => handle_ibc_transfer_reply(deps, reply),
        Some(MsgReplyId::IbcTokenTransfer) => handle_ibc_token_transfer_reply(deps, reply),
        _ => {
            let err = StdError::generic_err("invalid reply id or result");
            return Err(ContractError::Std(err));
        }
    }
}

pub fn handle_msg_reply(deps: DepsMut, env: Env, reply: Reply) -> Result<Response, ContractError> {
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
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;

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

    // insert the ibc_callback field in the packet
    let curr_memo =
        serde_json_wasm::to_string(&packet_msg).map_err(|_e| ContractError::InvalidMemo {})?;
    let temp: Value = serde_json_wasm::from_str(curr_memo.as_str()).unwrap();

    let memo_val = insert_callback_key(temp, &env);
    let memo = serde_json_wasm::to_string(&memo_val).map_err(|_e| ContractError::InvalidMemo {})?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom {
            err: "channel_id not found".to_string(),
        })
    })?;

    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;
    let incentive = INCENTIVE.load(deps.storage)?;
    let denom = DENOM.load(deps.storage)?;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(
            Coin {
                denom: denom.clone(),
                amount: incentive,
            }
            .into(),
        ),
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

    store_ibc_transfer_reply_state(
        deps.storage,
        &IbcTransferState {
            packet: Some(packet_msg),
            channel: channel_id,
            denom,
            amount: incentive,
            local_fallback_address: "".to_string(),
        },
    )?;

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

    Ok(Response::new()
        .add_submessage(SubMsg::reply_on_success(
            ibc_transfer,
            MsgReplyId::IbcTransfer.repr(),
        ))
        .add_event(event))
}

pub fn abi_encode_string(stri: &String) -> Binary {
    let stri_token = Token::String(stri.clone());
    let enc = encode(&vec![stri_token]);
    return Binary::from(enc);
}

pub fn handle_ibc_transfer_reply(deps: DepsMut, reply: Reply) -> Result<Response, ContractError> {
    let SubMsgResult::Ok(SubMsgResponse { data: Some(b), .. }) = reply.result else {
        return Err(ContractError::Custom { err: "ibc transfer reply failed".to_string() })
    };

    let ibc_transfer_response =
        MsgTransferResponse::decode(&b[..]).map_err(|_e| IbcTrackingError::FailedIBCTransfer {
            msg: format!("Failed to decode ibc transfer response: {b}"),
        })?;

    let ibc_transfer_info = load_ibc_transfer_reply_state(deps.storage)?;
    store_awaiting_ibc_transfer(
        deps.storage,
        ibc_transfer_response.sequence,
        &ibc_transfer_info,
    )?;

    Ok(Response::new().add_event(
        Event::new("IBC transferred")
            .add_attribute("channel", ibc_transfer_info.channel)
            .add_attribute("sequence", ibc_transfer_response.sequence.to_string()),
    ))
}

pub fn handle_ibc_token_transfer_reply(
    deps: DepsMut,
    reply: Reply,
) -> Result<Response, ContractError> {
    let SubMsgResult::Ok(SubMsgResponse { data: Some(b), .. }) = reply.result else {
        return Err(ContractError::Custom { err: "ibc transfer reply failed".to_string() })
    };

    let ibc_transfer_response =
        MsgTransferResponse::decode(&b[..]).map_err(|_e| IbcTrackingError::FailedIBCTransfer {
            msg: format!("Failed to decode ibc transfer response: {b}"),
        })?;

    let ibc_transfer_info = load_ibc_transfer_reply_state(deps.storage)?;
    store_awaiting_ibc_transfer(
        deps.storage,
        ibc_transfer_response.sequence,
        &ibc_transfer_info,
    )?;

    Ok(Response::new().add_event(
        Event::new("IBC token transferred")
            .add_attribute("channel", ibc_transfer_info.channel)
            .add_attribute("sequence", ibc_transfer_response.sequence.to_string()),
    ))
}
