/// Unit tests in Rust are normally defined within such a `#[cfg(test)]`
/// module and test functions are marked with a `#[test]` attribute.
/// The below code is technically just normal Rust code.
#[cfg(test)]
mod tests {
    // use core::slice::SlicePattern;
    use core::str::FromStr;
    // use ethers::prelude::*;
    use ink::primitives::{Clear, Hash};

    use ethabi::ethereum_types::{Address, U256};
    use ink_e2e::H256;

    /// Imports all the definitions from the outer scope so we can use them here.
    use crate::asset_forwarder::AssetForwarder;
    use crate::types::types::{Bytes20, Bytes32, RelayData, Result};
    use crate::utils::utils::{
        get_account_id_from_str, get_hex_str_from_account_id, get_i_relay_msg_hash, keccak256,
    };
    use ethabi::{encode, Token};
    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    use ink::primitives::AccountId;

    const ADDRESS: &str = "0x36A41d709349816A727278611DCd3E2679569221";
    const SRC_CHAIN_ID: &str = "testnet";

    fn deploy_asset_forwarder() -> AssetForwarder {
        let chain_id: String = SRC_CHAIN_ID.to_string();
        let router_middleware_base = "router_middleware_base".to_string();
        let gateway = get_account_id_from_str(
            "d43593c715fdd31c61141abd04a99fd6822c8558854ccde39a5684e7a56da27d",
        )
        .unwrap();
        AssetForwarder::new(chain_id, router_middleware_base, gateway)
    }

    #[ink::test]
    fn default_works() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let asset_forwarder = deploy_asset_forwarder();
        assert_eq!(asset_forwarder.get_deposit_nonce(), 0);
    }

    #[ink::test]
    fn test_irelay_msg_hash() {
        let self_account_id = AccountId::from([
            137, 230, 24, 19, 138, 28, 219, 176, 226, 49, 210, 227, 27, 38, 18, 93, 66, 65, 232,
            251, 224, 101, 45, 21, 219, 83, 185, 155, 76, 244, 200, 250,
        ]);
        let relay_data: RelayData = RelayData {
            src_chain_id: [
                52, 51, 49, 49, 51, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
                0, 0, 0, 0, 0, 0,
            ],
            amount: 1,
            deposit_id: 0,
            dest_token: AccountId::from([
                7, 200, 229, 13, 7, 200, 90, 52, 36, 53, 94, 249, 51, 221, 63, 9, 207, 123, 191,
                150, 40, 159, 209, 136, 243, 101, 23, 217, 243, 226, 144, 114,
            ]),
            recipient: vec![
                98, 234, 203, 66, 63, 9, 238, 230, 61, 59, 41, 170, 17, 135, 116, 7, 13, 220, 240,
                198, 189, 118, 180, 86, 217, 48, 160, 185, 97, 10, 182, 7,
            ],
        };
        let msg_hash = get_i_relay_msg_hash(&relay_data, &self_account_id);
        println!("{:?}", hex::encode(msg_hash.unwrap()));
    }
}
