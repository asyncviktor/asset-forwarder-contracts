use std::vec;
use std::str;
use std::collections::BTreeMap;

use access_control::modifiers::has_resource_setter_role_modifier;
use cosmwasm_std::{
    DepsMut, Env, Event, MessageInfo, Response, Uint128, WasmMsg, Binary, BankMsg, wasm_execute, SubMsg, Coin,
};
use crate::error::ContractError;

use crate::modifiers::is_community_paused_enabled_modifier;
use crate::modifiers::{
    is_chain_unpaused_modifier, is_chain_paused_modifier,   
};

use crate::reply::MsgReplyId;
use crate::state::IS_COMMUNITY_PAUSED_ENABLED;
use crate::state::{
    EXECUTE_RECORD, GATEWAY_CONTRACT, ROUTER_MIDDLEWARE_BASE, CHAIN_ID, DEPOSIT_NONCE, IBC_RELAYER_INCENTIVE,
    CHANNEL_ID, FORWARDER, FORWARDER_ROUTER_ADDRESS, MESSAGE_HASH, IS_PAUSED, SRC_CHAIN_ID,
    VOYAGER_MODULE_ACCOUNT, PAUSE_STAKE_AMOUNT_MIN, PAUSE_STAKE_AMOUNT_MAX, TOTAL_STAKE_AMOUNT, TOKEN_TRANSFER_CHANNELS,
    IbcTransferState, store_ibc_transfer_reply_state, load_and_remove_awaiting_ibc_transfer, PAID_INFO, PaidInfo,
    PACKET_STATUS, PacketInfo, PacketStatus,
};

use crate::helper::{is_ibc, is_native};

use router_wasm_bindings::ethabi::{decode, encode, ParamType, Token, ethereum_types::U256};
use router_wasm_bindings::utils::convert_address_from_string_to_bytes;
use router_wasm_bindings::types::ChainType;
use router_wasm_bindings::Bytes;

use cw20::Cw20ExecuteMsg;
use hex;
use sha3::{Digest, Keccak256};

use access_control::contract::ac_execute;
use access_control::modifiers::{
    has_default_admin_role_modifier, has_pauser_role_modifier,
};
use asset_forwarder_package::access_control::AccessControlExecuteMsg;
use asset_forwarder_package::asset_nitro::{
    ExecuteMsg, EventPacket, HandlerExecMsg,
};
use ibc_tracking::{
    msg::MsgTransfer,
    util::insert_callback_key,
};
use serde_cw_value::Value;
use cw_utils::one_coin;

pub const PACKET_LIFETIME: u64 = 60 * 20;
pub const MAX_TRANSFER_SIZE: u128 = 2 << 119;
pub const NATIVE_DENOM: &str = "uosmo";
pub const TRANSFER_PORT: &str = "transfer";
pub const DEFAULT_INCENTIVE: u128 = 10;

