pub const MAX_TRANSFER_SIZE: u64 = 10_u64.pow(19);

// Assumed: zero address as chain's native address
pub const NATIVE_TOKEN: [u8; 32] = [0; 32];
pub const CHUNK_LIMIT: usize = 800;

pub const AUTHORITY: &[u8] = b"authority";
pub const EXECUTE_RECORD: &[u8] = b"execute_record";
pub const MESSAGE_SEND_EVENT_DATA: &[u8] = b"message_sent_event_data";
pub const ASSET_FORWARDER: &[u8] = b"asset_forwarder";

/// ROLE
pub const ADMIN: &[u8] = b"ADMIN"; //ONLY_ADMIN_CAN_GRANT_ROLE
pub const PAUSER: &[u8] = b"PAUSER";
pub const RESOURCE_SETTER: &[u8] = b"RESOURCE_SETTER";

// PREFIXES: KEEPING PREFIX SMALLER LENGTH
pub const PACKET_SEED_PREFIX: &[u8] = b"PA_";
pub const I_RELAY_EXECUTION_SEED_PREFIX: &[u8] = b"RE_";
pub const CLAIM_MSG_HASH_SEED_PREFIX: &[u8] = b"MH_";
