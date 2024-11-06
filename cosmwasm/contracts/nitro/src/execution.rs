use std::vec;
use std::collections::BTreeMap;

use access_control::modifiers::has_resource_setter_role_modifier;
use cosmwasm_std::{
    DepsMut, Env, Event, MessageInfo, Response, Uint128, WasmMsg, Binary, BankMsg, wasm_execute, 
    SubMsg, Coin, CosmosMsg, to_json_binary, Addr,
};
use crate::error::ContractError;

use crate::modifiers::is_community_paused_enabled_modifier;
use crate::modifiers::{
    is_chain_unpaused_modifier, is_chain_paused_modifier,   
};

use crate::reply::MsgReplyId;
use crate::state::IS_COMMUNITY_PAUSED_ENABLED;
use crate::state::{
    EXECUTE_RECORD, DEPOSIT_NONCE, IBC_RELAYER_INCENTIVE, CHANNEL_ID,
    FORWARDER, FORWARDER_ROUTER_ADDRESS, MESSAGE_HASH, IS_PAUSED, SRC_CHAIN_ID,
    TOTAL_STAKE_AMOUNT, IbcTransferState, store_ibc_transfer_reply_state, 
    load_and_remove_awaiting_ibc_transfer, PAID_INFO, PaidInfo, PACKET_STATUS, PacketInfo, PacketStatus, CONFIG,
};
use crate::contract::{TRANSFER_PORT, DEFAULT_INCENTIVE};

use router_wasm_bindings::ethabi::{decode, encode, ParamType, Token, ethereum_types::U256};
use router_wasm_bindings::utils::convert_address_from_string_to_bytes;
use router_wasm_bindings::types::ChainType;
use router_wasm_bindings::Bytes;

use cw20::{Cw20ExecuteMsg, Cw20Contract};
use hex;
use sha3::{Digest, Keccak256};

use access_control::contract::ac_execute;
use access_control::modifiers::{
    has_default_admin_role_modifier, has_pauser_role_modifier,
};
use asset_forwarder_package::access_control::AccessControlExecuteMsg;
use asset_forwarder_package::asset_nitro::{
    ExecuteMsg, EventPacket, HandlerExecMsg, Config,
};
use ibc_tracking::{
    msg::MsgTransfer,
    util::insert_callback_key,
};
use serde_cw_value::Value;
use cw_utils::one_coin;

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
        ExecuteMsg::WithdrawStakeAmount { } => withdraw_stake_amount(deps, env, info),
        ExecuteMsg::SendPendingEvent { 
            nonce,
        } => send_pending_event(deps, env, info, nonce),
        ExecuteMsg::Pause { } => pause_chain(deps, env, info),
        ExecuteMsg::Unpause { } => unpause_chain(deps, env, info),
        ExecuteMsg::ToggleCommunityPause {} => toggle_community_pause(deps, env, info),
        ExecuteMsg::AccessControl(ac_msg) => access_manage(deps, info.sender.to_string(), ac_msg),
        ExecuteMsg::UpdateRelayerIncentive { denom, amount } => update_relayer_incentive(deps, env, info, denom, amount),
        ExecuteMsg::UpdateChannel { channel } => update_channel(deps, &env, &info, channel),
        ExecuteMsg::UpdateConfig {
            config,
        } => update_config(deps, &info, config),
        ExecuteMsg::Rescue {
            token,
            recipient,
            amount,
        } => rescue(deps, &env, info, token, recipient, amount),
	}
}

pub fn access_manage(
    deps: DepsMut,
    sender: String,
    ac_msg: AccessControlExecuteMsg,
) -> Result<Response, ContractError> {

    let result = ac_execute(deps, sender, ac_msg);
    match result {
        Err(err) => Err(ContractError::Std(err)),
        Ok(res) => Ok(res)
    }
}