pub fn handle_exec_msg(
    deps: DepsMut,
    env: Env,
    info: MessageInfo,
    msg: ExecuteMsg,
) -> Result<Response, ContractError> {
	match msg {
		ExecuteMsg::IDeposit {
			partner_id,
			dest_chain_id,
			recipient,
			amount,
            dest_amount,
            src_token,
            dest_token,
            depositor,
            max_relayer_fee,
		} => deposit_funds(
			deps,
			&env,
			&info,
			partner_id,
			dest_chain_id,
			recipient,
			amount,
            dest_amount,
            src_token,
            dest_token,
            depositor,
            max_relayer_fee,
		),
        ExecuteMsg::IDepositMessage {
			partner_id,
			dest_chain_id,
			recipient,
			amount,
            dest_amount,
            src_token,
            dest_token,
            message,
            depositor,
            max_relayer_fee,
		} => deposit_funds_with_message(
			deps,
			&env,
			&info,
			partner_id,
			dest_chain_id,
			recipient,
			amount,
            dest_amount,
            src_token,
            dest_token,
            message,
            depositor,
            max_relayer_fee,
		),
        ExecuteMsg::IRelay { 
            dest_token,
            amount,
            src_chain_id,
            deposit_id,
            recipient,
            forwarder_router_address,
            max_relayer_fee,
        } => relay(
            deps,
            &env,
            &info,
            dest_token,
            amount,
            src_chain_id,
            deposit_id,
            recipient,
            forwarder_router_address,
            max_relayer_fee,
        ),
        ExecuteMsg::IRelayMessage { 
            dest_token,
            amount,
            src_chain_id,
            deposit_id,
            recipient,
            message,
            forwarder_router_address,
            max_relayer_fee,
        } => relay_with_message(
            deps,
            &env,
            &info,
            dest_token,
            amount,
            src_chain_id,
            deposit_id,
            recipient,
            message,
            forwarder_router_address,
            max_relayer_fee,
        ),
        ExecuteMsg::IReceive {
            src_chain_id: _,
            request_sender, 
            packet ,
        } => receive(
            deps,
            &env,
            &info,
            request_sender,
            packet,
        ),
        ExecuteMsg::IDepositInfoUpdate { 
            src_token, 
            fee_amount, 
            deposit_id,
            depositor,
            initiate_withdrawal ,
            max_relayer_fee,
        } => deposit_info_update(
            deps,
            &env,
            &info,
            src_token,
            fee_amount,
            deposit_id,
            depositor,
            initiate_withdrawal,
            max_relayer_fee,
        ),
        ExecuteMsg::UpdateChannelId { 
            channel_id ,
        } => update_channel_id(
            deps,
            env,
            info,
            channel_id,
        ),
        ExecuteMsg::WithdrawStakeAmount { } => withdraw_stake_amount(deps, env, info),
        ExecuteMsg::SendPendingEvent { 
            nonce,
        } => send_pending_event(deps, env, info, nonce),
        ExecuteMsg::Pause { } => pause_chain(deps, env, info),
        ExecuteMsg::Unpause { } => unpause_chain(deps, env, info),
        ExecuteMsg::ToggleCommunityPause {} => toggle_community_pause(deps, env, info),
        ExecuteMsg::AccessControl(ac_msg) => access_manage(deps, info.sender.to_string(), ac_msg),
        ExecuteMsg::UpdateRelayerIncentive { denom, amount } => update_relayer_incentive(deps, env, info, denom, amount),
        ExecuteMsg::UpdateMiddleware { router_middleware_contract } => update_middleware_contract(deps, env, info, router_middleware_contract),
        ExecuteMsg::UpdatePauseStakeAmountConfig {
            pause_stake_amount_min,
            pause_stake_amount_max,
        } => update_pause_stake_amount_config(deps, env, info, pause_stake_amount_min, pause_stake_amount_max),
        ExecuteMsg::UpdateChannel { 
            prefix,
            channel,
        } => update_channel(deps, &env, &info, prefix, channel),
	}
}

pub fn access_manage(
    deps: DepsMut,
    sender: String,
    ac_msg: AccessControlExecuteMsg,
) -> Result<Response, ContractError> {

    let result = ac_execute(deps, sender, ac_msg);
    match result {
        Err(err) => return Err(ContractError::Std(err)),
        Ok(res) => Ok(res)
    }
}

pub fn deposit_funds(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    partner_id: u128,
    dest_chain_id: String,
    recipient: String,
    amount: Uint128,
    dest_amount: Uint128,
    src_token: String,
    dest_token: String,
    depositor: Option<String>,
    max_relayer_fee: Option<Uint128>,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    let depositor_addr = match depositor {
        Some(addr) => {
            deps.api.addr_validate(&addr)?;
            addr
        },
        _ => info.sender.to_string()
    };

    let mut msgs: Vec<SubMsg> = Vec::new();
    let fund = one_coin(info).unwrap();

    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom.as_str()).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    let mut incentive = fund.amount;

    if is_native(&src_token) || is_ibc(&src_token) {
        if fund.denom != src_token {
            return Err(ContractError::Custom { err: format!("mismatch between denominations")});
        }

        if fund.amount < amount + relayer_incentive {
            return Err(ContractError::Custom { err: format!("Funds mismatch src_token: {:?}, transfer_amount: {:?}, required_amount: {:?}", src_token, fund.amount, amount + relayer_incentive)});
        }

        incentive -= amount;
    } else {
        if fund.amount < relayer_incentive {
            return Err(ContractError::Custom { err: format!("Funds mismatch. transfer_amount: {:?}, required_amount: {:?}", fund.amount, relayer_incentive)});
        }

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: env.contract.address.to_string(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
        msgs.push(SubMsg::new(msg));
    }

    // send an event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_id = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_id + 1))?;

    let dest_chain_type;

    if dest_token.starts_with("0x") || dest_token.starts_with("0X") {
        dest_chain_type = ChainType::ChainTypeEvm
    } else {
        dest_chain_type = ChainType::ChainTypeNone
    }
    
    let dest_token_addr: Binary = convert_address_from_string_to_bytes(dest_token.clone(), dest_chain_type.get_chain_code())?.into();
    let recipient_addr: Binary = convert_address_from_string_to_bytes(recipient.clone(), dest_chain_type.get_chain_code())?.into();

    // create fund deposit event packet
    let packet = EventPacket::FundDepositEventPacket {
        src_chain_id,
        src_timestamp: env.block.time.seconds(),
        contract: env.contract.address.to_string(),
        deposit_id,
        block_height: env.block.height,
        dest_chain_id: dest_chain_id.clone(),
        amount: amount.to_string(),
        dest_amount: dest_amount.to_string(),
        src_token: src_token.clone(),
        recipient: recipient_addr,
        depositor: depositor_addr.clone(),
        partner_id: partner_id.try_into().unwrap(),
        message: Binary(vec![]),
        deposit_with_message: false,
        dest_token: dest_token_addr,
    };

    // insert the ibc_callback field in the packet
    let memo = include_callback_inside_memo(&packet, &env, true)?;

    // load channel_id and send a packet via that channel
    let channel_id = CHANNEL_ID.load(deps.storage)?;
    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.denom.clone(), amount: incentive}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(PACKET_LIFETIME).nanos()),
        memo,
    };

    msgs.push(SubMsg::reply_on_success(ibc_transfer, MsgReplyId::IbcTransfer.repr()));

    store_ibc_transfer_reply_state(
        deps.storage,
        &IbcTransferState {
            packet,
            channel: channel_id,
            denom: fund.denom,
            amount: incentive,
            local_fallback_address: depositor_addr.clone(),
            is_event_packet: true,
        },
    )?;

    PACKET_STATUS.save(deps.storage, deposit_id, &PacketInfo{
        status: PacketStatus::Pending,
        channel: None,
        sequence: None,
    })?;

    let event = Event::new("FundsDeposited")
        .add_attribute("partner_id", partner_id.to_string())
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("depositor", depositor_addr)
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_token", src_token.clone())
        .add_attribute("amount", amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id)
        .add_attribute("dest_token", dest_token.to_string());

    let res = Response::new().add_submessages(msgs)
        .add_event(event);

	Ok(res)
}

