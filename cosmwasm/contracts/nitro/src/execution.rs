
use std::vec;
use std::str;

use cosmwasm_std::{
    DepsMut, Env, Event, MessageInfo, Response, Uint128, WasmMsg, Binary, BankMsg, wasm_execute, SubMsg, Coin,
};

use crate::error::ContractError;

use crate::modifiers::{
    is_chain_unpaused_modifier, is_chain_paused_modifier,   
};

use crate::state::{
    EXECUTE_RECORD, NATIVE_TOKEN_INFO_MP, GATEWAY_CONTRACT, ROUTER_MIDDLEWARE_BASE, CHAIN_ID, DEPOSIT_NONCE, RELAYER_INCENTIVE,
    CHANNEL_ID, MESSAGE_HANDLER, FORWARDER, FORWARDER_ROUTER_ADDRESS, MESSAGE_HASH, PAUSE, DEST_AMOUNT, DEST_TOKEN, DEPOSIT_ID, SRC_CHAIN_ID, 
    VOYAGER_MODULE_ACCOUNT, INCENTIVE, DENOM_MP,
};

use crate::reply::HANDLER_DISPATCH_ID;
use crate::helper::pay_amount;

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
    ExecuteMsg, EventPacket, HandlerExecMsg, WrappedNativeTokenInfo,
};
use ibc_tracking::msg::MsgTransfer;