#[allow(clippy::too_many_arguments)]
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
    depositor: Option<Addr>,
    max_relayer_fee: Option<Uint128>,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    let depositor_addr = match depositor {
        Some(addr) => addr.to_string(),
        _ => info.sender.to_string(),
    };

    let mut msgs: Vec<SubMsg> = Vec::new();
    let fund = one_coin(info).unwrap();

    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    let deposit_amount: Uint128;
    let incentive: Uint128;

    match deps.api.addr_validate(&src_token) {
        Ok(addr) => {
            if fund.amount < relayer_incentive {
                return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
            }
    
            incentive = fund.amount;

            let cw20_contract = Cw20Contract(addr);
            let balance = cw20_contract.balance(&deps.querier, &info.sender)?;

            if amount == Uint128::MAX {
                deposit_amount = balance;
            } else {
                if amount > balance {
                    return Err(ContractError::Custom { err: format!("Transfer amount {:?} exceeds the balance {:?}", amount, balance)});
                }
                deposit_amount = amount;
            }
    
            // Transfer the cw20 token from the caller to this contract
            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: env.contract.address.to_string(),
                amount: deposit_amount,
            };
    
            let msg: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
            msgs.push(SubMsg::new(msg));
        },
        _ => {
            if fund.denom != src_token {
                return Err(ContractError::Custom { err: "mismatch between denominations".to_string()});
            }
    
            if amount == Uint128::MAX {
                if fund.amount < relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
                }
    
                deposit_amount = fund.amount - relayer_incentive;
                incentive = relayer_incentive
            } else {
                if fund.amount < amount + relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Insufficient funds. src_token: {:?}, transfer_amount: {:?}, required_amount: {:?}", src_token, fund.amount, amount + relayer_incentive)});
                }
    
                deposit_amount = amount;
                incentive = fund.amount - deposit_amount;
            }
        }
    }

    let config = CONFIG.load(deps.storage)?;

    // send an event to router chain
    let src_chain_id = config.chain_id;

    let deposit_id = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_id + 1))?;

    let dest_chain_type = if dest_token.starts_with("0x") || dest_token.starts_with("0X") {
        ChainType::ChainTypeEvm
    } else {
        ChainType::ChainTypeNone
    };
    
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
        amount: deposit_amount.to_string(),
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
    let memo = include_callback_inside_memo(&packet, env, true)?;

    // load channel_id and send a packet via that channel
    let channel_id = CHANNEL_ID.load(deps.storage)?;
    let receiver = config.voyager_module_account;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.denom.clone(), amount: incentive}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(config.packet_lifetime).nanos()),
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
        .add_attribute("recipient", recipient)
        .add_attribute("depositor", depositor_addr)
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_token", src_token)
        .add_attribute("amount", deposit_amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id)
        .add_attribute("dest_token", dest_token);

    let res = Response::new().add_submessages(msgs)
        .add_event(event);

	Ok(res)
}

#[allow(clippy::too_many_arguments)]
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
    depositor: Option<Addr>,
    max_relayer_fee: Option<Uint128>,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    let depositor_addr = match depositor {
        Some(addr) => addr.to_string(),
        _ => info.sender.to_string(),
    };

    let mut msgs: Vec<SubMsg> = Vec::new();

    let fund = one_coin(info).unwrap();
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    let deposit_amount: Uint128;
    let incentive: Uint128;

    match deps.api.addr_validate(&src_token) {
        Ok(addr) => {
            if fund.amount < relayer_incentive {
                return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
            }
    
            incentive = fund.amount;

            let cw20_contract = Cw20Contract(addr);
            let balance = cw20_contract.balance(&deps.querier, &info.sender)?;

            if amount == Uint128::MAX {
                deposit_amount = balance;
            } else {
                if amount > balance {
                    return Err(ContractError::Custom { err: format!("Transfer amount {:?} exceeds the balance {:?}", amount, balance)});
                }
                deposit_amount = amount;
            }
    
            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: env.contract.address.to_string(),
                amount: deposit_amount,
            };
    
            let msg: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
            msgs.push(SubMsg::new(msg));
        },
        _ => {
            if fund.denom != src_token {
                return Err(ContractError::Custom { err: "mismatch between denominations".to_string()});
            }
    
            if amount == Uint128::MAX {
                if fund.amount < relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
                }
    
                deposit_amount = fund.amount - relayer_incentive;
                incentive = relayer_incentive
            } else {
                if fund.amount < amount + relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Funds mismatch src_token: {:?}, transfer_amount: {:?}, required_amount: {:?}", src_token, fund.amount, amount + relayer_incentive)});
                }
    
                deposit_amount = amount;
                incentive = fund.amount - deposit_amount;
            }
        }
    }
    let config = CONFIG.load(deps.storage)?;

    // send an event to router chain
    let src_chain_id = config.chain_id;

    let deposit_id = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_id + 1))?;

    let dest_chain_type = if dest_token.starts_with("0x") || dest_token.starts_with("0X") {
        ChainType::ChainTypeEvm
    } else {
        ChainType::ChainTypeNone
    };
    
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
        amount: deposit_amount.to_string(),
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
    let memo = include_callback_inside_memo(&packet, env, true)?;

    // load channel_id and send a packet via that channel
    let channel_id = CHANNEL_ID.load(deps.storage)?;
    let receiver = config.voyager_module_account;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.denom.clone(), amount: incentive}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(config.packet_lifetime).nanos()),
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
        .add_attribute("recipient", recipient)
        .add_attribute("depositor", depositor_addr)
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_token", src_token)
        .add_attribute("amount", deposit_amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id)
        .add_attribute("dest_token", dest_token)
        .add_attribute("message", message.to_base64());
    
    let res = Response::new().add_submessages(msgs)
        .add_event(event);

	Ok(res)
}

