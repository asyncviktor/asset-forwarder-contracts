
use std::vec;

use cosmwasm_std::{
    DepsMut, Env, Event, MessageInfo, Response, Uint128, WasmMsg, to_json_binary, CosmosMsg, Binary, IbcMsg, BankMsg, wasm_execute, IbcEndpoint, SubMsg,
};

use crate::error::ContractError;

use crate::modifiers::{
    is_chain_unpaused_modifier, is_chain_paused_modifier,   
};

use crate::state::{
    EXECUTE_RECORD, WRAPPED_NATIVE_TOKEN_ADDRESS, GATEWAY_CONTRACT, ROUTER_MIDDLEWARE_BASE, CHAIN_ID, DEPOSIT_NONCE, CHANNEL_ID, ALLOWED_COUNTERPARTY_ENDPOINT, MESSAGE_HANDLER, FORWARDER, FORWARDER_ROUTER_ADDRESS, MESSAGE_HASH, PAUSE,
};

use crate::reply::HANDLER_DISPATCH_ID;

use router_wasm_bindings::ethabi::{decode, encode, ParamType, Token, ethereum_types::U256};
use router_wasm_bindings::utils::convert_address_from_string_to_bytes;
use router_wasm_bindings::types::ChainType;
use router_wasm_bindings::Bytes;

use astroport::native_coin_wrapper::ExecuteMsg::Wrap;

use cw20::Cw20ExecuteMsg;
use hex;
use sha3::{Digest, Keccak256};

use access_control::contract::{ac_execute};
use access_control::modifiers::{
    has_default_admin_role_modifier, has_pauser_role_modifier,
};
use asset_forwarder_package::access_control::AccessControlExecuteMsg;
use asset_forwarder_package::asset_nitro::{
    ExecuteMsg, EventPacket, HandlerExecMsg,
};

