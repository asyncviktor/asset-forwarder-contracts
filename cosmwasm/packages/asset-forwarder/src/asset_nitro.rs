use cosmwasm_std::{Uint128, Binary};
use crate::access_control::{AccessControlExecuteMsg, AccessControlQueryMsg};
pub type Bytes = Vec<u8>;

use crate::{Deserialize, Serialize};
use schemars::JsonSchema;

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub struct InstantiateMsg {
    pub owner: String,
    pub chain_id: String,
    pub native_token_infos: Vec<WrappedNativeTokenInfo>,
    pub gateway_contract: String,
    pub router_middleware_base: String,
    pub channel_id: String,
    pub msg_handler: String,
    pub voyager_module_account: String,
    pub relayer_incentive: Uint128,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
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
    UpdateChannelId {
        channel_id: String,
    },
    AccessControl(AccessControlExecuteMsg),
    Pause {
        chains: Vec<String>,
    },
    Unpause {
        chains: Vec<String>,
    },
    UpdateRelayerIncentive {
        amount: Uint128,
    },
    UpdateWrappedAddresses {
        wrapped_addresses: Vec<WrappedNativeTokenInfo>
    },
    UpdateMiddleware {
        router_middleware_contract: String,
    }
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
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


#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub enum QueryMsg {
    Channel {},
    IsExecuted {
        message_hash: Binary,
    },
    AccessControl(AccessControlQueryMsg),
    IsPaused {
        chain_id: String,
    },
    PausedInfo {},
    WrappedAddress {
        token: String,
    },
    RelayerIncentive {},
    TokenDenom {
        token_addr: String,
    },
    Middleware {},
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub enum AcknowledgementMsg<S> {
    #[serde(rename = "result")]
    Ok(S),

    #[serde(rename = "error")]
    Err(String),
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub enum HandlerExecMsg {
    HandleMessage {
        dest_token: String,
        amount: Uint128,
        message: Binary,
    }
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub struct WrappedNativeTokenInfo {
    pub denom: String,
    pub wrapped_address: String,
    pub cw20_address: String,
}


#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub struct MigrateMsg {
}
