
use std::vec;

use cosmwasm_std::{
    DepsMut, Env, Event, MessageInfo, Response, Uint128, WasmMsg, to_json_binary, CosmosMsg, Binary, IbcMsg, BankMsg, wasm_execute, IbcEndpoint,
};

use crate::error::ContractError;

use crate::modifiers::{
    is_chain_unpaused_modifier,
};

use crate::msg::{
    ExecuteMsg, RelayData, RelayInputData, EventPacket, RelayInputDataMessage, RelayDataMessage, HandlerMsg,
};

use crate::state::{
    EXECUTE_RECORD, WRAPPED_NATIVE_TOKEN_ADDRESS, GATEWAY_CONTRACT, ROUTER_MIDDLEWARE_BASE, CHAIN_ID, DEPOSIT_ID, CHANNEL_ID, ALLOWED_COUNTERPARTY_ENDPOINT,
};

use router_wasm_bindings::ethabi::{decode, ParamType, Token};
use astroport::native_coin_wrapper::ExecuteMsg::Wrap;

use cw20::Cw20ExecuteMsg;
use sha3::Digest;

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
		),
        ExecuteMsg::IDepositMessage {
			partner_id,
			dest_chain_id,
			recipient,
			amount,
            dest_amount,
            src_token,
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
            message,
		),
        ExecuteMsg::IRelay { 
            relay_data ,
            forwarder_router_address,
        } => relay(
            deps,
            &env,
            &info,
            relay_data,
            forwarder_router_address,
        ),
        ExecuteMsg::IRelayMessage { 
            relay_data_message ,
            forwarder_router_address,
        } => relay_with_message(
            deps,
            &env,
            &info,
            relay_data_message,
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
		ExecuteMsg::UpdateOwnership(action) => update_ownership(deps, env, info, action),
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
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref(), &dest_chain_id)?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    if amount < dest_amount {
        return Err(ContractError::Custom { err: "invalid amount".to_string() });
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
        
        let allow_msg = Cw20ExecuteMsg::IncreaseAllowance { 
            spender: env.contract.address.to_string(), 
            amount,
            expires: None, 
        };

        let msg1 = wasm_execute(src_token.clone(), &allow_msg, vec![])?;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: env.contract.address.to_string(),
            amount,
        };

        let msg2: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
        
        msgs.push(msg1.into());
        msgs.push(msg2.into());
    }

    // send an event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_id = DEPOSIT_ID.load(deps.storage)?;
    DEPOSIT_ID.save(deps.storage, &(deposit_id + 1))?;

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
        recipient: recipient.clone(),
        depositor: info.sender.to_string(),
        partner_id: 0,
        message: Binary(vec![]),
        deposit_with_message: false,
        dest_token: "".to_string(),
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
                
    let res = Response::new().add_messages(msgs)
        .add_event(Event::new("DepositFunds"))
        .add_attribute("partner_id", partner_id.to_string())
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("sender", info.sender.to_string())
        .add_attribute("deposit_nonce", deposit_id.to_string())
        .add_attribute("src_token", src_token)
        .add_attribute("amount", amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id);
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
    message: Binary,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref(), &dest_chain_id)?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    if amount < dest_amount {
        return Err(ContractError::Custom { err: "invalid amount".to_string() });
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
        
        let allow_msg = Cw20ExecuteMsg::IncreaseAllowance { 
            spender: env.contract.address.to_string(), 
            amount,
            expires: None, 
        };

        let msg1 = wasm_execute(src_token.clone(), &allow_msg, vec![])?;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: env.contract.address.to_string(),
            amount,
        };

        let msg2: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
        
        msgs.push(msg1.into());
        msgs.push(msg2.into());
    }

    // send an event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_id = DEPOSIT_ID.load(deps.storage)?;
    DEPOSIT_ID.save(deps.storage, &(deposit_id + 1))?;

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
        recipient: recipient.clone(),
        depositor: info.sender.to_string(),
        partner_id: 0,
        message: message.clone(),
        deposit_with_message: true,
        dest_token: "".to_string(),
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
                
    let res = Response::new().add_messages(msgs)
        .add_event(Event::new("DepositFundsMessage"))
        .add_attribute("partner_id", partner_id.to_string())
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("sender", info.sender.to_string())
        .add_attribute("deposit_nonce", deposit_id.to_string())
        .add_attribute("src_token", src_token)
        .add_attribute("amount", amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id)
        .add_attribute("message", message.to_string());

	Ok(res)
}