pub const PACKET_LIFETIME: u64 = 60 * 60;
pub const MAX_TRANSFER_SIZE: u128 = 2 << 119;
pub const NATIVE: &str = "native";
pub const NATIVE_DENOM: &str = "uosmo";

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
            dest_token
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
		),
        ExecuteMsg::IRelay { 
            dest_token,
            amount,
            src_chain_id,
            deposit_id,
            recipient,
            forwarder_router_address,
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
        ),
        ExecuteMsg::IRelayMessage { 
            dest_token,
            amount,
            src_chain_id,
            deposit_id,
            recipient,
            message,
            forwarder_router_address,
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
        ),
        ExecuteMsg::IReceive {
            src_chain_id: _,
            request_sender, 
            packet 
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
            initiate_withdrawal 
        } => deposit_info_update(
            deps,
            &env,
            &info,
            src_token,
            fee_amount,
            deposit_id,
            initiate_withdrawal,
        ),
        ExecuteMsg::UpdateCounterpartyEndpoint { 
            endpoint 
        } => update_counterparty_endpoint(
            deps,
            env,
            info,
            endpoint,
        ),
        ExecuteMsg::Pause { chains } => pause_chain(deps, env, info, chains),
        ExecuteMsg::Unpause { chains } => unpause_chain(deps, env, info, chains),
        ExecuteMsg::AccessControl(ac_msg) => access_manage(deps, info.sender.to_string(), ac_msg),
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
    mut src_token: String,
    dest_token: String,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref(), &dest_chain_id)?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    let mut msgs: Vec<CosmosMsg> = Vec::new();

    if is_native(&src_token) {
        let is_sufficient_funds = info.funds
        .iter()
        .find(|c| c.denom == NATIVE_DENOM)
        .map(|m| m.amount == amount)
        .unwrap_or(false);

        if !is_sufficient_funds {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        let wrapped_native_token_addr = WRAPPED_NATIVE_TOKEN_ADDRESS.load(deps.storage)?;

        let wasm_msg = wasm_execute(wrapped_native_token_addr.clone(), &Wrap {}, info.clone().funds)?;
        src_token = wrapped_native_token_addr;

        msgs.push(wasm_msg.into());
    } else {
        deps.api.addr_validate(src_token.as_str())?;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: env.contract.address.to_string(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
        
        msgs.push(msg.into());
    }

    // send an event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_id = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_id + 1))?;

    let dest_chain_type;

    if dest_token.starts_with("0x") {
        dest_chain_type = ChainType::ChainTypeEvm
    } else {
        dest_chain_type = ChainType::ChainTypeNone
    }
    
    let dest_token_addr: Binary = convert_address_from_string_to_bytes(dest_token.clone(), dest_chain_type.get_chain_code())?.into();
    let recipient_addr: Binary = convert_address_from_string_to_bytes(recipient.clone(), dest_chain_type.get_chain_code())?.into();

    // create packet to send via IBC channel
    let packet_msg = EventPacket::FundDepositEventPacket {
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
        depositor: info.sender.to_string(),
        partner_id: 0,
        message: Binary(vec![]),
        deposit_with_message: false,
        dest_token: dest_token_addr,
    };

    let packet = to_json_binary(&packet_msg)?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let ibc_msg = IbcMsg::SendPacket {
        channel_id,
        data: packet,
        timeout: env.block.time.plus_seconds(PACKET_LIFETIME).into(),
    };

    msgs.push(ibc_msg.into());

    let event = Event::new("FundsDeposited")
        .add_attribute("partner_id", partner_id.to_string())
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("depositor", info.sender.to_string())
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_token", src_token.clone())
        .add_attribute("amount", amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id)
        .add_attribute("dest_token", dest_token.clone());

    let res = Response::new().add_messages(msgs)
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
    mut src_token: String,
    dest_token: String,
    message: Binary,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref(), &dest_chain_id)?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    let mut msgs: Vec<CosmosMsg> = Vec::new();

    if is_native(&src_token) {
        let is_sufficient_funds = info.funds
        .iter()
        .find(|c| c.denom == NATIVE_DENOM)
        .map(|m| m.amount == amount)
        .unwrap_or(false);

        if !is_sufficient_funds {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        let wrapped_native_token_addr = WRAPPED_NATIVE_TOKEN_ADDRESS.load(deps.storage)?;

        let wasm_msg = wasm_execute(wrapped_native_token_addr.clone(), &Wrap {}, info.clone().funds)?;
        src_token = wrapped_native_token_addr;

        msgs.push(wasm_msg.into());
    } else {
        deps.api.addr_validate(src_token.as_str())?;
        

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: env.contract.address.to_string(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
        
        msgs.push(msg.into());
    }

    // send an event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_id = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_id + 1))?;

    let dest_chain_type;

    if dest_token.starts_with("0x") {
        dest_chain_type = ChainType::ChainTypeEvm
    } else {
        dest_chain_type = ChainType::ChainTypeNone
    }
    
    let dest_token_addr: Binary = convert_address_from_string_to_bytes(dest_token.clone(), dest_chain_type.get_chain_code())?.into();
    let recipient_addr: Binary = convert_address_from_string_to_bytes(recipient.clone(), dest_chain_type.get_chain_code())?.into();

    // create packet to send via IBC channel
    let packet_msg = EventPacket::FundDepositEventPacket {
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
        depositor: info.sender.to_string(),
        partner_id: 0,
        message: message.clone(),
        deposit_with_message: true,
        dest_token: dest_token_addr,
    };

    let packet = to_json_binary(&packet_msg)?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let ibc_msg = IbcMsg::SendPacket {
        channel_id,
        data: packet,
        timeout: env.block.time.plus_seconds(PACKET_LIFETIME).into(),
    };

    msgs.push(ibc_msg.into());

    let event = Event::new("FundsDepositedWithMessage")
        .add_attribute("partner_id", partner_id.to_string())
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("depositor", info.sender.to_string())
        .add_attribute("deposit_nonce", deposit_id.to_string())
        .add_attribute("src_token", src_token)
        .add_attribute("amount", amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id)
        .add_attribute("dest_token", dest_token)
        .add_attribute("message", message.to_string());

    let res = Response::new().add_messages(msgs)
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
) -> Result<Response, ContractError> {
    let chain_id = CHAIN_ID.load(deps.storage)?;
    is_chain_unpaused_modifier(deps.as_ref(), &chain_id)?;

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
    let mut msgs: Vec<CosmosMsg> = Vec::new();
    let funds = info.clone().funds;

    if is_native(&dest_token) {
        let is_sufficient_funds = funds.clone()
            .iter()
            .find(|c| c.denom == NATIVE_DENOM)
            .map(|m| m.amount == amount)
            .unwrap_or(false);

        if !is_sufficient_funds {
            return Err(ContractError::Custom { err: "invalid amount".to_string() });
        }

        let bank_msg = BankMsg::Send { 
            to_address: recipient, 
            amount: funds,
        };

        msgs.push(bank_msg.into());
    } else {
        let token_addr = deps.api.addr_validate(dest_token.as_str())?;
        
        let recipient = recipient;
        let amount = amount;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: recipient.clone(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(token_addr.to_string(), &transfer_msg, vec![])?;

        msgs.push(msg.into());
    }

    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;

    let packet_msg = EventPacket::FundPaidEventPacket { 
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

    let packet = to_json_binary(&packet_msg)?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let ibc_msg = IbcMsg::SendPacket {
        channel_id,
        data: packet,
        timeout: env.block.time.plus_seconds(PACKET_LIFETIME).into(),
    };

    msgs.push(ibc_msg.into());

    let event = Event::new("FundsPaid")
        .add_attribute("message_hash", message_hash_hex_str)
        .add_attribute("forwarder_router_address", forwarder_router_address)
        .add_attribute("forwarder", info.sender.to_string())
        .add_attribute("nonce", deposit_nonce.to_string())
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_chain_id", src_chain_id)
        .add_attribute("dest_token", dest_token)      
        .add_attribute("dest_amount", amount);

    Ok(Response::new().add_messages(msgs)
        .add_event(event))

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
) -> Result<Response, ContractError> {
    let chain_id = CHAIN_ID.load(deps.storage)?;
    is_chain_unpaused_modifier(deps.as_ref(), &chain_id)?;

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

    let funds = info.clone().funds;

    if is_native(&dest_token) {
        let is_sufficient_funds = funds.clone()
            .iter()
            .find(|c| c.denom == NATIVE_DENOM)
            .map(|m| m.amount == amount)
            .unwrap_or(false);

        if !is_sufficient_funds {
            return Err(ContractError::Custom { err: "invalid amount".to_string() });
        }

        let bank_msg = BankMsg::Send { 
            to_address: recipient.clone(), 
            amount: funds,
        };
        let bank_submsg = SubMsg::new(bank_msg);

        msgs.push(bank_submsg);
    } else {
        let token_addr = deps.api.addr_validate(dest_token.as_str())?;
        
        let recipient = recipient.clone();
        let amount = amount;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: recipient.clone(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(token_addr.to_string(), &transfer_msg, vec![])?;
        let transfer_submsg = SubMsg::new(msg);

        msgs.push(transfer_submsg);
    }

    FORWARDER.save(deps.storage, &info.sender.to_string())?; 
    FORWARDER_ROUTER_ADDRESS.save(deps.storage, &forwarder_router_address)?;
    MESSAGE_HASH.save(deps.storage, &message_hash)?;

    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;

    // handle the message
    let msg_handler = MESSAGE_HANDLER.load(deps.storage)?;
    let handle_msg = HandlerExecMsg::HandlerMsg { 
        dest_token: dest_token.clone(),
        amount,
        message,
    };
    let handler_wasm_msg = wasm_execute(msg_handler, &handle_msg, vec![])?;
    let submsg = SubMsg::reply_on_success(handler_wasm_msg, HANDLER_DISPATCH_ID);

    msgs.push(submsg);
    
    let event = Event::new("FundsPaidWithMessage")
        .add_attribute("message_hash", message_hash_hex_str)
        .add_attribute("forwarder_router_address", forwarder_router_address)
        .add_attribute("forwarder", info.sender.to_string())
        .add_attribute("nonce", deposit_nonce.to_string())
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_chain_id", src_chain_id)
        .add_attribute("dest_token", dest_token)      
        .add_attribute("dest_amount", amount);

    Ok(Response::new().add_submessages(msgs)
        .add_event(event))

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
                                let token_addr = tokens[index].to_string();

                                let transfer_msg = Cw20ExecuteMsg::Transfer { 
                                    recipient: recipient.clone(),
                                    amount: Uint128::from(token_amount.as_u128()),
                                };
                            
                                let msg = wasm_execute(token_addr.clone(), &transfer_msg, vec![])?;
                                let submsg = SubMsg::new(msg);

                                msgs.push(submsg);
                            }

                        }

                        let event = Event::new("Receive")
                            .add_attribute("request_sender", request_sender)
                            .add_attribute("recipient", recipient)      
                            .add_attribute("number_of_tokens", tokens.len().to_string());

                        return Ok(Response::new().add_submessages(msgs).add_event(event).set_data(Binary(vec![])));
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
    mut src_token: String,
    mut fee_amount: Uint128,
    deposit_id: u64,
    initiate_withdrawal: bool,
) -> Result<Response, ContractError> {
    let mut msgs: Vec<CosmosMsg> = Vec::new();

    if initiate_withdrawal {
        if info.funds != vec![] {
            return Err(ContractError::Custom { err: "invalid tx".to_string() });
        }
        fee_amount = Uint128::zero();
    } else {
        if fee_amount > Uint128::from(MAX_TRANSFER_SIZE) {
            return Err(ContractError::Custom { err: "amount too large".to_string() });
        }
    
        if is_native(&src_token) {
            let is_sufficient_funds = info.funds.clone()
                .iter()
                .find(|c| c.denom == NATIVE_DENOM)
                .map(|m| m.amount == fee_amount)
                .unwrap_or(false);
    
            if !is_sufficient_funds {
                return Err(ContractError::Custom { err: "invalid amount".to_string() });
            }
    
            let wrapped_native_token  = WRAPPED_NATIVE_TOKEN_ADDRESS.load(deps.storage)?;
    
            let wasm_msg = wasm_execute(wrapped_native_token.clone(), &Wrap {}, info.clone().funds)?;
            msgs.push(wasm_msg.into());
    
            src_token = wrapped_native_token;
        } else {
   
            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: env.contract.address.to_string(),
                amount: fee_amount,
            };
    
            let msg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
            
            msgs.push(msg.into());
        }
    }

    // send deposit info update event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;

    let packet_msg = EventPacket::DepositInfoUpdateEventPacket{
        src_chain_id,
        contract: env.contract.address.to_string(),
        src_token: src_token.clone(), 
        fee_amount: fee_amount.to_string(), 
        deposit_id, 
        event_nonce: deposit_nonce.into(), 
        initiate_withdrawal, 
        depositor: info.sender.to_string(),
        block_height: env.block.height,
        src_timestamp: env.block.time.seconds(),
    };

    let packet = to_json_binary(&packet_msg)?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let ibc_msg = IbcMsg::SendPacket {
        channel_id,
        data: packet,
        timeout: env.block.time.plus_seconds(PACKET_LIFETIME).into(),
    };

    msgs.push(ibc_msg.into());

    let event = Event::new("DepositInfoUpdate")
        .add_attribute("src_token", src_token)
        .add_attribute("fee_amount", fee_amount)
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("event_nonce", deposit_nonce.to_string())
        .add_attribute("initiate_withdrawal", initiate_withdrawal.to_string())
        .add_attribute("depositor", info.sender.to_string());

    Ok(Response::new().add_messages(msgs)
        .add_event(event))

}

// update the allowed counterparty endpoint
fn update_counterparty_endpoint(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    endpoint: IbcEndpoint,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;

    ALLOWED_COUNTERPARTY_ENDPOINT.save(deps.storage, &endpoint)?;

    Ok(Response::new()
        .add_attribute("action", "update_allowed_counterparty_endpoint")
        .add_attribute("channel_id", endpoint.channel_id)
        .add_attribute("port_id", endpoint.port_id)
    )
}

fn is_native(token: &String) -> bool {
    if token.as_str() == NATIVE {
        return true
    }

    false
}

pub fn pause_chain(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    chains: Vec<String>,
) -> Result<Response, ContractError> {
    has_pauser_role_modifier(deps.as_ref(), &info)?;

    for i in 0..chains.len() {
        is_chain_unpaused_modifier(deps.as_ref(), &chains[i])?;

        PAUSE.save(deps.storage, &chains[i], &true)?;
    }

    let event_name: String = String::from("Pause");
    let pause_event: Event = Event::new(event_name);

    let res = Response::new()
        .add_attribute("action", "Pause")
        .add_event(pause_event);
    Ok(res)
}

pub fn unpause_chain(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    chains: Vec<String>,
) -> Result<Response, ContractError> {
    has_pauser_role_modifier(deps.as_ref(), &info)?;

    for i in 0..chains.len() {
        is_chain_paused_modifier(deps.as_ref(), &chains[i])?;
        PAUSE.save(deps.storage, &chains[i], &false)?;
    }

    let event_name: String = String::from("Unpause");
    let unpause_event: Event = Event::new(event_name);

    let res = Response::new()
        .add_attribute("action", "Unpause")
        .add_event(unpause_event);
    Ok(res)
}