pub fn deposit_funds_with_message(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    partner_id: u128,
    dest_chain_id: String,
    recipient: String,
    amount: Uint128,
    dest_amount: Uint128,
    src_token: String,
    dest_token: String,
    message: Binary,
    depositor: Option<String>,
    max_relayer_fee: Option<Uint128>,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    let depositor_addr = match depositor {
        Some(addr) => {
            deps.api.addr_validate(&addr)?;
            addr
        },
        _ => info.sender.to_string()
    };

    let mut msgs: Vec<SubMsg> = Vec::new();

    let fund = one_coin(info).unwrap();
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom.as_str()).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    let mut incentive = fund.amount;

    if is_native(&src_token) || is_ibc(&src_token) {
        if fund.denom != src_token {
            return Err(ContractError::Custom { err: format!("mismatch between denominations")});
        }

        if fund.amount < amount + relayer_incentive {
            return Err(ContractError::Custom { err: format!("Funds mismatch src_token: {:?}, transfer_amount: {:?}, required_amount: {:?}", src_token, fund.amount, amount + relayer_incentive)});
        }

        incentive -= amount;
    } else {
        if fund.amount < relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: env.contract.address.to_string(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
        
        msgs.push(SubMsg::new(msg));
    }

    // send an event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_id = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_id + 1))?;

    let dest_chain_type;

    if dest_token.starts_with("0x") || dest_token.starts_with("0X") {
        dest_chain_type = ChainType::ChainTypeEvm
    } else {
        dest_chain_type = ChainType::ChainTypeNone
    }
    
    let dest_token_addr: Binary = convert_address_from_string_to_bytes(dest_token.clone(), dest_chain_type.get_chain_code())?.into();
    let recipient_addr: Binary = convert_address_from_string_to_bytes(recipient.clone(), dest_chain_type.get_chain_code())?.into();

    // create packet to send via IBC channel
    let packet = EventPacket::FundDepositEventPacket {
        src_chain_id,
        src_timestamp: env.block.time.seconds(),
        contract: env.contract.address.to_string(),
        deposit_id,
        block_height: env.block.height,
        dest_chain_id: dest_chain_id.clone(),
        amount: amount.to_string(),
        dest_amount: dest_amount.to_string(),
        src_token: src_token.clone(),
        recipient: recipient_addr,
        depositor: depositor_addr.clone(),
        partner_id: partner_id.try_into().unwrap(),
        message: message.clone(),
        deposit_with_message: true,
        dest_token: dest_token_addr,
    };

    // insert the ibc_callback field in the packet
    let memo = include_callback_inside_memo(&packet, &env, true)?;

    // load channel_id and send a packet via that channel
    let channel_id = CHANNEL_ID.load(deps.storage)?;
    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.denom.clone(), amount: incentive}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(PACKET_LIFETIME).nanos()),
        memo,
    };

    msgs.push(SubMsg::reply_on_success(ibc_transfer, MsgReplyId::IbcTransfer.repr()));

    store_ibc_transfer_reply_state(
        deps.storage,
        &IbcTransferState {
            packet,
            channel: channel_id,
            denom: fund.denom,
            amount: incentive,
            local_fallback_address: depositor_addr.clone(),
            is_event_packet: true,
        },
    )?;

    PACKET_STATUS.save(deps.storage, deposit_id, &PacketInfo{
        status: PacketStatus::Pending,
        channel: None,
        sequence: None,
    })?;

    let event = Event::new("FundsDepositedWithMessage")
        .add_attribute("partner_id", partner_id.to_string())
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("depositor", depositor_addr)
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_token", src_token)
        .add_attribute("amount", amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id)
        .add_attribute("dest_token", dest_token)
        .add_attribute("message", message.to_base64());
    
    let res = Response::new().add_submessages(msgs)
        .add_event(event);

	Ok(res)
}

