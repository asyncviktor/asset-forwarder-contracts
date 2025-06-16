use casper_types::ApiError;
#[repr(u16)]
pub enum AssetForwarderError {
    InvalidArgumentLength = 0,
    AmountTooLarge = 1,
    AdminError = 3,
    FatalError = 4,
    InvalidContractHash = 5,
    InvalidRecipient = 6,
    MessageAlreadyExecuted = 7,
    InvalidRequestSender = 8,
    InvalidGateway = 9,
    InvalidRefundData = 10,
    DecodingError = 11,
    InvalidTokens = 12,
    InvalidAmounts = 13,
    InvalidContext = 14,
    FailedToRetrieveImmediateCaller = 15,
    MissingPackageHashForUpgrade = 16,
    MissingContractHashForUpgrade = 17,
    FailedToDisableContractVersion = 18,
    AlreadyInitialized = 19,
    ContractPaused = 20,
}

impl From<AssetForwarderError> for ApiError {
    fn from(error: AssetForwarderError) -> Self {
        ApiError::User(error as u16)
    }
}
