pub mod utils {

    use core::str::FromStr;

    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    use ink::primitives::AccountId;
    use ink::storage::traits::StorageLayout;
    use scale::KeyedVec;
    use sp_core::crypto::Ss58Codec;
    use sp_core::ByteArray;

    pub type Bytes20 = [u8; 20];
    pub type Bytes32 = [u8; 32];

    // use your_error_crate::Error; // Replace with your actual error handling crate

    // pub type Bytes = InkVec<u8>;

    #[derive(Debug, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo, StorageLayout))]
    pub struct RoleData {
        pub members: InkVec<AccountId>,
        pub admin_role: InkVec<u8>,
    }

    // This is used purely to avoid stack too deep errors
    // represents everything about a given validator set
    #[derive(Debug, PartialEq, Eq, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub struct ValsetArgs {
        // the validators in this set, represented by an Ethereum address
        pub validators: InkVec<Bytes20>,
        // the powers of the given validators in the same order as above
        pub powers: InkVec<u64>,
        // the nonce of this validator set
        pub valset_nonce: u128,
    }

    // This is being used purely to avoid stack too deep errors
    #[derive(Debug, PartialEq, Eq, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub struct RequestPayload {
        pub route_amount: u128,
        pub request_identifier: u128,
        pub request_timestamp: u128,
        pub src_chain_id: InkString,
        pub route_recipient: InkString,
        pub dest_chain_id: InkString,
        pub asm_address: InkString,
        pub request_sender: InkString,
        pub handler_address: InkString,
        pub packet: InkVec<u8>,
        pub is_read_call: bool,
    }

    #[derive(Debug, Clone, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub struct CrossChainAckPayload {
        pub request_identifier: u128,
        pub ack_request_identifier: u128,
        pub dest_chain_id: InkString,
        pub request_sender: InkString,
        pub exec_data: InkVec<u8>,
        pub exec_flag: bool,
    }

    /// The Gateway result type.
    pub type Result<T> = core::result::Result<T, Error>;

    /// The Gateway error types.
    #[derive(Debug, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub enum Error {
        // (default_fee,passed fee)
        InvalidFee(u128, u128),
        /// Returned if the caller is not self.
        TheSenderIsMaliciousContract(),
        /// Returned if validator set is invalid.
        IncorrectCheckpoint(),
        /// Returned if invalid valset nonce is passed.
        InvalidValsetNonce(u128, u128),
        /// Returned if new validator set is malformed
        MalformedNewValidatorSet(),
        /// Returned if current validator set is malformed
        MalformedCurrentValidatorSet(),
        /// Returned if cumulative Signature Power is less than Threshold Power
        InsufficientPower(u64, u64),
        /// Returned if signature is invalid
        InvalidSignature(),
        IReceiveAlreadyHandled(InkString, u128),
        IAckAlreadyHandled(u128),
        /// Returned if the Role is not Present.
        RoleIsNotPresent(),
        /// Returned if sender is role's admin.
        SenderMustBeAnAdmin(),
        /// Returned if new validator set is malformed
        TheGatewayIsUnpaused(),
        /// Returned if current validator set is malformed
        TheGatewayIsPaused(),
        /// Returned if cumulative Signature Power is less than Threshold Power
        AccountAlreadyHasTheRole(),
        /// Returned if signature is invalid
        AccountDoesNotHasTheRole(),

        /// Returned if wrong msg is received here (curr_chain_id,passed)
        InvalidDstChainId(InkString, InkString),

        InvalidAddress(),

        GenericError(InkString),
    }

    pub fn get_account_id_from_str(str_account: &str) -> Result<AccountId> {
        let ss58_address: sp_core::crypto::AccountId32 =
            sp_core::crypto::AccountId32::from_str(str_account).unwrap();
        // let slice = ss58_address.as_slice();
        // let res = <&[u8] as TryInto<[u8; 32]>>::try_into(slice);
        // if res.is_err() {
        //     return Err(Error::InvalidAddress());
        // }
        // Ok(AccountId::from(res.unwrap()))
        Ok(AccountId::from([
            1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1,
            1, 1, 1,
        ]))
    }


    

    // pub fn get_str_from_account_id(account_id: &AccountId) -> Result<InkString> {
    //     let slice: &[u8; 32] = account_id.as_ref();
    //     let ss58_address = sp_core::crypto::AccountId32::from_slice(slice).unwrap();
    //     Ok(ss58_address.to_ss58check())
    // }
}