pub fn relay(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    dest_token: String,
    amount: Uint128,
    src_chain_id: String,
    deposit_id: Uint128,
    recipient: String,
    forwarder_router_address: String,
    max_relayer_fee: Option<Uint128>,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    // calculate the hash value of the message
    let amount_token = Token::Uint(U256::from(amount.u128()));
    
    let src_chain_id_bytes = hex::decode(src_chain_id.clone()).unwrap();
    let src_chain_id_token = Token::FixedBytes(src_chain_id_bytes);

    let deposit_id_token = Token::Uint(U256::from(deposit_id.u128()));
    let dest_token_token = Token::String(dest_token.clone());
    let recipient_token = Token::String( recipient.clone());
    let contract_token = Token::String(env.contract.address.to_string());

    let tokens: Vec<Token> = vec![
        amount_token,
        src_chain_id_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        contract_token,
    ];
    let encoded: Bytes = encode(&tokens);

    let hash = Keccak256::digest(encoded);
    let message_hash: Bytes = hash.to_vec();
    let message_hash_hex_str: String = hex::encode(message_hash.clone());

    // Check is message is already executed
    let executed = EXECUTE_RECORD.may_load(deps.storage, &message_hash_hex_str)?;
    if executed == Some(true) {
        return Err(ContractError::Custom { err: "this message has already been executed".to_string() })
    }

    EXECUTE_RECORD.save(deps.storage, &message_hash_hex_str, &true)?;

    // pay the funds
    let mut msgs: Vec<SubMsg> = Vec::new();
    let fund = one_coin(info).unwrap();
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom.as_str()).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    /* =======================  preparation of fund paid event packet ================= */
    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;

    let chain_id = CHAIN_ID.load(deps.storage)?;

    let packet = EventPacket::FundPaidEventPacket { 
        src_chain_id: chain_id.to_string(), 
        src_timestamp: env.block.time.seconds(), 
        contract: env.contract.address.to_string(),
        event_nonce: deposit_nonce,
        block_height: env.block.height,
        message_hash: Binary(message_hash),
        forwarder: info.sender.to_string(), 
        forwarder_router_address: forwarder_router_address.clone(), 
        exec_data: Binary(vec![]), 
        exec_status: true,
    };

    let (prefix, _, _) = bech32::decode(recipient.as_str()).unwrap();
    let mut incentive = fund.amount;

    // when prefix is `osmo`, we execute transfers inside osmosis chain
    if prefix == "osmo".to_string() {
        // insert the ibc_callback field in the packet
        let memo = include_callback_inside_memo(&packet, &env, true)?;

        if is_native(&dest_token) || is_ibc(&dest_token) {
            if fund.denom != dest_token {
                return Err(ContractError::Custom { err: format!("mismatch between denominations")});
            }
    
            if fund.amount < amount + relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient funds".to_string() });
            }
    
            incentive -= amount;
    
            let bank_msg = BankMsg::Send { 
                to_address: recipient.clone(), 
                amount: vec![Coin{ denom: fund.denom.clone(), amount}],
            };
    
            msgs.push(SubMsg::new(bank_msg));
        } else {
            if fund.amount < relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient funds".to_string() });
            }
    
            let token_addr = deps.api.addr_validate(dest_token.as_str())?;
    
            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: recipient.clone(),
                amount,
            };
    
            let msg: WasmMsg = wasm_execute(token_addr.to_string(), &transfer_msg, vec![])?;
    
            msgs.push(SubMsg::new(msg));
        }

        let channel_id = CHANNEL_ID.load(deps.storage)?;
        let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

        // send fundPaidEvent packet to router chain
        let ibc_transfer = MsgTransfer {
            source_port: TRANSFER_PORT.to_owned(),
            source_channel: channel_id.clone(),
            token: Some(Coin { denom: fund.clone().denom, amount: incentive}.into()),
            sender: env.contract.address.to_string(),
            receiver,
            timeout_height: None,
            timeout_timestamp: Some(env.block.time.plus_seconds(PACKET_LIFETIME).nanos()),
            memo,
        };
    
        msgs.push(SubMsg::reply_on_success(ibc_transfer, MsgReplyId::IbcTransfer.repr()));
        
        store_ibc_transfer_reply_state(
            deps.storage,
            &IbcTransferState {
                packet,
                channel: channel_id,
                denom: fund.denom,
                amount: incentive,
                local_fallback_address: info.sender.to_string(),
                is_event_packet: true,
            },
        )?;

        PACKET_STATUS.save(deps.storage, deposit_nonce, &PacketInfo{
            status: PacketStatus::Pending,
            channel: None,
            sequence: None,
        })?;

        let event = Event::new("FundsPaid")
            .add_attribute("message_hash", message_hash_hex_str)
            .add_attribute("forwarder_router_address", forwarder_router_address)
            .add_attribute("forwarder", info.sender.to_string())
            .add_attribute("nonce", deposit_nonce.to_string())
            .add_attribute("deposit_id", deposit_id.to_string())
            .add_attribute("src_chain_id", src_chain_id)
            .add_attribute("dest_token", dest_token)      
            .add_attribute("dest_amount", amount)
            .add_attribute("recipient_address", recipient);

        Ok(Response::new().add_submessages(msgs)
            .add_event(event))
    } else {
        let token_transfer_channel = TOKEN_TRANSFER_CHANNELS.load(deps.storage, &prefix)?;
        if fund.denom != dest_token {
            return Err(ContractError::Custom { err: format!("mismatch between denominations")});
        }

        if fund.amount < amount + relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        incentive -= amount;
        
        let memo = include_callback_inside_memo(&packet, &env, false)?;

        let ibc_transfer = MsgTransfer {
            source_port: TRANSFER_PORT.to_owned(),
            source_channel: token_transfer_channel.clone(),
            token: Some(Coin{ denom: fund.denom.clone(), amount}.into()),
            sender: env.contract.address.to_string(),
            receiver: recipient.clone(),
            timeout_height: None,
            timeout_timestamp: Some(env.block.time.plus_seconds(PACKET_LIFETIME).nanos()),
            memo,
        };
        
        msgs.push(SubMsg::reply_on_success(ibc_transfer, MsgReplyId::IbcTransfer.repr()));

        store_ibc_transfer_reply_state(
            deps.storage,
            &IbcTransferState {
                local_fallback_address: info.sender.to_string(),
                channel: token_transfer_channel,
                denom: fund.denom.clone(),
                amount,
                packet,
                is_event_packet: false,
            },
        )?;

        let paid_info = PaidInfo{
            dest_token,
            dest_amount: amount.to_string(),
            denom: fund.denom,
            deposit_id,
            recipient,
            incentive,
        };
        PAID_INFO.save(deps.storage, &message_hash_hex_str, &paid_info)?;

        Ok(Response::new().add_submessages(msgs))
    }
   
}

