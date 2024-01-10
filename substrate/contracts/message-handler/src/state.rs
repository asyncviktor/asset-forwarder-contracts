pub mod utils {

    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;

    pub type Bytes = InkVec<u8>;
    pub type Bytes32 = [u8; 32];

    /// The Gateway result type.
    pub type Result<T> = core::result::Result<T, Error>;

    /// The Gateway error types.
    #[derive(Debug, PartialEq, Eq, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub enum Error {
        /// Returned if validator set is invalid.
        IncorrectCheckpoint(),
        /// Returned if invalid valset nonce is passed.
        InvalidValsetNonce(u64, u64),
        /// Returned if new validator set is malformed
        MalformedNewValidatorSet(),
        /// Returned if current validator set is malformed
        MalformedCurrentValidatorSet(),
        /// Returned if cumulative Signature Power is less than Threshold Power
        InsufficientPower(u64, u64),
        /// Returned if signature is invalid
        InvalidSignature(),
        /// Returned if signature is invalid
        RequestAlreadyHandled(InkString, u64),
    }
}