pub const PACKET_LIFETIME: u64 = 60 * 60;
pub const MAX_TRANSFER_SIZE: u128 = 2 << 119;
pub const NATIVE: &str = "native";
pub const NATIVE_DENOM: &str = "uosmo";
pub const TRANSFER_PORT: &str = "transfer";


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
        ExecuteMsg::UpdateChannelId { 
            channel_id 
        } => update_channel_id(
            deps,
            env,
            info,
            channel_id,
        ),
        ExecuteMsg::Pause { chains } => pause_chain(deps, env, info, chains),
        ExecuteMsg::Unpause { chains } => unpause_chain(deps, env, info, chains),
        ExecuteMsg::AccessControl(ac_msg) => access_manage(deps, info.sender.to_string(), ac_msg),
        ExecuteMsg::UpdateRelayerIncentive { amount } => update_relayer_incentive(deps, env, info, amount),
        ExecuteMsg::UpdateWrappedAddresses {
            wrapped_addresses,
        } => update_wrapped_addresses(deps, env, info, wrapped_addresses),
        ExecuteMsg::UpdateMiddleware { router_middleware_contract } => update_middleware_contract(deps, env, info, router_middleware_contract),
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

    let mut msgs: Vec<SubMsg> = Vec::new();

    let relayer_incentive = RELAYER_INCENTIVE.load(deps.storage)?;

    let transfer_amount = pay_amount(&info, NATIVE_DENOM);
    let mut incentive = transfer_amount;

    if is_native(&src_token) {
        if transfer_amount < amount + relayer_incentive {
            return Err(ContractError::Custom { err: format!("Funds mismatch src_token: {:?}, transfer_amount: {:?}, required_amount: {:?}", src_token, transfer_amount, amount + relayer_incentive)});
        }

        incentive -= amount;

        let token_info = NATIVE_TOKEN_INFO_MP.load(deps.storage, &src_token)?;

        let wasm_msg = wasm_execute(token_info.0, &Wrap {}, vec![Coin{ denom: NATIVE_DENOM.to_string(), amount}])?;
        src_token = token_info.1;

        msgs.push(SubMsg::new(wasm_msg));
    } else if is_ibc(&src_token) {
        if transfer_amount < relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
        }

        let ibc_transfer_amount = pay_amount(&info, &src_token);
        if ibc_transfer_amount != amount {
            return Err(ContractError::Custom { err: "insufficient ibc funds".to_string() });
        }

        let token_info = NATIVE_TOKEN_INFO_MP.load(deps.storage, &src_token)?;

        let wasm_msg = wasm_execute(token_info.0, &Wrap {}, vec![Coin{ denom: src_token, amount:ibc_transfer_amount}])?;
        src_token = token_info.1;

        msgs.push(SubMsg::new(wasm_msg));
    } else {
        if transfer_amount < relayer_incentive {
            return Err(ContractError::Custom { err: format!("Funds mismatch. transfer_amount: {:?}, required_amount: {:?}", transfer_amount, relayer_incentive)});
        }

        deps.api.addr_validate(src_token.as_str())?;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: env.contract.address.to_string(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
        
        msgs.push(SubMsg::new(msg));

    }

    // Send incentive amount to the contract
    let bank_msg = BankMsg::Send { 
        to_address: env.contract.address.to_string(), 
        amount: vec![Coin { denom: NATIVE_DENOM.to_string(), amount: incentive}],
    };

    msgs.push(SubMsg::new(bank_msg));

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

    let memo = serde_json_wasm::to_string(&packet_msg)
        .map_err(|_e| ContractError::InvalidMemo {})?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage)?;

    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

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

    msgs.push(SubMsg::new(ibc_transfer));

    let event = Event::new("FundsDeposited")
        .add_attribute("partner_id", partner_id.to_string())
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("depositor", info.sender.to_string())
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
    mut src_token: String,
    dest_token: String,
    message: Binary,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref(), &dest_chain_id)?;

    if amount > Uint128::from(MAX_TRANSFER_SIZE) {
        return Err(ContractError::Custom { err: "amount too large".to_string() });
    }

    let mut msgs: Vec<SubMsg> = Vec::new();

    let relayer_incentive = RELAYER_INCENTIVE.load(deps.storage)?;

    let transfer_amount = pay_amount(&info, NATIVE_DENOM);
    let mut incentive = transfer_amount;

    if is_native(&src_token) {
        if transfer_amount < amount + relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        incentive -= amount;

        let token_info  = NATIVE_TOKEN_INFO_MP.load(deps.storage, &src_token)?;

        let wasm_msg = wasm_execute(token_info.0, &Wrap {}, info.clone().funds)?;
        src_token = token_info.1;

        msgs.push(SubMsg::new(wasm_msg));
    } else if is_ibc(&src_token) {
        if transfer_amount < relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
        }

        let ibc_transfer_amount = pay_amount(&info, &src_token);
        if ibc_transfer_amount != amount {
            return Err(ContractError::Custom { err: "insufficient ibc funds".to_string() });
        }

        let token_info = NATIVE_TOKEN_INFO_MP.load(deps.storage, &src_token)?;

        let wasm_msg = wasm_execute(token_info.0, &Wrap {}, vec![Coin{ denom: src_token, amount:ibc_transfer_amount}])?;
        src_token = token_info.1;

        msgs.push(SubMsg::new(wasm_msg));
    } else {
        if transfer_amount < relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        deps.api.addr_validate(src_token.as_str())?;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: env.contract.address.to_string(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(src_token.clone(), &transfer_msg, vec![])?;
        
        msgs.push(SubMsg::new(msg));
    }
    
    // Send incentive amount to the contract
    let bank_msg = BankMsg::Send { 
        to_address: env.contract.address.to_string(), 
        amount: vec![Coin { denom: NATIVE_DENOM.to_string(), amount: incentive}],
    };

    msgs.push(SubMsg::new(bank_msg));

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

    let memo = serde_json_wasm::to_string(&packet_msg)
        .map_err(|_e| ContractError::InvalidMemo {})?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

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

    msgs.push(SubMsg::new(ibc_transfer));

    let msg_str = str::from_utf8(message.as_slice()).unwrap();

    let event = Event::new("FundsDepositedWithMessage")
        .add_attribute("partner_id", partner_id.to_string())
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("depositor", info.sender.to_string())
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("src_token", src_token)
        .add_attribute("amount", amount)
        .add_attribute("dest_amount", dest_amount)
        .add_attribute("dest_chain_id", dest_chain_id)
        .add_attribute("dest_token", dest_token)
        .add_attribute("message", msg_str);
    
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
    let mut msgs: Vec<SubMsg> = Vec::new();
    let relayer_incentive = RELAYER_INCENTIVE.load(deps.storage)?;

    let transfer_amount = pay_amount(&info, NATIVE_DENOM);
    let mut incentive = transfer_amount;

    let denom_data = DENOM_MP.may_load(deps.storage, &dest_token)?;

    if let Some(denom) = denom_data {
        if is_native(&denom) {
            if transfer_amount < amount + relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient funds".to_string() });
            }

            incentive -= amount;

            let bank_msg = BankMsg::Send { 
                to_address: recipient, 
                amount: vec![Coin{ denom: NATIVE_DENOM.to_string(), amount}],
            };

            msgs.push(SubMsg::new(bank_msg));
        } else if is_ibc(&denom) {
            if transfer_amount < relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
            }

            let ibc_transfer_amount = pay_amount(&info, &denom);
            if ibc_transfer_amount != amount {
                return Err(ContractError::Custom { err: "insufficient ibc funds".to_string() });
            }

            let bank_msg = BankMsg::Send { 
                to_address: recipient, 
                amount: vec![Coin{ denom: denom.clone(), amount}],
            };

            msgs.push(SubMsg::new(bank_msg));
        } else {
            return Err(ContractError::Custom { err: "invalid destination token".to_string() })
        }
    } else {
        if transfer_amount < relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

        let token_addr = deps.api.addr_validate(dest_token.as_str())?;
        
        let recipient = recipient;
        let amount = amount;

        let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
            owner: info.sender.to_string(),
            recipient: recipient.clone(),
            amount,
        };

        let msg: WasmMsg = wasm_execute(token_addr.to_string(), &transfer_msg, vec![])?;

        msgs.push(SubMsg::new(msg));
    }
    
    // Send incentive amount to the contract
    let bank_msg = BankMsg::Send { 
        to_address: env.contract.address.to_string(), 
        amount: vec![Coin { denom: NATIVE_DENOM.to_string(), amount: incentive}],
    };

    msgs.push(SubMsg::new(bank_msg));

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

    let memo = serde_json_wasm::to_string(&packet_msg)
        .map_err(|_e| ContractError::InvalidMemo {})?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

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

    msgs.push(SubMsg::new(ibc_transfer));

    let event = Event::new("FundsPaid")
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

    let relayer_incentive = RELAYER_INCENTIVE.load(deps.storage)?;

    let transfer_amount = pay_amount(&info, NATIVE_DENOM);
    let mut incentive = transfer_amount;

    let denom_data = DENOM_MP.may_load(deps.storage, &dest_token)?;

    if let Some(denom) = denom_data {
        if is_native(&denom) {
            if transfer_amount < amount + relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient funds".to_string() });
            }
    
            incentive -= amount;
    
            let bank_msg = BankMsg::Send { 
                to_address: recipient.clone(), 
                amount: vec![Coin{ denom: NATIVE_DENOM.to_string(), amount}],
            };
    
            msgs.push(SubMsg::new(bank_msg));
        } else if is_ibc(&denom) {
            if transfer_amount < relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
            }
    
            let ibc_transfer_amount = pay_amount(&info, &denom);
            if ibc_transfer_amount != amount {
                return Err(ContractError::Custom { err: "insufficient ibc funds".to_string() });
            }
    
            let bank_msg = BankMsg::Send { 
                to_address: recipient, 
                amount: vec![Coin{ denom: denom.clone(), amount}],
            };
    
            msgs.push(SubMsg::new(bank_msg));
        } else {
            return Err(ContractError::Custom { err: "invalid destination token".to_string() })
        }
    } else {
        if transfer_amount < relayer_incentive {
            return Err(ContractError::Custom { err: "insufficient funds".to_string() });
        }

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

    // Send incentive amount to the contract
    let bank_msg = BankMsg::Send { 
        to_address: env.contract.address.to_string(), 
        amount: vec![Coin { denom: NATIVE_DENOM.to_string(), amount: incentive}],
    };

    msgs.push(SubMsg::new(bank_msg));

    FORWARDER.save(deps.storage, &info.sender.to_string())?; 
    FORWARDER_ROUTER_ADDRESS.save(deps.storage, &forwarder_router_address)?;
    MESSAGE_HASH.save(deps.storage, &message_hash)?;

    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;
    DEPOSIT_NONCE.save(deps.storage, &(deposit_nonce + 1))?;
    
    DEPOSIT_ID.save(deps.storage, &deposit_id)?;
    DEST_TOKEN.save(deps.storage, &dest_token.clone())?;
    DEST_AMOUNT.save(deps.storage, &amount.clone())?;
    SRC_CHAIN_ID.save(deps.storage, &src_chain_id)?;
    INCENTIVE.save(deps.storage, &incentive)?;

    // handle the message
    let msg_handler = MESSAGE_HANDLER.load(deps.storage)?;
    let handle_msg = HandlerExecMsg::HandlerMsg { 
        dest_token,
        amount,
        message,
    };
    let handler_wasm_msg = wasm_execute(msg_handler, &handle_msg, vec![])?;
    let submsg = SubMsg::reply_on_success(handler_wasm_msg, HANDLER_DISPATCH_ID);

    msgs.push(submsg);
    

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
    let mut msgs: Vec<SubMsg> = Vec::new();

    let transfer_amount = pay_amount(&info, NATIVE_DENOM);

    let mut incentive = transfer_amount;
    let relayer_incentive = RELAYER_INCENTIVE.load(deps.storage)?;

    if initiate_withdrawal {
        fee_amount = Uint128::zero();
    } else {
        if fee_amount > Uint128::from(MAX_TRANSFER_SIZE) {
            return Err(ContractError::Custom { err: "amount too large".to_string() });
        }

        if is_native(&src_token) {
            if transfer_amount < fee_amount + relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient funds".to_string() });
            }
    
            incentive -= fee_amount;

            let token_info  = NATIVE_TOKEN_INFO_MP.load(deps.storage, &src_token)?;
    
            let wasm_msg = wasm_execute(token_info.0, &Wrap {}, vec![Coin{ denom: NATIVE_DENOM.to_string(), amount: fee_amount}])?;
            msgs.push(SubMsg::new(wasm_msg));
    
            src_token = token_info.1;
        } else if is_ibc(&src_token) {
            if transfer_amount < relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient relayer incentive".to_string() });
            }
    
            let ibc_transfer_amount = pay_amount(&info, &src_token);
            if ibc_transfer_amount != fee_amount {
                return Err(ContractError::Custom { err: "insufficient ibc funds".to_string() });
            }
    
            let token_info = NATIVE_TOKEN_INFO_MP.load(deps.storage, &src_token)?;
    
            let wasm_msg = wasm_execute(token_info.0, &Wrap {}, vec![Coin{ denom: src_token, amount:fee_amount}])?;
            src_token = token_info.1;
    
            msgs.push(SubMsg::new(wasm_msg));
        } else {
            if transfer_amount < relayer_incentive {
                return Err(ContractError::Custom { err: "insufficient funds".to_string() });
            }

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

    let memo = serde_json_wasm::to_string(&packet_msg)
        .map_err(|_e| ContractError::InvalidMemo {})?;

    // load channel_id, which was stored at ibc_channel_connect()
    let channel_id = CHANNEL_ID.load(deps.storage).or_else(|_| {
        Err(ContractError::Custom { err: "channel_id not found".to_string() })
    })?;

    let receiver = VOYAGER_MODULE_ACCOUNT.load(deps.storage)?;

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

    msgs.push(SubMsg::new(ibc_transfer));

    let event = Event::new("DepositInfoUpdate")
        .add_attribute("src_token", src_token)
        .add_attribute("fee_amount", fee_amount)
        .add_attribute("deposit_id", deposit_id.to_string())
        .add_attribute("event_nonce", deposit_nonce.to_string())
        .add_attribute("initiate_withdrawal", initiate_withdrawal.to_string())
        .add_attribute("depositor", info.sender.to_string());

    Ok(Response::new().add_submessages(msgs)
        .add_event(event))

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

fn is_native(token: &String) -> bool {
    if token.as_str() == NATIVE {
        return true
    }

    false
}

fn is_ibc(token: &String) -> bool {
    if token.starts_with("ibc/") {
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

pub fn update_relayer_incentive(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    amount: Uint128,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;

    RELAYER_INCENTIVE.save(deps.storage, &amount)?;

    let res = Response::new()
        .add_attribute("action", "Update_relayer_incentive");

    Ok(res)
}

fn update_wrapped_addresses(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    wrapped_addresses: Vec<WrappedNativeTokenInfo>,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;
    
    for i in 0..wrapped_addresses.len() {
        NATIVE_TOKEN_INFO_MP.save(
            deps.storage,
            &wrapped_addresses[i].denom,
            &(wrapped_addresses[i].clone().wrapped_address, wrapped_addresses[i].clone().cw20_address),
        )?;

        DENOM_MP.save(
            deps.storage,
            &wrapped_addresses[i].cw20_address,
            &wrapped_addresses[i].denom,
        )?;
    }

    Ok(Response::new()
        .add_attribute("action", "UpdateWrappedAddresses"))
}

fn update_middleware_contract(
    deps: DepsMut,
    _env: Env,
    info: MessageInfo,
    router_middleware_contract: String,
) -> Result<Response, ContractError> {
    has_default_admin_role_modifier(deps.as_ref(), &info)?;

    ROUTER_MIDDLEWARE_BASE.save(deps.storage, &router_middleware_contract)?;

    Ok(Response::new()
        .add_attribute("action", "UpdateConfig"))
}