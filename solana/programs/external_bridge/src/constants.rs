// Assumed: zero address as chain's native address
pub const NATIVE_TOKEN: [u8; 32] = [0; 32];

pub const AUTHORITY: &[u8] = b"authority";
pub const EXECUTE_RECORD: &[u8] = b"execute_record";
pub const MESSAGE_SEND_EVENT_DATA: &[u8] = b"message_sent_event_data";
pub const EXTERNAL_BRIDGE: &[u8] = b"external_bridge";

/// ROLE
pub const ADMIN: &[u8] = b"ADMIN"; //ONLY_ADMIN_CAN_GRANT_ROLE
pub const PAUSER: &[u8] = b"PAUSER";
pub const RESOURCE_SETTER: &[u8] = b"RESOURCE_SETTER";
