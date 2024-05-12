use anchor_lang::prelude::*;

#[error_code]
pub enum AssetForwarderError {
    #[msg("MyAccount may only hold data below 100")]
    InvalidFee,
    /// Returned if the caller is not self.
    #[msg("TheSenderIsMaliciousContract")]
    TheSenderIsMaliciousContract,
    /// Returned if validator set is invalid.
    #[msg("IncorrectCheckpoint")]
    IncorrectCheckpoint,
    /// Returned if invalid valset nonce is passed.
    #[msg("InvalidValsetNonce")]
    InvalidValsetNonce,
    /// Returned if new validator set is malformed
    #[msg("MalformedNewValidatorSet")]
    MalformedNewValidatorSet,
    /// Returned if current validator set is malformed
    #[msg("MalformedCurrentValidatorSet")]
    MalformedCurrentValidatorSet,
    /// Returned if cumulative Signature Power is less than Threshold Power
    #[msg("InsufficientPower")]
    InsufficientPower,
    /// Returned if signature is invalid
    #[msg("InvalidSignature")]
    InvalidSignature,
    /// Returned if crosschain request nonce already handled
    #[msg("IReceiveAlreadyHandled")]
    IReceiveAlreadyHandled,
    /// Returned if iack already handled
    #[msg("IAckAlreadyHandled")]
    IAckAlreadyHandled,
    /// Returned if wrong msg is received here (curr_chain_id,passed)
    #[msg("InvalidDstChainId")]
    InvalidDstChainId,
    /// Returned if AccountId passed is invalid
    #[msg("InvalidAddress")]
    InvalidAddress,
    // Returned when native transfer fails,
    #[msg("NativeTransferFailed")]
    NativeTransferFailed,
    /// Returned if conversion fails from string to AccountId
    #[msg("AddressFromStrError")]
    AddressFromStrError,
    #[msg("Insufficient Fee")]
    InsufficientFee,
    #[msg("Insufficient Balance")]
    InsufficientBalance,
    #[msg("SOL Transfer Failed")]
    SolTransferFailed,
    #[msg("wrong program passed")]
    WrongDappProgramPassed,

    #[msg("asm account or asm program not passed")]
    AsmAccountOrAsmProgramNotPassed,

    #[msg("amount too large")]
    AmountToLarge,

    #[msg("error while calculating msg hash")]
    MessageHashCalculateError,

    #[msg("irelay already handled")]
    IRelayAlreadyHandled,

    #[msg("irelay message already handled")]
    IRelayMessageAlreadyHandled,

    #[msg("wrong pda generated while creating")]
    WrongPdaGenerated,

    #[msg("wrong authority fund recipient")]
    WrongAuthorityRecipient,

    #[msg("unauthorized gateway caller")]
    UnAuthorizedGateway,

    #[msg("invalida refund data")]
    InvalidRefundData,

    #[msg("error while decoding data")]
    DecodeError,
    #[msg("only creator")]
    OnlyCreator,
    #[msg("wrong account info")]
    WrongAccountInfo,
    #[msg("already copied")]
    AlreadyCopied,
}

#[error_code]
pub enum PausableError {
    #[msg("Paused")]
    Paused,
    #[msg("UnPaused")]
    UnPaused,
}
