use cosmwasm_std::{Binary, StdResult, Uint64};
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