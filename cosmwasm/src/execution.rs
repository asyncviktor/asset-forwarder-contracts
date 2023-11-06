
use cosmwasm_std::{
    DepsMut, Env, Event, MessageInfo, Response, Uint128, Uint256, WasmMsg, to_json_binary, CosmosMsg, Binary,
};

use crate::error::ContractError;
use router_wasm_bindings::types::NATIVE_DENOM;

use crate::modifiers::{
    is_chain_unpaused_modifier,
};

use crate::msg::{
    ExecuteMsg, RelayData, RelayInputData
};

use crate::state::{EXECUTE_RECORD, WRAPPED_NATIVE_TOKEN_ADDRESS, GATEWAY_CONTRACT, ROUTER_MIDDLEWARE_BASE};
use router_wasm_bindings::ethabi::{decode, ParamType, Token};

use cw20::Cw20ExecuteMsg;
use sha3::Digest;

pub fn handle_exec_msg(
    deps: DepsMut,
    env: Env,
    info: MessageInfo,
    msg: ExecuteMsg,
) -> Result<Response, ContractError> {
	match msg {
		ExecuteMsg::IDepositFunds {
			partner_id,
			dest_chain_id,
			recipient,
			amount,
            src_token,
		} => deposit_funds(
			deps,
			&env,
			&info,
			partner_id,
			dest_chain_id,
			recipient,
			amount,
            src_token,
		),
        ExecuteMsg::IRelay { 
            relay_data 
        } => relay(
            deps,
            &env,
            &info,
            relay_data,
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
		ExecuteMsg::UpdateOwnership(action) => update_ownership(deps, env, info, action),
	}
}

pub fn deposit_funds(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    partner_id: Uint256,
    dest_chain_id: String,
    recipient: String,
    amount: Uint128,
    src_token: String,
) -> Result<Response, ContractError> {
    is_chain_unpaused_modifier(deps.as_ref(), &dest_chain_id)?;

    let msgs: Vec<CosmosMsg>  = match src_token.as_str() {
        NATIVE_DENOM => {
            let is_sufficient_funds = info.funds
                .iter()
                .find(|c| c.denom == NATIVE_DENOM)
                .map(|m| m.amount == amount)
                .unwrap_or(false);

            if !is_sufficient_funds {
                return Err(ContractError::Custom { err: "insufficient funds".to_string() });
            }

            vec![]
        },
        token_addr => {
            deps.api.addr_validate(token_addr)?;
            
            let allow_msg = Cw20ExecuteMsg::IncreaseAllowance { 
                spender: env.contract.address.to_string(), 
                amount: amount,
                expires: None, 
            };

            let msg1 = WasmMsg::Execute { 
                contract_addr: String::from(token_addr), 
                msg: to_json_binary(&allow_msg)?, 
                funds: vec![],
            };

            let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
                owner: info.sender.to_string(),
                recipient: env.contract.address.to_string(),
                amount: amount,
            };

            let msg2: WasmMsg = WasmMsg::Execute { 
                contract_addr: String::from(token_addr), 
                msg: to_json_binary(&transfer_msg)?, 
                funds: vec![],
            };
            
            vec![msg1.into(), msg2.into()]
        }
    };

                
    let res = Response::new().add_messages(msgs)
        .add_event(Event::new("DepositFunds"))
        .add_attribute("recipient", recipient.to_string())
        .add_attribute("sender", info.sender.to_string())
        .add_attribute("token_addr", src_token)
        .add_attribute("amount", amount)
        .add_attribute("dest_chain_id", dest_chain_id);
	Ok(res)
}

pub fn relay(
	deps: DepsMut,
    env: &Env,
    info: &MessageInfo,
    relay_input_data: RelayInputData,
) -> Result<Response, ContractError> {

    let relay_data = RelayData {
        relay_input_data: relay_input_data.clone(),
        contract_addr: env.contract.address.to_string(),
    };

    let hash = relay_data.get_abi_encoded_bytes();
    let mut hasher = sha3::Keccak256::new();
    hasher.input(hash.as_slice());

    let key = hasher.result().to_vec();

    let executed = EXECUTE_RECORD.load(deps.storage, key.clone())?;
    if executed {
        return Err(ContractError::Custom { err: "this message has already been executed".to_string() })
    }
    EXECUTE_RECORD.save(deps.storage, key, &true)?;

    let token_addr = match relay_input_data.dest_token.as_str() {
        NATIVE_DENOM => {
            let addr = WRAPPED_NATIVE_TOKEN_ADDRESS.load(deps.storage)?;
            addr
        },
        dest_token_addr => {
            deps.api.addr_validate(dest_token_addr)?;
            String::from(dest_token_addr)
        }
    };

    let recipient = relay_input_data.recipient;
    let amount = relay_input_data.amount;

    let allow_msg = Cw20ExecuteMsg::IncreaseAllowance { 
        spender: env.contract.address.to_string(), 
        amount: amount,
        expires: None, 
    };

    let msg1 = WasmMsg::Execute { 
        contract_addr: token_addr.clone(), 
        msg: to_json_binary(&allow_msg)?, 
        funds: vec![],
    };

    let transfer_msg = Cw20ExecuteMsg::TransferFrom { 
        owner: info.sender.to_string(),
        recipient: recipient.clone(),
        amount: amount,
    };

    let msg2: WasmMsg = WasmMsg::Execute { 
        contract_addr: token_addr.clone(), 
        msg: to_json_binary(&transfer_msg)?, 
        funds: vec![],
    };

    Ok(Response::new().add_messages(vec![msg1, msg2])
        .add_event(Event::new("FundsPaid"))
        .add_attribute("recipient", recipient)
        .add_attribute("sender", info.sender.to_string())
        .add_attribute("address", token_addr)
        .add_attribute("amount", amount))
}

pub fn receive(
	deps: DepsMut,
    env: &Env,
    _info: &MessageInfo,
    request_sender: String,
    packet: Binary,
) -> Result<Response, ContractError> {
    let gateway_contract = GATEWAY_CONTRACT.load(deps.storage)?;
    if gateway_contract != env.contract.address.to_string() {
        return Err(ContractError::Custom { err: "unauthorized".to_string() });
    }

    let router_middleware_base = ROUTER_MIDDLEWARE_BASE.load(deps.storage)?;
    if router_middleware_base != request_sender {
        return Err(ContractError::Custom { err: "the request should come from router middleware".to_string() });
    }

    let decode_result = decode(&[ParamType::String, ParamType::Array(Box::new(ParamType::String)), ParamType::Array(Box::new(ParamType::Uint(256)))], packet.as_slice());
    
    let mut msgs = Vec::new();

    match decode_result {
        Ok(token_vec) => {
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
                                    
                                        let msg: WasmMsg = WasmMsg::Execute { 
                                            contract_addr: token_addr.to_string(), 
                                            msg: to_json_binary(&transfer_msg)?, 
                                            funds: vec![],
                                        };

                                        msgs.push(msg);
                                    }
                                }
                            }

                            return Ok(Response::new().add_messages(msgs));
                        }
                    }
                }
            }
        }
        Err(_) => {
            return Err(ContractError::Custom { err: "decoding of the packet fails".to_string() });
        }
    };

    Err(ContractError::Custom { err: "packet information is not correct".to_string() })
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