pub fn relay_with_message(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    dest_token: String,
    amount: Uint128,
    src_chain_id: String,
    deposit_id: Uint128,
    recipient: String,
    message: Binary,
    forwarder_router_address: String,
    max_relayer_fee: Option<Uint128>,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }
    
    // calculate the hash value of the message
    let amount_token = Token::Uint(U256::from(amount.u128()));
    
    let src_chain_id_bytes = hex::decode(src_chain_id.clone()).unwrap();
    let src_chain_id_token = Token::FixedBytes(src_chain_id_bytes);

    let deposit_id_token = Token::Uint(U256::from(deposit_id.u128()));
    let dest_token_token = Token::String(dest_token.clone());
    let recipient_token = Token::String(recipient.clone());
    let contract_token = Token::String(env.contract.address.to_string());
    let message_token = Token::Bytes(message.clone().0);

    let tokens: Vec<Token> = vec![
        amount_token,
        src_chain_id_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        contract_token,
        message_token
    ];
    let encoded: Bytes = encode(&tokens);

    let hash = Keccak256::digest(encoded);
    let message_hash: Bytes = hash.to_vec();
    let message_hash_hex_str: String = hex::encode(message_hash.clone());

    // Check is message is already executed
    let executed = EXECUTE_RECORD.may_load(deps.storage, &message_hash_hex_str)?;
    if executed == Some(true) {
        return Err(ContractError::Custom { err: "this message has already been executed".to_string() })
    }
    EXECUTE_RECORD.save(deps.storage, &message_hash_hex_str, &true)?;

    // pay the funds
    let mut msgs: Vec<SubMsg> = vec![];
    let fund = one_coin(info).unwrap();
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom.as_str()).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    let mut incentive = fund.amount;

    FORWARDER.save(deps.storage, &info.sender.to_string())?; 
    FORWARDER_ROUTER_ADDRESS.save(deps.storage, &forwarder_router_address)?;
    MESSAGE_HASH.save(deps.storage, &message_hash)?;
    SRC_CHAIN_ID.save(deps.storage, &src_chain_id)?;

    if is_native(&dest_token) || is_ibc(&dest_token) {
        if fund.denom != dest_token {
            return Err(ContractError::Custom { err: format!("mismatch between denominations")});
        }
        
        if fund.amount < amount + relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        incentive -= amount;

        let handle_msg = HandlerExecMsg::HandleMessage { 
            message,
        };
        let handler_wasm_msg = wasm_execute(recipient.clone(), &handle_msg, vec![Coin {denom: fund.denom.clone(), amount}])?;
        let submsg = SubMsg::reply_on_success(handler_wasm_msg, MsgReplyId::HandleMsg.repr());

        msgs.push(submsg);
    } else {
        if fund.amount < relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        let token_addr = deps.api.addr_validate(dest_token.as_str())?;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: recipient.clone(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(token_addr.to_string(), &transfer_msg, vec![])?;

        msgs.push(SubMsg::new(msg));
    }

    PAID_INFO.save(deps.storage, &message_hash_hex_str, &PaidInfo {
        dest_token,
        dest_amount: amount.to_string(),
        denom: fund.denom,
        deposit_id,
        recipient,
        incentive,
    })?;

    Ok(Response::new().add_submessages(msgs))
}