pub fn relay(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    mut relay_input_data: RelayInputData,
    forwarder_router_address: String,
) -> Result<Response, ContractError> {
    let chain_id = CHAIN_ID.load(deps.storage)?;
    is_chain_unpaused_modifier(deps.as_ref(), &chain_id)?;

    if relay_input_data.amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    let relay_data = RelayData {
        relay_input_data: relay_input_data.clone(),
        contract_addr: env.contract.address.to_string(),
    };

    // check if the destination token is the native one
    let wrapped_native_token_addr = WRAPPED_NATIVE_TOKEN_ADDRESS.load(deps.storage)?;

    if is_native(&relay_input_data.dest_token) {
        relay_input_data.dest_token = wrapped_native_token_addr.clone();
    }

    // calculate the hash value of the message
    let hash = relay_data.get_abi_encoded_bytes();
    let mut hasher = sha3::Keccak256::new();
    hasher.input(hash.as_slice());

    let key = hasher.result().to_vec();

    // Check is message is already executed
    let executed = EXECUTE_RECORD.may_load(deps.storage, key.clone())?;
    if executed == Some(true) {
        return Err(ContractError::Custom { err: "this message has already been executed".to_string() })
    }

    EXECUTE_RECORD.save(deps.storage, key.clone(), &true)?;

    // pay the funds

    let mut msgs: Vec<CosmosMsg> = Vec::new();
    let funds = info.clone().funds;

    if relay_input_data.dest_token == wrapped_native_token_addr {
        let is_sufficient_funds = funds.clone()
            .iter()
            .find(|c| c.denom == NATIVE_DENOM)
            .map(|m| m.amount == relay_input_data.amount)
            .unwrap_or(false);

        if !is_sufficient_funds {
            return Err(ContractError::Custom { err: "invalid amount".to_string() });
        }

        let bank_msg = BankMsg::Send { 
            to_address: relay_input_data.recipient, 
            amount: funds,
        };

        msgs.push(bank_msg.into());
    } else {
        let token_addr = deps.api.addr_validate(relay_input_data.dest_token.as_str())?;
        
        let recipient = relay_input_data.recipient;
        let amount = relay_input_data.amount;

        let allow_msg = Cw20ExecuteMsg::IncreaseAllowance { 
            spender: env.contract.address.to_string(), 
            amount,
            expires: None, 
        };

        let msg1 = wasm_execute(token_addr.to_string(), &allow_msg,  vec![])?;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: recipient.clone(),
            amount,
        };

        let msg2: WasmMsg = wasm_execute(token_addr.to_string(), &transfer_msg, vec![])?;

        msgs.push(msg1.into());
        msgs.push(msg2.into());
    }

     // send fund paid event to router chain
     let src_chain_id = CHAIN_ID.load(deps.storage)?;

     let deposit_id = DEPOSIT_ID.load(deps.storage)?;
     DEPOSIT_ID.save(deps.storage, &(deposit_id + 1))?;

     let packet_msg = EventPacket::FundPaidEventPacket { 
        src_chain_id, 
        src_timestamp: env.block.time.seconds(), 
        contract: env.contract.address.to_string(), 
        event_nonce: deposit_id, 
        block_height: env.block.height, 
        message_hash: Binary(key.clone()), 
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

    Ok(Response::new().add_messages(msgs)
        .add_event(Event::new("FundsPaid"))
        .add_attribute("message_hash", String::from_utf8_lossy(key.as_slice()))
        .add_attribute("forwarder_router_address", forwarder_router_address)
        .add_attribute("forwarder", info.sender.to_string())
        .add_attribute("deposit_nonce", deposit_id.to_string()))
}

