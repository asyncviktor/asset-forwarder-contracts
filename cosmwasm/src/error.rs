use cosmwasm_std::StdError;
use thiserror::Error;
use cw_ownable::OwnershipError;

#[derive(Error, Debug, PartialEq)]
pub enum ContractError {
    #[error("{0}")]
    Std(#[from] StdError),  

    #[error(transparent)]
    Ownership(#[from] OwnershipError),
    
    #[error("Custom Error, {}", err)]
    Custom {err: String}
}