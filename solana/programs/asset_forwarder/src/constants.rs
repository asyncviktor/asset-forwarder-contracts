pub const MAX_TRANSFER_SIZE: u64 = 10_u64.pow(19);
pub const DISCRIMINATOR_SIZE: usize = 8;

// Assumed: zero address as chain's native address
pub const NATIVE_TOKEN: [u8; 32] = [0; 32];
pub const CHUNK_LIMIT: usize = 800;

pub const AUTHORITY: &[u8] = b"authority";
pub const EXECUTE_RECORD: &[u8] = b"execute_record";
pub const MESSAGE_SEND_EVENT_DATA: &[u8] = b"message_sent_event_data";
pub const ASSET_FORWARDER: &[u8] = b"asset_forwarder";

/// ROLE
pub const DEFAULT_ROLE_ADMIN: &[u8] = b"DEFAULT_ROLE_ADMIN"; // Only One DEFAULT_ROLE_ADMIN Will Exist, And Can't Be Revoked, But Can Be Transferred
pub const ADMIN: &[u8] = b"ADMIN";
pub const PAUSER: &[u8] = b"PAUSER"; // ROLE ADMIN CAN ASSIGN ROLE TO OTHER (PAUSER ROLE ADMIN SEED[PAUSER, ADMIN, User.Key])
pub const RESOURCE_SETTER: &[u8] = b"RESOURCE_SETTER"; // ROLE ADMIN CAN ASSIGN ROLE TO OTHER USER (RESOURCE_SETTER ROLE ADMIN SEED[RESOURCE_SETTER, ADMIN, User.Key])
pub const ACCOUNT_MANAGER: &[u8] = b"ACCOUNT_MANAGER"; // Manages external account

// PREFIXES: KEEPING PREFIX SMALLER LENGTH
pub const PACKET_SEED_PREFIX: &[u8] = b"PA_";
pub const I_RELAY_EXECUTION_SEED_PREFIX: &[u8] = b"RE_";
pub const CLAIM_MSG_HASH_SEED_PREFIX: &[u8] = b"MH_";

// PREFIXES: KEEPING PREFIX SMALLER LENGTH
pub const USER_ACCOUNT: &[u8] = b"UA_";
pub const USER_TOKEN_ACCOUNT: &[u8] = b"TA_";