pub fn relay_with_message(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    mut relay_input_data: RelayInputDataMessage,
    forwarder_router_address: String,
) -> Result<Response, ContractError> {
    let chain_id = CHAIN_ID.load(deps.storage)?;
    is_chain_unpaused_modifier(deps.as_ref(), &chain_id)?;

    if relay_input_data.amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    // calculate the hash value of the message
    let relay_data = RelayDataMessage {
        relay_input_data: relay_input_data.clone(),
        contract_addr: env.contract.address.to_string(),
    };
    
    // check if the destination token is the native one
    let wrapped_native_token_addr = WRAPPED_NATIVE_TOKEN_ADDRESS.load(deps.storage)?;

    if is_native(&relay_input_data.dest_token) {
        relay_input_data.dest_token = wrapped_native_token_addr.clone();
    }

    // calculate the hash
    let hash = relay_data.get_abi_encoded_bytes();
    let mut hasher = sha3::Keccak256::new();
    hasher.input(hash.as_slice());

    let key = hasher.result().to_vec();

    // Check is message is already executed
    let executed = EXECUTE_RECORD.load(deps.storage, key.clone())?;
    if executed {
        return Err(ContractError::Custom { err: "this message has already been executed".to_string() })
    }
    EXECUTE_RECORD.save(deps.storage, key.clone(), &true)?;

    // pay the funds
    let mut msgs: Vec<CosmosMsg> = Vec::new();

    let funds = info.clone().funds;

    if relay_input_data.dest_token == wrapped_native_token_addr {
        let is_sufficient_funds = funds.clone()
            .iter()
            .find(|c| c.denom == NATIVE_DENOM)
            .map(|m| m.amount == relay_input_data.amount)
            .unwrap_or(false);

        if !is_sufficient_funds {
            return Err(ContractError::Custom { err: "invalid amount".to_string() });
        }

        let bank_msg = BankMsg::Send { 
            to_address: relay_input_data.recipient.clone(), 
            amount: funds,
        };

        msgs.push(bank_msg.into());
    } else {
        let token_addr = deps.api.addr_validate(relay_input_data.dest_token.as_str())?;
        
        let recipient = relay_input_data.recipient.clone();
        let amount = relay_input_data.amount;

        let allow_msg = Cw20ExecuteMsg::IncreaseAllowance { 
            spender: env.contract.address.to_string(), 
            amount,
            expires: None, 
        };

        let msg1 = wasm_execute(token_addr.to_string(), &allow_msg, vec![])?;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: recipient.clone(),
            amount,
        };

        let msg2: WasmMsg = wasm_execute(token_addr.to_string(), &transfer_msg, vec![])?;

        msgs.push(msg1.into());
        msgs.push(msg2.into());
    }

    // handle the message
    let handle_msg = HandlerMsg { 
        dest_token: relay_input_data.dest_token,
        amount: relay_input_data.amount,
        message: relay_input_data.message,
    };
    let handler_wasm_msg = wasm_execute(relay_input_data.recipient, &handle_msg, vec![])?;
    msgs.push(handler_wasm_msg.into());

    // send fund paid event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_id = DEPOSIT_ID.load(deps.storage)?;
    DEPOSIT_ID.save(deps.storage, &(deposit_id + 1))?;

    let packet_msg = EventPacket::FundPaidEventPacket { 
        src_chain_id, 
        src_timestamp: env.block.time.seconds(), 
        contract: env.contract.address.to_string(), 
        event_nonce: deposit_id, 
        block_height: env.block.height, 
        message_hash: Binary(key.clone()), 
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

    Ok(Response::new().add_messages(msgs)
        .add_event(Event::new("FundsPaid"))
        .add_attribute("message_hash", String::from_utf8(key).unwrap())
        .add_attribute("forwarder_router_address", forwarder_router_address)
        .add_attribute("forwarder", info.sender.to_string())
        .add_attribute("deposit_nonce", deposit_id.to_string()))
}

