use anchor_lang::prelude::*;

#[error_code]
pub enum ExternalBridgeError {
    #[msg("Un Authorized Deployer")]
    UnAuthorizedDeployer,
    #[msg("MyAccount may only hold data below 100")]
    InvalidFee,
    // Returned when native transfer fails,
    #[msg("NativeTransferFailed")]
    NativeTransferFailed,
    #[msg("Insufficient Fee")]
    InsufficientFee,
    #[msg("SOL Transfer Failed")]
    SolTransferFailed,
    #[msg("Only Owner")]
    OnlyOwner,
}

#[error_code]
pub enum PausableError {
    #[msg("Paused")]
    Paused,
    #[msg("UnPaused")]
    UnPaused,
}