pub fn receive(
	deps: DepsMut,
    _env: &Env,
    info: &MessageInfo,
    request_sender: String,
    packet: Binary,
) -> Result<Response, ContractError> {
    let gateway_contract = GATEWAY_CONTRACT.load(deps.storage)?;
    if gateway_contract != info.sender.to_string() {
        return Err(ContractError::Custom { err: "unauthorized".to_string() });
    }

    let router_middleware_base = ROUTER_MIDDLEWARE_BASE.load(deps.storage)?;
    if router_middleware_base != request_sender {
        return Err(ContractError::Custom { err: "the request should come from router middleware".to_string() });
    }

    let decode_result = decode(&[ParamType::String, ParamType::Array(Box::new(ParamType::String)), ParamType::Array(Box::new(ParamType::Uint(256)))], packet.as_slice());
    
    let mut msgs: Vec<SubMsg> = Vec::new();

    if let Ok(token_vec) = decode_result {
        if let Token::String(recipient) = &token_vec[0] {
            if let Token::Array(tokens) = &token_vec[1] {
                if let Token::Array(amount) = &token_vec[2] {
                    if tokens.len() == amount.len() {
                        for index in 0..tokens.len() {
                            if let Token::Uint(token_amount) = amount[index] {
                                let token = tokens[index].to_string();
                                let submsg: SubMsg;

                                if is_native(&token) || is_ibc(&token)  {
                                    let bank_msg = BankMsg::Send { 
                                        to_address: recipient.clone(), 
                                        amount: vec![Coin {denom: token, amount: Uint128::from(token_amount.as_u128())}],
                                    };
                                
                                    submsg = SubMsg::new(bank_msg);
                                } else {
                                    let transfer_msg = Cw20ExecuteMsg::Transfer { 
                                        recipient: recipient.clone(),
                                        amount: Uint128::from(token_amount.as_u128()),
                                    };
                                
                                    let msg = wasm_execute(token, &transfer_msg, vec![])?;
                                    
                                    submsg = SubMsg::new(msg);
                                }

                                msgs.push(submsg);
                            }

                        }

                        let event = Event::new("Receive")
                            .add_attribute("request_sender", request_sender)
                            .add_attribute("recipient", recipient)      
                            .add_attribute("number_of_tokens", tokens.len().to_string());

                        return Ok(Response::new().add_submessages(msgs).add_event(event).set_data("success".as_bytes()));
                    }
                }
            }
        }
    }

    Err(ContractError::Custom { err: "decoding of the packet fails".to_string() })
}