#[allow(clippy::too_many_arguments)]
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

    let mut msgs: Vec<SubMsg> = Vec::new();
    let fund = one_coin(info).unwrap();
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    /* =======================  preparation of fund paid event packet ================= */
    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;

    let config = CONFIG.load(deps.storage)?;
    let chain_id = config.chain_id;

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

    let relay_amount: Uint128;
    let incentive: Uint128;

    // insert the ibc_callback field in the packet
    let memo = include_callback_inside_memo(&packet, env, true)?;

    match deps.api.addr_validate(&dest_token) {
        Ok(addr) => {
            if fund.amount < relayer_incentive {
                return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
            }
    
            incentive = fund.amount;

            let cw20_contract = Cw20Contract(addr);
            let balance = cw20_contract.balance(&deps.querier, &info.sender)?;

            if amount == Uint128::MAX {
                relay_amount = balance;
            } else {
                if amount > balance {
                    return Err(ContractError::Custom { err: format!("Transfer amount {:?} exceeds the balance {:?}", amount, balance)});
                }
                relay_amount = amount;
            }

            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: recipient.clone(),
                amount: relay_amount,
            };
    
            let msg: WasmMsg = wasm_execute(dest_token.clone(), &transfer_msg, vec![])?;
    
            msgs.push(SubMsg::new(msg));
        },
        _ => {
            if fund.denom != dest_token {
                return Err(ContractError::Custom { err: "mismatch between denominations".to_string()});
            }
    
            if amount == Uint128::MAX {
                if fund.amount < relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Funds mismatch. transfer_amount: {:?}, required_amount: {:?}", fund.amount, relayer_incentive)});
                }
    
                relay_amount = fund.amount - relayer_incentive;
                incentive = relayer_incentive
            } else {
                if fund.amount < amount + relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Funds mismatch src_token: {:?}, transfer_amount: {:?}, required_amount: {:?}", dest_token, fund.amount, amount + relayer_incentive)});
                }
    
                relay_amount = amount;
                incentive = fund.amount - relay_amount;
            }
    
            let bank_msg = BankMsg::Send { 
                to_address: recipient.clone(), 
                amount: vec![Coin{ denom: fund.denom.clone(), amount: relay_amount}],
            };
    
            msgs.push(SubMsg::new(bank_msg));
        }
    }

    let channel_id = CHANNEL_ID.load(deps.storage)?;
    let receiver = config.voyager_module_account;

    // send fundPaidEvent packet to router chain
    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.clone().denom, amount: incentive}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(config.packet_lifetime).nanos()),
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
        .add_attribute("dest_amount", relay_amount)
        .add_attribute("recipient_address", recipient);

    Ok(Response::new().add_submessages(msgs)
        .add_event(event))
}

