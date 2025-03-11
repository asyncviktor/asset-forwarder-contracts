use cosmwasm_std::{Uint128, Binary, Addr};
use crate::access_control::{AccessControlExecuteMsg, AccessControlQueryMsg};
use ibc_tracking::msg::IBCLifecycleComplete;

pub type Bytes = Vec<u8>;

use crate::{Deserialize, Serialize};
use schemars::JsonSchema;
use cosmwasm_schema::cw_serde;

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub struct InstantiateMsg {
    pub owner: String,
    pub config: Config,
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
        depositor: Option<String>,
        max_relayer_fee: Option<Uint128>,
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
        depositor: Option<String>,
        max_relayer_fee: Option<Uint128>,
    },
    IRelay {
        dest_token: String,
        amount: Uint128,
        src_chain_id: String,
        deposit_id: Uint128,
        recipient: String,
        forwarder_router_address: String,
        max_relayer_fee: Option<Uint128>,
    },    
    IRelayMessage {
        dest_token: String,
        amount: Uint128,
        src_chain_id: String,
        deposit_id: Uint128,
        recipient: String,
        message: Binary,
        forwarder_router_address: String,
        max_relayer_fee: Option<Uint128>,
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
        depositor: Option<String>,
        initiate_withdrawal: bool,
        max_relayer_fee: Option<Uint128>,
    },
    WithdrawStakeAmount {},
    SendPendingEvent {
        nonce: u64,
    },
    AccessControl(AccessControlExecuteMsg),
    Pause { },
    Unpause { },
    ToggleCommunityPause { },
    UpdateRelayerIncentive {
        denom: String,
        amount: Uint128,
    },
    UpdateChannel {
        prefix: String,
        channel: String,
    },
    UpdateConfig {
        config: Config,
    },
    Rescue {
        token: String,
        recipient: Addr,
        amount: Uint128,
    },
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
    IsExecuted {
        message_hash: Binary,
    },
    AccessControl(AccessControlQueryMsg),
    IsPaused {},
    IsCommunityPausedEnabled {},
    RelayerIncentive {
        denom: String,
    },
    TotalStakeAmount {},
    TransferChannel {
        prefix: String,
    },
    PacketStatus {
        nonce: u64,
    },
    Config {},
    LatestDepositNonce {},
    QueryAllPendingNonces {},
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
        message: Binary,
    }
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub struct MigrateMsg {
}


#[cw_serde]
pub enum SudoMsg {
    #[serde(rename = "ibc_lifecycle_complete")]
    IBCLifecycleComplete(IBCLifecycleComplete),
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq, JsonSchema)]
#[serde(rename_all = "snake_case")]
pub struct Config {
    pub chain_id: String,
    pub router_middleware_base: Addr,
    pub gateway_contract: Addr,
    pub voyager_module_account: String,
    pub pause_stake_amount_min: Uint128,
    pub pause_stake_amount_max: Uint128,
    pub packet_lifetime: u64,
    pub native_denom: String,
    pub prefix: String,
}