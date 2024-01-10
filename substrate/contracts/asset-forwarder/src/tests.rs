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
    use ethers::signers::{Signer, Wallet};
    use ink_e2e::H256;
    use k256::elliptic_curve::PublicKey;
    use k256::{EncodedPoint, FieldBytes};
    use sha2::Sha256;

    /// Imports all the definitions from the outer scope so we can use them here.
    use crate::asset_forwarder::AssetForwarder;
    use crate::types::types::{Bytes20, Bytes32, Result};
    use crate::utils::utils::{get_account_id_from_str, get_str_from_account_id, keccak256};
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

    fn deploy_token(total_supply: u128) -> Erc20 {
        Erc20::new(total_supply)
    }

    #[ink::test]
    fn default_works() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let asset_forwarder = deploy_asset_forwarder();
        assert_eq!(asset_forwarder.deposit_nonce, 1);
    }
}
