use cw_storage_plus::{Item, Map};
use cosmwasm_std::{Response, StdResult, Storage, Uint128};
use asset_forwarder_package::asset_nitro::EventPacket;
use cosmwasm_schema::cw_serde;

pub type Bytes = Vec<u8>;

pub const NONCE: Item<u64> = Item::new("nonce");

pub const GATEWAY_CONTRACT: Item<String> = Item::new("gateway_contract");

pub const ROUTER_MIDDLEWARE_BASE: Item<String> = Item::new("router_middleware_base");

pub const CHAIN_ID: Item<String> = Item::new("chain_id");
pub const IS_PAUSED: Item<bool> = Item::new("pause_config");
pub const IS_COMMUNITY_PAUSED_ENABLED: Item<bool> = Item::new("is_community_paused_enabled");

pub const EXECUTE_RECORD: Map<&str, bool> = Map::new("message_executed");
pub const CHANNEL_ID: Item<String> = Item::new("channel_id");

pub const DEPOSIT_NONCE: Item<u64> = Item::new("deposit_nonce");

pub const FORWARDER: Item<String> = Item::new("forwarder");
pub const FORWARDER_ROUTER_ADDRESS: Item<String> = Item::new("forwarder_router_address");
pub const MESSAGE_HASH: Item<Bytes> = Item::new("message_hash");

pub const SRC_CHAIN_ID: Item<String> = Item::new("src_chain_id");
pub const VOYAGER_MODULE_ACCOUNT: Item<String> = Item::new("voyager_module_account");

pub const IBC_RELAYER_INCENTIVE: Map<&str, Uint128> = Map::new("relayer_incentive");
pub const TOTAL_STAKE_AMOUNT: Item<Uint128> = Item::new("pause_stake_amount");
pub const PAUSE_STAKE_AMOUNT_MIN: Item<Uint128> = Item::new("pause_stake_amount_min");
pub const PAUSE_STAKE_AMOUNT_MAX: Item<Uint128> = Item::new("pause_stake_amount_max");

const IBC_TRANSFER_REPLY_STATE: Item<IbcTransferState> = Item::new("ibc_transfer_reply_state");
const AWAITING_IBC_TRANSFERS: Map<(&str, u64), IbcTransferState> =
    Map::new("awaiting_ibc_transfers");

pub const TOKEN_TRANSFER_CHANNELS: Map<&str, String> = Map::new("channel_ids");

pub const PAID_INFO: Map<&str, PaidInfo> = Map::new("paid_info");
pub const PACKET_STATUS: Map<u64, PacketInfo> = Map::new("pending_packet");

#[cw_serde]
pub enum PacketStatus {
    Pending = 1,
    Expired = 2,
    AckFailed = 3,
}
#[cw_serde]
pub struct PacketInfo {
    pub sequence: Option<u64>,
    pub channel: Option<String>,
    pub status: PacketStatus,
}
#[cw_serde]
pub struct PaidInfo {
    pub dest_token: String,
    pub dest_amount: String,
    pub denom: String,
    pub deposit_id: Uint128,
    pub recipient: String,
    pub incentive: Uint128,
}
#[cw_serde]
pub struct IbcTransferState {
    pub packet: EventPacket,
    pub channel: String,
    pub denom: String,
    pub amount: Uint128,
    pub local_fallback_address: String,
    pub is_event_packet: bool,
}

pub fn store_ibc_transfer_reply_state(
    storage: &mut dyn Storage,
    data: &IbcTransferState,
) -> StdResult<()> {
    IBC_TRANSFER_REPLY_STATE.save(storage, data)
}

pub fn load_ibc_transfer_reply_state(
    storage: &mut dyn Storage,
) -> StdResult<IbcTransferState> {
    let data = IBC_TRANSFER_REPLY_STATE.load(storage)?;
    IBC_TRANSFER_REPLY_STATE.remove(storage);

    Ok(data)
}

pub fn store_awaiting_ibc_transfer(
    storage: &mut dyn Storage,
    sequence: u64,
    data: &IbcTransferState,
) -> StdResult<()> {
    AWAITING_IBC_TRANSFERS.save(storage, (&data.channel, sequence), data)
}

pub fn load_and_remove_awaiting_ibc_transfer(
    storage: &mut dyn Storage,
    channel: &str,
    sequence: u64,
) -> StdResult<IbcTransferState> {
    let data = AWAITING_IBC_TRANSFERS.load(storage, (channel, sequence))?;
    AWAITING_IBC_TRANSFERS.remove(storage, (channel, sequence));

    Ok(data)
}
pub fn load_awaiting_ibc_transfer(
    storage: &mut dyn Storage,
    channel: &str,
    sequence: u64,
) -> StdResult<IbcTransferState> {
    let data = AWAITING_IBC_TRANSFERS.load(storage, (channel, sequence))?;

    Ok(data)
}

pub fn remove_awaiting_ibc_transfer(
    storage: &mut dyn Storage,
    channel: &str,
    sequence: u64,
) -> StdResult<Response> {
    AWAITING_IBC_TRANSFERS.remove(storage, (channel, sequence));

    Ok(Response::default())
}