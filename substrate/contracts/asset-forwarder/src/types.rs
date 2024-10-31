pub mod types {
    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    use ink::primitives::AccountId;
    pub type Bytes20 = [u8; 20];
    pub type Bytes32 = [u8; 32];
    pub type Bytes = InkVec<u8>;

    #[cfg_attr(feature = "std", derive(ink::storage::traits::StorageLayout))]
    #[ink::scale_derive(Encode, Decode, TypeInfo)]

    pub struct RoleData {
        pub members: InkVec<AccountId>,
        pub admin_role: InkVec<u8>,
    }

    #[derive(Debug)]
    #[cfg_attr(feature = "std", derive(ink::storage::traits::StorageLayout))]
    #[ink::scale_derive(Encode, Decode, TypeInfo)]
    pub struct DepositData {
        pub partner_id: u128,
        pub amount: u128,
        pub dest_amount: u128,
        pub src_token: AccountId,
        pub refund_recipient: AccountId,
        pub dest_chain_id_bytes: Bytes32,
    }

    #[derive(Debug)]
    #[cfg_attr(feature = "std", derive(ink::storage::traits::StorageLayout))]
    #[ink::scale_derive(Encode, Decode, TypeInfo)]
    pub struct RelayData {
        pub amount: u128,
        pub src_chain_id: Bytes32,
        pub deposit_id: u128,
        pub dest_token: AccountId,
        pub recipient: InkVec<u8>,
    }

    #[derive(Debug)]
    #[cfg_attr(feature = "std", derive(ink::storage::traits::StorageLayout))]
    #[ink::scale_derive(Encode, Decode, TypeInfo)]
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
    #[derive(Debug, PartialEq)]
    #[cfg_attr(feature = "std", derive(ink::storage::traits::StorageLayout))]
    #[ink::scale_derive(Encode, Decode, TypeInfo)]
    pub enum Error {
        OnlyPauser(),
        Overflow,
        TheSenderIsMaliciousContract(),
        RoleIsNotPresent(),
        OnlyRouterChain(),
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
        AmountToLarge(),
        InvalidAmount(),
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
        Custom(InkString),
    }
}

pub use types::*;
