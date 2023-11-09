use cosmwasm_schema::{cw_serde, QueryResponses};
use cosmwasm_std::{Uint128, Binary};
use cw_ownable::{cw_ownable_execute, cw_ownable_query};

pub type Bytes = Vec<u8>;


#[cw_serde]
pub struct InstantiateMsg {
    pub owner: String,
    pub chain_id: String,
    pub wrapped_native_token_address: String,
    pub gateway_contract: String,
    pub router_middleware_base: String,
}

#[cw_ownable_execute]
#[cw_serde]
pub enum ExecuteMsg {
    IDeposit {
        partner_id: u128,
        dest_chain_id: String,
        recipient: String,
        amount: Uint128,
        dest_amount: Uint128,
        src_token: String,
    },
    IDepositMessage {
        partner_id: u128,
        dest_chain_id: String,
        recipient: String,
        amount: Uint128,
        dest_amount: Uint128,
        src_token: String,
        message: Binary,
    },
    IRelay {
        relay_data: RelayInputData,
        forwarder_router_address: String,
    },    
    IRelayMessage {
        relay_data_message: RelayInputDataMessage,
        forwarder_router_address: String,
    },
    IReceive {
        src_chain_id: String,
        request_sender: String,
        packet: Binary,
    },
    IDepositInfoUpdate {
        src_token: String,
        fee_amount: Uint128,
        deposit_id: Uint128,
        initiate_withdrawal: bool,
    }
}

#[cw_serde]
pub enum EventPacket {
    FundDepositEventPacket {
        src_chain_id: String,
        src_timestamp: u64,
        contract: String,
        deposit_id: u64,
        block_height: u64,
        dest_chain_id: String,
        amount: String,
        dest_amount: String,
        src_token: String,
        recipient: String,
        depositor: String,
        partner_id: u64,
        message: Binary,
        deposit_with_message: bool,
        dest_token: String,
    },
    FundPaidEventPacket {
        src_chain_id: String,
        src_timestamp: u64,
        contract: String,
        event_nonce: u64,
        block_height: u64,
        message_hash: Binary,
        forwarder: String,
        forwarder_router_address: String,
        exec_data: Binary,
        exec_status: bool,
    },
    DepositInfoUpdateEventPacket {
        src_chain_id: String,
        contract: String,
        src_token: String,
        fee_amount: Uint128,
        deposit_id: Uint128,
        event_nonce: Uint128,
        initiate_withdrawal: bool,
        depositor: String,
    }
}


#[cw_ownable_query]
#[cw_serde]
#[derive(QueryResponses)]
pub enum QueryMsg {
    // #[returns(String)]
    // Vault {},
    // #[returns(IbcEndpoint)]
    // AllowedCounterpartyEndpoint {},
    // #[returns(Coin)]
    // BridgeFees {},
    // #[returns(bool)]
    // PauseParam {},
    // #[returns(IbcEndpoint)]
    // Channel {},
    // #[returns(String)]
    // ASM {},
}

#[cw_serde]
pub enum AcknowledgementMsg<S> {
    #[serde(rename = "result")]
    Ok(S),

    #[serde(rename = "error")]
    Err(String),
}

#[cw_serde]
pub struct HandlerMsg {
    pub dest_token: String,
    pub amount: Uint128,
    pub message: Binary,
}

#[cw_serde]
pub struct RelayInputData {
    pub dest_token: String,
    pub amount: Uint128,
    pub src_chain_id: String,
    pub deposit_id: String,
    pub recipient: String,
    pub depositor: String,
}

#[cw_serde]
pub struct RelayInputDataMessage {
    pub dest_token: String,
    pub amount: Uint128,
    pub src_chain_id: String,
    pub deposit_id: String,
    pub recipient: String,
    pub depositor: String,
    pub message: Binary,
}

#[cw_serde]
pub struct RelayData {
    pub relay_input_data: RelayInputData,
    pub contract_addr: String,
}

impl RelayData {
    pub fn get_abi_encoded_bytes(&self) -> Bytes {
        let mut bytes: Bytes = vec![];
        bytes.append(&mut self.relay_input_data.amount.u128().to_be_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.src_chain_id.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.deposit_id.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.dest_token.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.recipient.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.depositor.as_bytes().to_vec());
        bytes.append(&mut self.contract_addr.as_bytes().to_vec());

        return bytes;
    }
}

#[cw_serde]
pub struct RelayDataMessage {
    pub relay_input_data: RelayInputDataMessage,
    pub contract_addr: String,
}

impl RelayDataMessage {
    pub fn get_abi_encoded_bytes(&self) -> Bytes {
        let mut bytes: Bytes = vec![];
        bytes.append(&mut self.relay_input_data.amount.u128().to_be_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.src_chain_id.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.deposit_id.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.dest_token.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.recipient.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.depositor.as_bytes().to_vec());
        bytes.append(&mut self.contract_addr.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.message.clone().into());

        return bytes;
    }
}
