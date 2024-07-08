use crate::error::ContractError;
use cosmwasm_std::{
    Binary, Coin, DepsMut, Env, Event, Reply, Response, StdError, SubMsg, SubMsgResponse,
    SubMsgResult,
};
use prost::Message;

use crate::execution::{PACKET_LIFETIME, TRANSFER_PORT, include_callback_inside_memo};
use crate::state::{
    load_ibc_transfer_reply_state, store_awaiting_ibc_transfer, store_ibc_transfer_reply_state,
    IbcTransferState, CHAIN_ID, CHANNEL_ID, DEPOSIT_NONCE, FORWARDER, FORWARDER_ROUTER_ADDRESS, MESSAGE_HASH,
    SRC_CHAIN_ID, VOYAGER_MODULE_ACCOUNT, PAID_INFO, PacketInfo, PACKET_STATUS, PacketStatus,
};
use asset_forwarder_package::asset_nitro::EventPacket;
use cw_utils::parse_reply_execute_data;
use enum_repr::EnumRepr;
use ibc_tracking::{
    msg::{MsgTransfer, MsgTransferResponse},
    IbcTrackingError,
};
use router_wasm_bindings::ethabi::{encode, Token};

#[EnumRepr(type = "u64")]
pub enum MsgReplyId {
    HandleMsg = 1,
    IbcTransfer = 2,
}

pub fn handle_reply(deps: DepsMut, env: Env, reply: Reply) -> Result<Response, ContractError> {
    match MsgReplyId::from_repr(reply.id) {
        Some(MsgReplyId::HandleMsg) => handle_msg_reply(deps, env, reply),
        Some(MsgReplyId::IbcTransfer) => handle_ibc_transfer_reply(deps, reply),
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
    let event_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(event_nonce + 1))?;

    let chain_id = CHAIN_ID.load(deps.storage)?;

    let message_hash = MESSAGE_HASH.load(deps.storage)?;

    let packet = EventPacket::FundPaidEventPacket {
        src_chain_id: chain_id.clone(),
        src_timestamp: env.block.time.seconds(),
        contract: env.contract.address.to_string(),
        event_nonce,
        block_height: env.block.height,
        message_hash: Binary(message_hash.clone()),
        forwarder: forwarder.clone(),
        forwarder_router_address: forwarder_router_address.clone(),
        exec_data: exec_data.clone(),
        exec_status,
    };

    // insert the ibc_callback field in the packet
    let memo = include_callback_inside_memo(&packet, &env, true)?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom {
            err: "channel_id not found".to_string(),
        })
    })?;
    
    let message_hash_hex_str: String = hex::encode(message_hash);
    let src_chain_id = SRC_CHAIN_ID.load(deps.storage)?;
    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;
    let paid_info = PAID_INFO.load(deps.storage, &message_hash_hex_str)?;
    let incentive = paid_info.incentive;
    let denom = paid_info.denom;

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
    PAID_INFO.remove(deps.storage, &message_hash_hex_str);

    store_ibc_transfer_reply_state(
        deps.storage,
        &IbcTransferState {
            packet,
            channel: channel_id,
            denom,
            amount: incentive,
            local_fallback_address: forwarder.clone(),
            is_event_packet: true,
        },
    )?;

    PACKET_STATUS.save(deps.storage, event_nonce, &PacketInfo{
        status: PacketStatus::Pending,
        channel: None,
        sequence: None,
    })?;

    let event = Event::new("FundsPaidWithMessage")
        .add_attribute("exec_flag", exec_status.to_string())
        .add_attribute("exec_data", exec_data.to_string())
        .add_attribute("message_hash", message_hash_hex_str.to_string())
        .add_attribute("forwarder_router_address", forwarder_router_address)
        .add_attribute("forwarder", forwarder)
        .add_attribute("nonce", event_nonce.to_string())
        .add_attribute("deposit_id", paid_info.deposit_id.to_string())
        .add_attribute("src_chain_id", src_chain_id)
        .add_attribute("dest_token", paid_info.dest_token)
        .add_attribute("dest_amount", paid_info.dest_amount)
        .add_attribute("recipient_address", paid_info.recipient);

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