#[allow(clippy::too_many_arguments)]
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
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    FORWARDER.save(deps.storage, &info.sender.to_string())?; 
    FORWARDER_ROUTER_ADDRESS.save(deps.storage, &forwarder_router_address)?;
    MESSAGE_HASH.save(deps.storage, &message_hash)?;
    SRC_CHAIN_ID.save(deps.storage, &src_chain_id)?;

    let relay_amount: Uint128;
    let incentive: Uint128;

    match deps.api.addr_validate(&dest_token) {
        Ok(addr) => {
            if fund.amount < relayer_incentive {
                return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
            }
    
            incentive = fund.amount;

            let cw20_contract = Cw20Contract(addr);
            let balance = cw20_contract.balance(&deps.querier, &info.sender)?;

            if amount == Uint128::MAX {
                relay_amount = balance;
            } else {
                if amount > balance {
                    return Err(ContractError::Custom { err: format!("Transfer amount {:?} exceeds the balance {:?}", amount, balance)});
                }
                relay_amount = amount;
            }

            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: recipient.clone(),
                amount: relay_amount,
            };
    
            let msg: WasmMsg = wasm_execute(dest_token.clone(), &transfer_msg, vec![])?;
            msgs.push(SubMsg::new(msg));

            let handle_msg = HandlerExecMsg::HandleMessage { 
                message,
            };
            let handler_wasm_msg = wasm_execute(recipient.clone(), &handle_msg, vec![])?;
            let submsg = SubMsg::reply_on_success(handler_wasm_msg, MsgReplyId::HandleMsg.repr());

            msgs.push(submsg);
        }, 
        _ => {
            if fund.denom != dest_token {
                return Err(ContractError::Custom { err: "mismatch between denominations".to_string()});
            }
    
            if amount == Uint128::MAX {
                if fund.amount < relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
                }
    
                relay_amount = fund.amount - relayer_incentive;
                incentive = relayer_incentive
            } else {
                if fund.amount < amount + relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Insufficient funds. src_token: {:?}, transfer_amount: {:?}, required_amount: {:?}", dest_token, fund.amount, amount + relayer_incentive)});
                }
    
                relay_amount = amount;
                incentive = fund.amount - relay_amount;
            }
    
            let handle_msg = HandlerExecMsg::HandleMessage { 
                message,
            };
            let handler_wasm_msg = wasm_execute(recipient.clone(), &handle_msg, vec![Coin {denom: fund.denom.clone(), amount: relay_amount}])?;
            let submsg = SubMsg::reply_on_success(handler_wasm_msg, MsgReplyId::HandleMsg.repr());
    
            msgs.push(submsg);
        }
    }

    PAID_INFO.save(deps.storage, &message_hash_hex_str, &PaidInfo {
        dest_token,
        dest_amount: relay_amount.to_string(),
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
    let config = CONFIG.load(deps.storage)?;
    let gateway_contract = config.gateway_contract;
    if gateway_contract.ne(&info.sender) {
        return Err(ContractError::Custom { err: "unauthorized".to_string() });
    }

    let router_middleware_base = config.router_middleware_base;
    if router_middleware_base.ne(&request_sender) {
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

                                let submsg = if deps.api.addr_validate(&token).is_err()  {
                                    let bank_msg = BankMsg::Send { 
                                        to_address: recipient.clone(), 
                                        amount: vec![Coin {denom: token, amount: Uint128::from(token_amount.as_u128())}],
                                    };
                                
                                    SubMsg::new(bank_msg)
                                } else {
                                    let transfer_msg = Cw20ExecuteMsg::Transfer { 
                                        recipient: recipient.clone(),
                                        amount: Uint128::from(token_amount.as_u128()),
                                    };
                                
                                    let msg = wasm_execute(token, &transfer_msg, vec![])?;
                                    
                                    SubMsg::new(msg)
                                };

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

#[allow(clippy::too_many_arguments)]
fn deposit_info_update(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    src_token: String,
    fee_amount: Uint128,
    deposit_id: u64,
    depositor: Option<Addr>,
    initiate_withdrawal: bool,
    max_relayer_fee: Option<Uint128>,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref())?;

    let depositor_addr = match depositor {
        Some(addr) => addr.to_string(),
        _ => info.sender.to_string(),
    };

    let mut msgs: Vec<SubMsg> = Vec::new();

    let fund = one_coin(info).unwrap();
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));
    if let Some(max_fee) = max_relayer_fee {
        if max_fee < relayer_incentive {
            return Err(ContractError::Custom { err: "incentive too large".to_string() });
        }
    }

    let incentive: Uint128;
    let fee: Uint128;

    if fund.amount < relayer_incentive {
        return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
    }

    if initiate_withdrawal {
        if fee_amount.ne(&Uint128::zero()) {
            return Err(ContractError::Custom { err: "fee amount should be zero for withdrawal request".to_string() });
        }

        incentive = fund.amount;
        fee = Uint128::zero();
    } else {
        match deps.api.addr_validate(&src_token) {
            Ok(addr) => {
                if fund.amount < relayer_incentive {
                    return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
                }
        
                incentive = fund.amount;
    
                let cw20_contract = Cw20Contract(addr);
                let balance = cw20_contract.balance(&deps.querier, &info.sender)?;
    
                if fee_amount == Uint128::MAX {
                    fee = balance;
                } else {
                    if fee_amount > balance {
                        return Err(ContractError::Custom { err: format!("Transfer amount {:?} exceeds the balance {:?}", fee_amount, balance)});
                    }
                    fee = fee_amount;
                }
        
                let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                    owner: info.sender.to_string(),
                    recipient: env.contract.address.to_string(),
                    amount: fee,
                };
        
                let msg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
                
                msgs.push(SubMsg::new(msg));
            },
            _ => {
                if src_token != fund.denom {
                    return Err(ContractError::Custom { err: "incorrect src token".to_string() });
                }
    
                if fee_amount == Uint128::MAX {
                    if fund.amount < relayer_incentive {
                        return Err(ContractError::Custom { err: format!("Insufficient funds. transfer amount: {:?}, incentive: {:?}", fund.amount, relayer_incentive)});
                    }
        
                    fee = fund.amount - relayer_incentive;
                    incentive = relayer_incentive
                } else {
                    if fund.amount < fee_amount + relayer_incentive {
                        return Err(ContractError::Custom { err: format!("Insufficient funds. src_token: {:?}, transfer_amount: {:?}, required_amount: {:?}", src_token, fund.amount, fee_amount + relayer_incentive)});
                    }
        
                    fee = fee_amount;
                    incentive = fund.amount - fee;
                }
            }
        }
    }

    let config = CONFIG.load(deps.storage)?;

    // send deposit info update event to router chain
    let src_chain_id = config.chain_id;

    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;

    let packet = EventPacket::DepositInfoUpdateEventPacket{
        src_chain_id,
        contract: env.contract.address.to_string(),
        src_token: src_token.clone(), 
        fee_amount: fee.to_string(), 
        deposit_id, 
        event_nonce: deposit_nonce, 
        initiate_withdrawal, 
        depositor: depositor_addr.clone(),
        block_height: env.block.height,
        src_timestamp: env.block.time.seconds(),
    };

    // insert the ibc_callback field in the packet
    let memo = include_callback_inside_memo(&packet, env, true)?;

    // load channel_id and send a packet via that channel
    let channel_id = CHANNEL_ID.load(deps.storage)?;
    let receiver = config.voyager_module_account;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.denom.clone(), amount: incentive}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(config.packet_lifetime).nanos()),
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
        .add_attribute("fee_amount", fee)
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
    let relayer_incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, &fund.denom).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));

    if fund.amount < relayer_incentive {
        return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
    }

    let packet_info = PACKET_STATUS.load(deps.storage, event_nonce)?;

    let pending_event = load_and_remove_awaiting_ibc_transfer(deps.storage, packet_info.channel.unwrap().as_str(), packet_info.sequence.unwrap())?;

    // insert the ibc_callback field in the packet
    let memo = include_callback_inside_memo(&pending_event.packet, &env, true)?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage)?;
    
    let config = CONFIG.load(deps.storage)?;
    let receiver = config.voyager_module_account;

    let ibc_transfer = MsgTransfer {
        source_port: TRANSFER_PORT.to_owned(),
        source_channel: channel_id.clone(),
        token: Some(Coin { denom: fund.denom.clone(), amount: fund.amount}.into()),
        sender: env.contract.address.to_string(),
        receiver,
        timeout_height: None,
        timeout_timestamp: Some(env.block.time.plus_seconds(config.packet_lifetime).nanos()),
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

    let config = CONFIG.load(deps.storage)?;
    // Send incentive amount to the contract
    let bank_msg = BankMsg::Send { 
        to_address: info.sender.to_string(), 
        amount: vec![Coin {denom: config.native_denom, amount: total_stake_amount}],
    };

    Ok(Response::new().add_message(bank_msg))
}

