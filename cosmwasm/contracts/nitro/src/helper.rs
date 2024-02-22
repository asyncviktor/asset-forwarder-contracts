use cosmwasm_std::{Binary, StdResult, Uint64, Uint128, MessageInfo};
use crate::execution::NATIVE_DENOM;
use router_wasm_bindings::ethabi::{encode, Token};

pub fn string_to_u64(nstr: String) -> StdResult<u64> {
    let n = Uint64::try_from(nstr.as_str())?;
    Ok(n.u64())
}

pub fn abi_encode_string(stri: &String) -> Binary {
    let stri_token = Token::String(stri.clone());
    let enc = encode(&vec![stri_token]);
    return Binary::from(enc);
}

pub fn pay_amount(info: &MessageInfo, denom: &str) -> Uint128 {
    info.funds
        .iter()
        .find(|c| c.denom == denom)
        .map(|m| m.amount)
        .unwrap_or(Uint128::zero())
}


pub fn is_native(token: &String) -> bool {
    if token.as_str() == NATIVE_DENOM {
        return true
    }

    false
}

pub fn is_ibc(token: &String) -> bool {
    if token.starts_with("ibc/") {
        return true
    }

    false
}