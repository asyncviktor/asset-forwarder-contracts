use near_sdk::json_types::U128;
use router_wasm_bindings::ethabi::ParamType;

pub(crate) fn add_u128(a: U128, b: U128) -> U128 {
    U128::from(u128::from(a) + u128::from(b))
}

pub(crate) fn get_relay_data_params() -> ParamType {
    ParamType::Tuple(vec![
        ParamType::FixedBytes(32),
        ParamType::Uint(128),
        ParamType::Uint(128),
        ParamType::String,
        ParamType::Bytes,
        ParamType::Bytes,
        ParamType::Bytes,
    ])
}