pub fn pause_chain(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
) -> Result<Response, ContractError> {
    is_community_paused_enabled_modifier(deps.as_ref())?;
    is_chain_unpaused_modifier(deps.as_ref())?;

    let config = CONFIG.load(deps.storage)?;

    let pause_stake_amount = one_coin(&info).unwrap();
    if pause_stake_amount.denom != config.native_denom {
        return Err(ContractError::Custom { err: "additional funds except osmo sent to the contract".to_string() });
    }

    let mut total_staked_amount = TOTAL_STAKE_AMOUNT.load(deps.storage).unwrap_or(Uint128::zero());
    let pause_stake_amount_min = config.pause_stake_amount_min;
    let pause_stake_amount_max = config.pause_stake_amount_max;

    if pause_stake_amount.amount < pause_stake_amount_min || pause_stake_amount.amount > pause_stake_amount_max {
        return Err(ContractError::Custom { err: "Stake amount out of range".to_string() })
    }

    total_staked_amount += pause_stake_amount.amount;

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

pub fn rescue(
    deps: DepsMut,
    env: &Env, 
    info: MessageInfo,
    token: String,
    recipient: Addr,
    amount: Uint128,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;
    
    let msg = match deps.api.addr_validate(&token) {
        Ok(addr) => {
            let cw20_contract = Cw20Contract(addr.clone());

            let balance = cw20_contract.balance(&deps.querier, &env.contract.address)?;
            if amount > balance {
                return Err(ContractError::Custom { err: format!("Withdrawal amount {:?} exceeds the balance {:?}", amount, balance)});
            }

            CosmosMsg::Wasm(WasmMsg::Execute {
                contract_addr: addr.to_string(),
                msg: to_json_binary(&Cw20ExecuteMsg::Transfer {
                    recipient: recipient.to_string(),
                    amount,
                })
                .unwrap(),
                funds: vec![],
            })
        },
        Err(_) => {
            let balance = deps.querier.query_balance(&env.contract.address, token.clone())?;

            if amount > balance.amount {
                return Err(ContractError::Custom { err: format!("Withdrawal amount {:?} exceeds the balance {:?}", amount, balance.amount)});
            }

            CosmosMsg::Bank(BankMsg::Send {
                to_address: recipient.to_string(),
                amount: vec![Coin{denom: token.clone(), amount}],
            })
        }
    };

    Ok(Response::new().add_message(msg)
        .add_attribute("action", "rescue")
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("amount", amount.to_string())
        .add_attribute("token", token)
    )
}

pub fn update_channel(
    deps: DepsMut,
    _env: &Env,
    info: &MessageInfo,
    channel: String,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), info)?;

    CHANNEL_ID.save(deps.storage, &channel)?;

    Ok(Response::default())
}

pub fn update_config(
    deps: DepsMut,
    info: &MessageInfo,
    config: Config,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), info)?;

    if config.pause_stake_amount_min >= config.pause_stake_amount_max {
        return Err(ContractError::Custom{err: "pause stake amount min is larger than max".to_string()});
    }
    CONFIG.save(deps.storage, &config)?;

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

    Ok(memo)
}