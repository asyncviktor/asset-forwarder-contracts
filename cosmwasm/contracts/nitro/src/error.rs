use cosmwasm_std::StdError;
use thiserror::Error;

#[derive(Error, Debug, PartialEq)]
pub enum ContractError {
    #[error("{0}")]
    Std(#[from] StdError),  

    #[error("Custom Error, {}", err)]
    Custom {err: String},

    #[error("Invalid memo, serialization failed")]
    InvalidMemo {},

    #[error("Insufficient funds")]
    InsufficientFunds {},
}