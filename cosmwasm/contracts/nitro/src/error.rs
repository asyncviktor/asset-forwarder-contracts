use cosmwasm_std::StdError;
use thiserror::Error;
use ibc_tracking::IbcTrackingError;

#[derive(Error, Debug)]
pub enum ContractError {
    #[error("{0}")]
    Std(#[from] StdError),  

    #[error("Custom Error, {}", err)]
    Custom {err: String},

    #[error("Invalid memo, serialization failed")]
    InvalidMemo {},

    #[error("Insufficient funds")]
    InsufficientFunds {},

    #[error("{0}")]
    IbcTrackingError(#[from] IbcTrackingError),
}