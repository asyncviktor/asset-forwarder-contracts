use near_sdk::Gas;

pub const CONTRACT_NAME: &str = "AssetForwarder";
pub const CONTRACT_VERSION: &str = "1.0.0";
pub const MAX_TRANSFER_SIZE: u128 = 10_u128.pow(36);

pub const ADMIN_ROLE: &[u8] = b"";
pub const RESOURCE_SETTER: &[u8] = b"RESOURCE_SETTER";
pub const PAUSER: &[u8] = b"PAUSER";

/////////////////////////////////////////////////////////////////////////////////////////////////
pub const TGAS: u64 = 1_000_000_000_000;
pub const GAS_FOR_FT_TRANSFER: Gas = Gas(10 * TGAS);
/////////////////////////////////////////////////////////////////////////////////////////////////
pub const GAS_FOR_IRELAY_WITHOUT_MESSAGE: Gas = Gas(5 * TGAS + GAS_FOR_IRELAY_CALLBACK.0);
pub const GAS_FOR_IRELAY_CALLBACK: Gas = GAS_FOR_FT_TRANSFER;
/////////////////////////////////////////////////////////////////////////////////////////////////
pub const GAS_FOR_HANDLE_MESSAGE: Gas = Gas(25 * TGAS);
pub const GAS_FOR_IRELAY_TRANSFER_CALLBACK: Gas = Gas(GAS_FOR_HANDLE_MESSAGE.0
    + GAS_FOR_HANDLE_MESSAGE_CALLBACK.0
    + GAS_FOR_IRELAY_TRANSFER_CALLBACK_FN.0);
pub const GAS_FOR_HANDLE_MESSAGE_CALLBACK: Gas = Gas(5 * TGAS);
pub const GAS_FOR_IRELAY_WITH_MESSAGE: Gas = Gas(GAS_FOR_FT_TRANSFER.0
    + GAS_FOR_IRELAY_WITH_MESSAGE_FN.0
    + GAS_FOR_IRELAY_TRANSFER_CALLBACK.0);
/////////////////////////////////////////////////////////////////////////////////////////////////
pub const GAS_FOR_IRELAY_WITH_MESSAGE_FN: Gas = Gas(5 * TGAS);
pub const GAS_FOR_IRELAY_TRANSFER_CALLBACK_FN: Gas = Gas(12 * TGAS);
/////////////////////////////////////////////////////////////////////////////////////////////////