fn deposit_info_update(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    src_token: String,
    fee_amount: Uint128,
    deposit_id: u64,
    depositor: Option<String>,
    initiate_withdrawal: bool,
    max_relayer_fee: Option<Uint128>,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    let depositor_addr = match depositor {
        Some(addr) => {
            deps.api.addr_validate(&addr)?;
            addr
        },
        _ => info.sender.to_string()
    };

    let mut msgs: Vec<SubMsg> = Vec::new();

    let fund = one_coin(info).unwrap();
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom.as_str()).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    let mut incentive = fund.amount;

    if fund.amount < relayer_incentive {
        return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
    }

    if initiate_withdrawal {
        if fee_amount.ne(&Uint128::zero()) {
            return Err(ContractError::Custom { err: "fee amount should be zero for withdrawal request".to_string() });
        };
    } else {
        if fee_amount > Uint128::from(MAX_TRANSFER_SIZE) {
            return Err(ContractError::Custom { err: "amount too large".to_string() });
        }

        if is_native(&src_token) || is_ibc(&src_token){
            if src_token != fund.denom {
                return Err(ContractError::Custom { err: "incorrect src token".to_string() });
            }

            if fund.amount < fee_amount + relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient funds".to_string() });
            }
    
            incentive -= fee_amount;
        } else {
            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: env.contract.address.to_string(),
                amount: fee_amount,
            };
    
            let msg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
            
            msgs.push(SubMsg::new(msg));
        }
    }

    // send deposit info update event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;

    let packet = EventPacket::DepositInfoUpdateEventPacket{
        src_chain_id,
        contract: env.contract.address.to_string(),
        src_token: src_token.clone(), 
        fee_amount: fee_amount.to_string(), 
        deposit_id, 
        event_nonce: deposit_nonce.into(), 
        initiate_withdrawal, 
        depositor: depositor_addr.clone(),
        block_height: env.block.height,
        src_timestamp: env.block.time.seconds(),
    };

    // insert the ibc_callback field in the packet
    let memo = include_callback_inside_memo(&packet, &env, true)?;

    // load channel_id and send a packet via that channel
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.denom.clone(), amount: incentive}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(PACKET_LIFETIME).nanos()),
        memo,
    };

    msgs.push(SubMsg::reply_on_success(ibc_transfer, MsgReplyId::IbcTransfer.repr()));

    store_ibc_transfer_reply_state(
        deps.storage,
        &IbcTransferState {
            packet,
            channel: channel_id,
            denom: fund.denom,
            amount: incentive,
            local_fallback_address: depositor_addr.clone(),
            is_event_packet: true,
        },
    )?;

    PACKET_STATUS.save(deps.storage, deposit_nonce, &PacketInfo{
        status: PacketStatus::Pending,
        channel: None,
        sequence: None,
    })?;

    let event = Event::new("DepositInfoUpdate")
        .add_attribute("src_token", src_token)
        .add_attribute("fee_amount", fee_amount)
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("event_nonce", deposit_nonce.to_string())
        .add_attribute("initiate_withdrawal", initiate_withdrawal.to_string())
        .add_attribute("depositor", depositor_addr);

    Ok(Response::new().add_submessages(msgs)
        .add_event(event))
}

pub fn send_pending_event(
    deps: DepsMut,
    env: Env,
    info: MessageInfo,
    event_nonce: u64,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    let fund = one_coin(&info).unwrap();
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom.as_str()).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));

    if fund.amount < relayer_incentive {
        return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
    }

    let packet_info = PACKET_STATUS.load(deps.storage, event_nonce)?;

    let pending_event = load_and_remove_awaiting_ibc_transfer(deps.storage, packet_info.channel.unwrap().as_str(), packet_info.sequence.unwrap())?;

    // insert the ibc_callback field in the packet
    let memo = include_callback_inside_memo(&pending_event.packet, &env, true)?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;
    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.denom.clone(), amount: fund.amount}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(PACKET_LIFETIME).nanos()),
        memo,
    };

    store_ibc_transfer_reply_state(
        deps.storage,
        &IbcTransferState {
            packet: pending_event.packet,
            channel: channel_id,
            local_fallback_address: info.sender.to_string(),
            denom: fund.denom,
            amount: fund.amount,
            is_event_packet: true,
        },
    )?;
    PACKET_STATUS.save(deps.storage, event_nonce, &PacketInfo{
        status: PacketStatus::Pending,
        channel: None,
        sequence: None,
    })?;

    Ok(Response::new().add_submessage(SubMsg::reply_on_success(ibc_transfer, MsgReplyId::IbcTransfer.repr())))

}

pub fn withdraw_stake_amount(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;

    let total_stake_amount = TOTAL_STAKE_AMOUNT.load(deps.storage)?;
    TOTAL_STAKE_AMOUNT.save(deps.storage, &Uint128::zero())?;

    // Send incentive amount to the contract
    let bank_msg = BankMsg::Send { 
        to_address: info.sender.to_string(), 
        amount: vec![Coin {denom: NATIVE_DENOM.to_string(), amount: total_stake_amount}],
    };

    Ok(Response::new().add_message(bank_msg))
}

// update the allowed counterparty endpoint
fn update_channel_id(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    channel_id: String,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;

    CHANNEL_ID.save(deps.storage, &channel_id)?;

    Ok(Response::new()
        .add_attribute("action", "update_channel_id")
        .add_attribute("channel_id", channel_id)
    )
}

