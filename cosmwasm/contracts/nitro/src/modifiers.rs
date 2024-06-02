use cosmwasm_std::{Deps, StdError, StdResult};

use crate::state::{IS_COMMUNITY_PAUSED_ENABLED, IS_PAUSED};

pub fn is_chain_paused_modifier(deps: Deps) -> StdResult<()> {
    let is_paused: bool = IS_PAUSED.load(deps.storage).unwrap_or(false);

    if is_paused == false {
        return StdResult::Err(StdError::GenericErr {
            msg: String::from("The Chain config is not Paused"),
        });
    }
    Ok(())
}

pub fn is_chain_unpaused_modifier(deps: Deps) -> StdResult<()> {
    let is_paused: bool = IS_PAUSED.load(deps.storage).unwrap_or(false);

    if is_paused == true {
        return StdResult::Err(StdError::GenericErr {
            msg: String::from("The Chain config is already Paused"),
        });
    }
    Ok(())
}

pub fn is_community_paused_enabled_modifier(deps: Deps) -> StdResult<()> {
    let is_paused_enabled: bool = IS_COMMUNITY_PAUSED_ENABLED.load(deps.storage).unwrap_or(false);

    if is_paused_enabled == false {
        return StdResult::Err(StdError::GenericErr {
            msg: String::from("community paused disabled"),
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