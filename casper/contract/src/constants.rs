pub mod contract {
    pub const PACKAGE_NAME: &str = "package_name_asset_forwarder";
    pub const ACCESS_UREF: &str = "access_uref_asset_forwarder";
    pub const VERSION_KEY: &str = "contract_version_asset_forwarder";
    pub const CONTRACT_NAME: &str = "contract_hash_asset_forwarder";
}

pub mod init {
    pub const ENTRYPOINT: &str = "init";
    pub const INSTALLER: &str = "installer";
}

pub const IS_PAUSED: &str = "is_paused";
pub const INITIALIZED: &str = "initialized";
pub const I_DEPOSIT_ENTRYPOINT: &str = "i_deposit";
pub const I_DEPOSIT_WITH_MESSAGE_ENTRYPOINT: &str = "i_deposit_with_message";
pub const I_RELAY_ENTRYPOINT: &str = "i_relay";
pub const I_RELAY_WITH_MESSAGE_ENTRYPOINT: &str = "i_relay_with_message";
pub const I_RECEIVE_ENTRYPOINT: &str = "i_receive";
pub const TRANSFER_FROM_ENTRYPOINT: &str = "transfer_from";
pub const GET_EXECUTE_RECORD_ENTRYPOINT: &str = "get_execute_record";

pub const ARG_GATEWAY_CONTRACT: &str = "gateway_contract";
pub const ARG_TOKEN_MESSENGER: &str = "token_messenger";
pub const ARG_USDC_ADDRESS: &str = "usdc_address";
pub const ARG_ROUTER_MIDDLEWARE: &str = "router_middleware";
pub const ARG_MIN_GAS_THRESHOLD: &str = "min_gas_threshold";

pub const GATEWAY_CONTRACT_KEY: &str = "gateway_contract";
pub const TOKEN_MESSENGER_KEY: &str = "token_messenger";
pub const USDC_ADDRESS_KEY: &str = "usdc_address";
pub const ROUTER_MIDDLEWARE_KEY: &str = "router_middleware";
pub const MIN_GAS_THRESHOLD_KEY: &str = "min_gas_threshold";
pub const DEPOSIT_NONCE_KEY: &str = "deposit_nonce";
pub const EXECUTE_RECORD_KEY: &str = "execute_record";

pub const OWNER: &str = "owner";
pub const EVENT_NONCE_KEY: &str = "event_nonce";
pub const CHAIN_ID_KEY: &str = "chain_id";
pub const STATE_VALSET_NONCE_KEY: &str = "state_valset_nonce";
pub const VALIDATORS_KEY: &str = "validators";
pub const POWERS_KEY: &str = "powers";
pub const CURRENT_VERSION_KEY: &str = "current_version";
pub const LAST_VALSET_CHECKPOINT_KEY: &str = "last_valset_checkpoint";
pub const NONCE_EXECUTED_KEY: &str = "nonce_executed";
pub const ACK_NONCE_EXECUTED_KEY: &str = "ack_nonce_executed";
pub const CONTRACT_PURSE: &str = "contract_purse";
pub const ISEND_DEFAULT_FEES_KEY: &str = "isend_default_fees";
pub const DEST_DETAILS_KEY: &str = "dest_details";
pub const ADMIN_ROLE: &[u8] = b"";
pub const PAUSER_ROLE: &[u8] = b"PAUSER_ROLE";
pub const RESOURCE_SETTER: &[u8] = b"RESOURCE_SETTER";
pub const EVENTS: &str = "events";

pub const MAX_TRANSFER_SIZE: u128 = 1000000;
