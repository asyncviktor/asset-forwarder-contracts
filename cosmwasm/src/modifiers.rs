use cosmwasm_std::{Deps, StdError, StdResult};

use crate::state::{
    PAUSE,
};

pub fn is_chain_paused_modifier(deps: Deps, chain_id: &str) -> StdResult<()> {
    let is_paused: bool = PAUSE.load(deps.storage, chain_id).unwrap_or(false);

    if is_paused == false {
        return StdResult::Err(StdError::GenericErr {
            msg: String::from("The Chain config is not Paused"),
        });
    }
    Ok(())
}

pub fn is_chain_unpaused_modifier(deps: Deps, chain_id: &str) -> StdResult<()> {
    let is_paused: bool = PAUSE.load(deps.storage, chain_id).unwrap_or(false);

    if is_paused == true {
        return StdResult::Err(StdError::GenericErr {
            msg: String::from("The Chain config is already Paused"),
        });
    }
    Ok(())
}

// pub fn is_valid_route_fund_modifier(info: &MessageInfo) -> StdResult<()> {
//     if info.funds.len() != 1 {
//         return Err(StdError::GenericErr {
//             msg: "funds length should be one".into(),
//         });
//     }
//     if info.funds[0].denom != NATIVE_DENOM {
//         return Err(StdError::GenericErr {
//             msg: "only Native Denom  accepted".into(),
//         });
//     }
//     Ok(())
// }