pub fn receive(
	deps: DepsMut,
    env: &Env,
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
    
    let mut msgs: Vec<CosmosMsg> = Vec::new();

    if let Ok(token_vec) = decode_result {
        if let Token::String(recipient) = &token_vec[0] {
            if let Token::Array(tokens) = &token_vec[1] {
                if let Token::Array(amount) = &token_vec[2] {
                    if tokens.len() == amount.len() {
                        for index in 1..tokens.len() {
                            if let Token::Address(token_addr) = tokens[index] {

                                if let Token::Uint(token_amount) = amount[index] {
                                    let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                                        owner: env.contract.address.to_string(),
                                        recipient: recipient.clone(),
                                        amount: Uint128::from(token_amount.as_u128()),
                                    };
                                
                                    let msg = wasm_execute(token_addr.to_string(), &transfer_msg, vec![])?;

                                    msgs.push(msg.into());
                                }

                            }
                        }

                        return Ok(Response::new().add_messages(msgs));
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
    deposit_id: Uint128,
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
            let allow_msg = Cw20ExecuteMsg::IncreaseAllowance { 
                spender: env.contract.address.to_string(), 
                amount: fee_amount,
                expires: None, 
            };
    
            let msg1 = wasm_execute(src_token.clone(), &allow_msg,  vec![])?;
    
            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: env.contract.address.to_string(),
                amount: fee_amount,
            };
    
            let msg2 = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
            
            msgs.push(msg1.into());
            msgs.push(msg2.into());
        }
    }

    // send deposit info update event to router chain
    let src_chain_id = CHAIN_ID.load(deps.storage)?;

    let deposit_nonce = DEPOSIT_ID.load(deps.storage)?;
    DEPOSIT_ID.save(deps.storage, &(deposit_nonce + 1))?;

    let packet_msg = EventPacket::DepositInfoUpdateEventPacket{
        src_chain_id,
        contract: env.contract.address.to_string(),
        src_token: src_token.clone(), 
        fee_amount, 
        deposit_id, 
        event_nonce: deposit_nonce.into(), 
        initiate_withdrawal, 
        depositor: info.sender.to_string(),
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

    Ok(Response::new().add_messages(msgs)
        .add_event(Event::new("DepositInfoUpdate"))
        .add_attribute("src_token", src_token)
        .add_attribute("fee_amount", fee_amount)
        .add_attribute("deposit_id", deposit_id)
        .add_attribute("deposit_nonce", deposit_nonce.to_string())
        .add_attribute("initiate_withdrawal", initiate_withdrawal.to_string())
        .add_attribute("depositor", info.sender.to_string()))
}

// update the allowed counterparty endpoint
fn update_counterparty_endpoint(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    endpoint: IbcEndpoint,
) -> Result<Response, ContractError> {
    cw_ownable::assert_owner(deps.storage, &info.sender)?;

    ALLOWED_COUNTERPARTY_ENDPOINT.save(deps.storage, &endpoint)?;

    Ok(Response::new()
        .add_attribute("action", "update_allowed_counterparty_endpoint")
        .add_attribute("channel_id", endpoint.channel_id)
        .add_attribute("port_id", endpoint.port_id)
    )
}

fn update_ownership(
    deps: DepsMut,
    env: Env,
    info: MessageInfo,
    action: cw_ownable::Action,
) -> Result<Response, ContractError> {
    let ownership = cw_ownable::update_ownership(deps, &env.block, &info.sender, action)?;
    
    Ok(Response::new().add_attributes(ownership.into_attributes()))
}

fn is_native(token: &String) -> bool {
    if token.as_str() == NATIVE {
        return true
    }

    false
}
