use cw_storage_plus::{Item, Map};
use cosmwasm_std::{IbcEndpoint, Uint128};

pub type Bytes = Vec<u8>;

pub const NONCE: Item<u64> = Item::new("nonce");

pub const GATEWAY_CONTRACT: Item<String> = Item::new("gateway_contract");
pub const WRAPPED_NATIVE_TOKEN_ADDRESS: Item<String> = Item::new("wrapped_native_token_address");
pub const ROUTER_MIDDLEWARE_BASE: Item<String> = Item::new("router_middleware_base");

pub const CHAIN_ID: Item<String> = Item::new("chain_id");
pub const PAUSE: Map<&str, bool> = Map::new("pause_config");

pub const EXECUTE_RECORD: Map<&str, bool> = Map::new("message_executed");
pub const ALLOWED_COUNTERPARTY_ENDPOINT: Item<IbcEndpoint> = Item::new("allowed_counterparty_endpoint");
pub const CHANNEL_ID: Item<String> = Item::new("ibc_channel_id");

pub const DEPOSIT_NONCE: Item<u64> = Item::new("deposit_nonce");

pub const CHANNEL_INFO : Item<IbcEndpoint> = Item::new("channel_info");
pub const MESSAGE_HANDLER: Item<String> = Item::new("message_handler");

pub const FORWARDER: Item<String> = Item::new("forwarder");
pub const FORWARDER_ROUTER_ADDRESS: Item<String> = Item::new("forwarder_router_address");
pub const MESSAGE_HASH: Item<Bytes> = Item::new("message_hash");

pub const DEPOSIT_ID: Item<Uint128> = Item::new("deposit_id");
pub const DEST_TOKEN: Item<String> = Item::new("dest_token");
pub const DEST_AMOUNT: Item<Uint128> = Item::new("dest_amount");