pub fn pause_chain(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
) -> Result<Response, ContractError> {
    is_community_paused_enabled_modifier(deps.as_ref())?;
    is_chain_unpaused_modifier(deps.as_ref())?;

    let pause_stake_amount = one_coin(&info).unwrap();
    if pause_stake_amount.denom != NATIVE_DENOM {
        return Err(ContractError::Custom { err: "additional funds except osmo sent to the contract".to_string() });
    }

    let mut total_staked_amount = TOTAL_STAKE_AMOUNT.load(deps.storage).unwrap_or(Uint128::zero());
    let pause_stake_amount_min = PAUSE_STAKE_AMOUNT_MIN.load(deps.storage)?;
    let pause_stake_amount_max = PAUSE_STAKE_AMOUNT_MAX.load(deps.storage)?;

    if pause_stake_amount.amount < pause_stake_amount_min || pause_stake_amount.amount > pause_stake_amount_max {
        return Err(ContractError::Custom { err: "Stake amount out of range".to_string() })
    }

    total_staked_amount = total_staked_amount + pause_stake_amount.amount;

    TOTAL_STAKE_AMOUNT.save(deps.storage, &total_staked_amount)?;

    IS_PAUSED.save(deps.storage, &true)?;
    
    let res = Response::new()
        .add_attribute("action", "Pause")
        .add_event(Event::new(String::from("Pause")));
    Ok(res)
}

pub fn unpause_chain(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
) -> Result<Response, ContractError> {
    has_pauser_role_modifier(deps.as_ref(), &info)?;

    is_chain_paused_modifier(deps.as_ref())?;
    IS_PAUSED.save(deps.storage, &false)?;

    let res = Response::new()
        .add_attribute("action", "Unpause")
        .add_event(Event::new(String::from("Unpause")));

    Ok(res)
}

pub fn update_relayer_incentive(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    denom: String,
    amount: Uint128,
) -> Result<Response, ContractError> {
    has_resource_setter_role_modifier(deps.as_ref(), &info)?;

    IBC_RELAYER_INCENTIVE.save(deps.storage, denom.as_str(), &amount)?;

    let res = Response::new()
        .add_attribute("action", "Update_relayer_incentive");

    Ok(res)
}

fn update_middleware_contract(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    router_middleware_contract: String,
) -> Result<Response, ContractError> {
    has_resource_setter_role_modifier(deps.as_ref(), &info)?;

    ROUTER_MIDDLEWARE_BASE.save(deps.storage, &router_middleware_contract)?;

    Ok(Response::new()
        .add_attribute("action", "UpdateConfig"))
}

fn update_pause_stake_amount_config(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    pause_stake_amount_min: Uint128,
    pause_stake_amount_max: Uint128,
) -> Result<Response, ContractError> {
    has_resource_setter_role_modifier(deps.as_ref(), &info)?;

    if pause_stake_amount_min >= pause_stake_amount_max {
        return Err(ContractError::Custom{err: "pause stake amount min is larger than max".to_string()});
    }
    PAUSE_STAKE_AMOUNT_MIN.save(deps.storage, &pause_stake_amount_min)?;
    PAUSE_STAKE_AMOUNT_MAX.save(deps.storage, &pause_stake_amount_max)?;

    Ok(Response::new()
        .add_attribute("action", "Update configs for pause stake amount"))
}

fn toggle_community_pause(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;

    let community_paused = IS_COMMUNITY_PAUSED_ENABLED.may_load(deps.storage)?;
    let paused_enabled = if let Some(paused_enabled) = community_paused {
        !paused_enabled
    } else {
        true
    };

    IS_COMMUNITY_PAUSED_ENABLED.save(deps.storage, &paused_enabled)?;

    Ok(Response::new()
        .add_attribute("action", "toggle community pause enabled flag"))
}

pub fn update_channel(
    deps: DepsMut,
    _env: &Env,
    info: &MessageInfo,
    denom: String,
    channel: String,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;

    TOKEN_TRANSFER_CHANNELS.save(deps.storage, &denom, &channel)?;

    Ok(Response::default())
}

pub fn include_callback_inside_memo(packet: &EventPacket, env: &Env, is_event_packet: bool) -> Result<String, ContractError> {
    let temp = if !is_event_packet {
        Value::Map(BTreeMap::new())
    } else {
        let curr_memo = serde_json_wasm::to_string(packet)
            .map_err(|_e| ContractError::InvalidMemo {})?;
        serde_json_wasm::from_str(curr_memo.as_str()).unwrap()
    };

    let memo_val = insert_callback_key(temp, env);
    let memo = serde_json_wasm::to_string(&memo_val)
        .map_err(|_e| ContractError::InvalidMemo {})?;

    return Ok(memo)
}