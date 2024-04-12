pub mod types {
    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    use ink::primitives::AccountId;
    use ink::storage::traits::StorageLayout;
    pub type Bytes20 = [u8; 20];
    pub type Bytes32 = [u8; 32];
    pub type Bytes = InkVec<u8>;

    #[derive(Debug, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo, StorageLayout))]
    pub struct RoleData {
        pub members: InkVec<AccountId>,
        pub admin_role: InkVec<u8>,
    }

    #[derive(Debug, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo, StorageLayout))]
    pub struct DepositData {
        pub partner_id: u128,
        pub amount: u128,
        pub dest_amount: u128,
        pub src_token: AccountId,
        pub refund_recipient: AccountId,
        pub dest_chain_id_bytes: Bytes32,
    }

    #[derive(Debug, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo, StorageLayout))]
    pub struct RelayData {
        pub amount: u128,
        pub src_chain_id: Bytes32,
        pub deposit_id: u128,
        pub dest_token: AccountId,
        pub recipient: InkVec<u8>,
    }

    #[derive(Debug, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo, StorageLayout))]
    pub struct RelayDataMessage {
        pub amount: u128,
        pub src_chain_id: Bytes32,
        pub deposit_id: u128,
        pub dest_token: AccountId,
        pub recipient: InkVec<u8>,
        pub message: InkVec<u8>,
    }

    /// The Gateway result type.
    pub type Result<T> = core::result::Result<T, Error>;

    /// The Gateway error types.
    #[derive(Debug, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub enum Error {
        TheSenderIsMaliciousContract(),
        RoleIsNotPresent(),
        IsPaused(),
        IsUnpaused(),
        /// Returned if sender is role's admin.
        SenderMustBeAnAdmin(),
        /// Returned if cumulative Signature Power is less than Threshold Power
        AccountAlreadyHasTheRole(),
        /// Returned if signature is invalid
        AccountDoesNotHasTheRole(),
        /// Returned if wrong msg is received here (curr_chain_id,passed)
        InvalidDstChainId(InkString, InkString),
        InvalidAddress(),
        GenericError(InkString),
        AmountToLarge(),
        InvalidAmount(),
        MessageHashCalculateError(),
        AlreadyExecuted(),
        InvalidRefundData(),
        TransferFailed(),
        InvalidRecipient(),
        InvalidTransferredValue(),
        NativeTransferFailed(),
        InvalidSenderOrSrcChainId(),
        OnlyResourceSetter(),
        OnlyAdmin(),
        OnlyGateway(),

        InvalidContractType(),
        InvalidVersion(),
    }
}

pub use types::*;
