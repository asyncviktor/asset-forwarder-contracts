pub const MAX_TRANSFER_SIZE: u128 = 10_u128.pow(36);

pub const ADMIN_ROLE: &[u8] = b"ADMIN_ROLE";
pub const PAUSER_ROLE: &[u8] = b"PAUSER_ROLE";
pub const RESOURCE_SETTER: &[u8] = b"RESOURCE_SETTER";
pub const NATIVE_TOKEN: [u8; 32] = [
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
];

pub const CONTRACT_NAME: &str = "Asset Forwarder";
pub const VERSION: &str = "1.0.0";
