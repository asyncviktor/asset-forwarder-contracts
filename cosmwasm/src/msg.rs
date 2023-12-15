use cosmwasm_schema::{cw_serde, QueryResponses};
use cosmwasm_std::{Uint128, Binary, IbcEndpoint};
use cw_ownable::{cw_ownable_execute, cw_ownable_query};

pub type Bytes = Vec<u8>;


#[cw_serde]
pub struct InstantiateMsg {
    pub owner: String,
    pub chain_id: String,
    pub wrapped_native_token_address: String,
    pub gateway_contract: String,
    pub router_middleware_base: String,
    pub allowed_counterparty_endpoint: IbcEndpoint,
    pub msg_handler: String,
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
        dest_token: String,
    },
    IDepositMessage {
        partner_id: u128,
        dest_chain_id: String,
        recipient: String,
        amount: Uint128,
        dest_amount: Uint128,
        src_token: String,
        dest_token: String,
        message: Binary,
    },
    IRelay {
        dest_token: String,
        amount: Uint128,
        src_chain_id: String,
        deposit_id: Uint128,
        recipient: String,
        forwarder_router_address: String,
    },    
    IRelayMessage {
        dest_token: String,
        amount: Uint128,
        src_chain_id: String,
        deposit_id: Uint128,
        recipient: String,
        message: Binary,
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
        deposit_id: u64,
        initiate_withdrawal: bool,
    },
    UpdateCounterpartyEndpoint {
        endpoint: IbcEndpoint
    },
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
        recipient: Binary,
        depositor: String,
        partner_id: u64,
        message: Binary,
        deposit_with_message: bool,
        dest_token: Binary,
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
        fee_amount: String,
        deposit_id: u64,
        event_nonce: u64,
        initiate_withdrawal: bool,
        depositor: String,
        src_timestamp: u64,
        block_height: u64,
    }
}


#[cw_ownable_query]
#[cw_serde]
#[derive(QueryResponses)]
pub enum QueryMsg {
    #[returns(IbcEndpoint)]
    AllowedCounterpartyEndpoint {},
    #[returns(IbcEndpoint)]
    Channel {},
    #[returns(bool)]
    IsExecuted {
        message_hash: Binary,
    },
}

#[cw_serde]
pub enum AcknowledgementMsg<S> {
    #[serde(rename = "result")]
    Ok(S),

    #[serde(rename = "error")]
    Err(String),
}

#[cw_serde]
pub enum HandlerExecMsg {
    HandlerMsg {
        dest_token: String,
        amount: Uint128,
        message: Binary,
    }
}

#[cw_serde]
pub struct MigrateMsg {
}
