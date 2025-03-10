use anchor_lang::prelude::*;

#[error_code]
pub enum AssetForwarderError {
    #[msg("missing tmp account")]
    MissingKeypair,
    #[msg("not wrapped native mint")]
    NotWrappedNative,
    #[msg("mismatch owner or mint")]
    MismatchOwnerOrMint,
    #[msg("Un Authorized")]
    UnAuthorized,
    #[msg("account not writeable")]
    NotWritable,
    #[msg("MyAccount may only hold data below 100")]
    InvalidFee,
    /// Returned if the caller is not self.
    #[msg("overflow")]
    OverFlow,
    /// Returned if wrong msg is received here (curr_chain_id,passed)
    #[msg("InvalidDstChainId")]
    InvalidDstChainId,
    /// Returned if AccountId passed is invalid
    #[msg("InvalidAddress")]
    InvalidAddress,
    // Returned when native transfer fails,
    #[msg("NativeTransferFailed")]
    NativeTransferFailed,
    #[msg("Insufficient Fee")]
    InsufficientFee,
    #[msg("Insufficient Balance")]
    InsufficientBalance,
    #[msg("SOL Transfer Failed")]
    SolTransferFailed,
    #[msg("wrong program passed")]
    WrongDappProgramPassed,
    #[msg("amount too large or zero")]
    AmountToLargeOrZero,
    #[msg("irelay already handled")]
    IRelayAlreadyHandled,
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
    #[msg("already blocked")]
    AlreadyBlocked,
    #[msg("wrong error being passed")]
    WrongRole,
    #[msg("wrong request sender (wrong router middleware address)")]
    WrongRequestSender,
    #[msg("only account manager")]
    OnlyAccountManager,
    #[msg("slippage tolerance exceeded")]
    SlippageToleranceExceed,
}

#[error_code]
pub enum PausableError {
    #[msg("Paused")]
    Paused,
    #[msg("UnPaused")]
    UnPaused,
}
