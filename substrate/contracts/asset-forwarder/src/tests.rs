/// Unit tests in Rust are normally defined within such a `#[cfg(test)]`
/// module and test functions are marked with a `#[test]` attribute.
/// The below code is technically just normal Rust code.
#[cfg(test)]
mod tests {
    use ink::primitives::{AccountId, Hash};
    use ink::scale::Encode;

    /// Imports all the definitions from the outer scope so we can use them here.
    use crate::asset_forwarder::{AssetForwarder, DepositInfoUpdate};
    use crate::constants::{
        ADMIN_ROLE, CONTRACT_NAME, NATIVE_TOKEN, PAUSER_ROLE, RESOURCE_SETTER, VERSION,
    };
    use crate::traits::{DepositData, RelayData, RelayDataMessage};
    use crate::types::Error;
    use crate::utils::{get_account_id_from_str, keccak256};

    const SRC_CHAIN_ID: &str = "testnet";
    const ROUTER_CHAIN_ID: &str = "router_9625-1";
    const ROUTER_MIDDLEWARE_ADDRESS: &str = "router_middleware_base";

    fn deploy_asset_forwarder() -> AssetForwarder {
        let chain_id: String = SRC_CHAIN_ID.to_string();
        let router_middleware_base = ROUTER_MIDDLEWARE_ADDRESS.to_string();
        let gateway = get_account_id_from_str(
            "d43593c715fdd31c61141abd04a99fd6822c8558854ccde39a5684e7a56da27d",
        )
        .unwrap();
        AssetForwarder::new(
            chain_id,
            ROUTER_CHAIN_ID.as_bytes().to_vec(),
            router_middleware_base,
            gateway,
        )
    }

    #[ink::test]
    fn default_works() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let asset_forwarder = deploy_asset_forwarder();
        assert_eq!(asset_forwarder.get_deposit_nonce(), 0);
        assert!(!asset_forwarder.get_pause_value());
        assert!(asset_forwarder.get_chain_id() == SRC_CHAIN_ID.to_string());
        assert!(asset_forwarder.get_router_chain_id() == ROUTER_CHAIN_ID.as_bytes().to_vec());
        assert!(asset_forwarder.has_role(ADMIN_ROLE.to_vec(), accounts.alice));
        assert!(asset_forwarder.has_role(RESOURCE_SETTER.to_vec(), accounts.alice));
        assert!(asset_forwarder.has_role(PAUSER_ROLE.to_vec(), accounts.alice));

        assert!(!asset_forwarder.has_role(PAUSER_ROLE.to_vec(), accounts.bob));
        assert!(!asset_forwarder.has_role(RESOURCE_SETTER.to_vec(), accounts.bob));
        assert!(!asset_forwarder.has_role(ADMIN_ROLE.to_vec(), accounts.bob));

        assert!(
            asset_forwarder.get_role_admin(ADMIN_ROLE.to_vec()).unwrap() == ADMIN_ROLE.to_vec()
        );
        assert!(
            asset_forwarder
                .get_role_admin(RESOURCE_SETTER.to_vec())
                .unwrap()
                == ADMIN_ROLE.to_vec()
        );
        assert!(
            asset_forwarder
                .get_role_admin(PAUSER_ROLE.to_vec())
                .unwrap()
                == ADMIN_ROLE.to_vec()
        );

        assert!(
            asset_forwarder.get_router_middleware_base()
                == keccak256(&ROUTER_MIDDLEWARE_ADDRESS.as_bytes().to_vec())
        );
        assert!(
            asset_forwarder.get_gateway()
                == get_account_id_from_str(
                    "d43593c715fdd31c61141abd04a99fd6822c8558854ccde39a5684e7a56da27d",
                )
                .unwrap()
        );
        assert!(
            asset_forwarder.get_contract_ver() == (CONTRACT_NAME.to_string(), VERSION.to_string())
        );
    }

    #[ink::test]
    fn test_pause() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        let res = asset_forwarder.pause();
        assert!(res.is_ok());
        assert!(asset_forwarder.get_pause_value());
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.bob);
        let res = asset_forwarder.pause();
        assert!(res.is_err());
        assert!(res.err().unwrap() == Error::OnlyPauser());
    }

    #[ink::test]
    fn test_unpause() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        let res = asset_forwarder.pause();
        assert!(res.is_ok());
        assert!(asset_forwarder.get_pause_value());

        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.bob);
        let res = asset_forwarder.unpause();
        assert!(res.is_err());
        assert!(res.err().unwrap() == Error::OnlyPauser());

        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.alice);
        let res = asset_forwarder.unpause();
        assert!(res.is_ok());
        assert!(!asset_forwarder.get_pause_value());
    }

    #[ink::test]
    fn test_grant_pauser_role() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.bob);
        let res = asset_forwarder.pause();
        assert!(res.is_err());
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.alice);
        let res = asset_forwarder.grant_role(PAUSER_ROLE.to_vec(), accounts.bob);
        assert!(res.is_ok());
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.bob);
        let res = asset_forwarder.pause();
        assert!(res.is_ok());
        assert!(asset_forwarder.get_pause_value());
        let res = asset_forwarder.pause();
        assert!(res.is_err());
        let res = asset_forwarder.unpause();
        assert!(res.is_ok());
        assert!(!asset_forwarder.get_pause_value());
        let res = asset_forwarder.unpause();
        assert!(res.is_err());
    }

    #[ink::test]
    fn test_grant_resource_setter_role() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.bob);
        let res = asset_forwarder.set_chain_id("EMPTY".to_string());
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::OnlyResourceSetter());
        let res = asset_forwarder.set_gateway(accounts.bob);
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::OnlyResourceSetter());
        let res = asset_forwarder.set_router_middleware_base("ROUTER_MIDDLEWARE".to_string());
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::OnlyResourceSetter());

        let res = asset_forwarder.set_chain_id("EMPTY".to_string());
        assert!(res.is_err());
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.alice);
        let res = asset_forwarder.grant_role(RESOURCE_SETTER.to_vec(), accounts.bob);
        assert!(res.is_ok());
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.bob);
        assert!(asset_forwarder.set_chain_id("EMPTY".to_string()).is_ok());
        assert!(asset_forwarder.get_chain_id() == "EMPTY".to_string());

        assert!(asset_forwarder
            .set_router_middleware_base("ROUTER_MIDDLEWARE".to_string())
            .is_ok());
        assert!(
            asset_forwarder.get_router_middleware_base()
                == keccak256(&"ROUTER_MIDDLEWARE".as_bytes().to_vec())
        );

        assert!(asset_forwarder.set_gateway(accounts.bob).is_ok());
        assert!(asset_forwarder.get_gateway() == accounts.bob);
    }

    #[ink::test]
    fn test_revoke_role() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        // RESOURCE_SETTER
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.alice);
        let res = asset_forwarder.grant_role(RESOURCE_SETTER.to_vec(), accounts.bob);
        assert!(res.is_ok());
        assert!(asset_forwarder.has_role(RESOURCE_SETTER.to_vec(), accounts.bob));

        let res = asset_forwarder.revoke_role(RESOURCE_SETTER.to_vec(), accounts.bob);
        assert!(res.is_ok());
        assert!(!asset_forwarder.has_role(RESOURCE_SETTER.to_vec(), accounts.bob));

        // PAUSER_ROLE
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.alice);
        let res = asset_forwarder.grant_role(PAUSER_ROLE.to_vec(), accounts.bob);
        assert!(res.is_ok());
        assert!(asset_forwarder.has_role(PAUSER_ROLE.to_vec(), accounts.bob));

        let res = asset_forwarder.revoke_role(PAUSER_ROLE.to_vec(), accounts.bob);
        assert!(res.is_ok());
        assert!(!asset_forwarder.has_role(PAUSER_ROLE.to_vec(), accounts.bob));

        // ADMIN_ROLE
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.alice);
        let res = asset_forwarder.grant_role(ADMIN_ROLE.to_vec(), accounts.bob);
        assert!(res.is_ok());
        assert!(asset_forwarder.has_role(ADMIN_ROLE.to_vec(), accounts.bob));

        let res = asset_forwarder.revoke_role(ADMIN_ROLE.to_vec(), accounts.bob);
        assert!(res.is_ok());
        assert!(!asset_forwarder.has_role(ADMIN_ROLE.to_vec(), accounts.bob));
    }

    #[ink::test]
    fn test_only_admin_can_set_code_hash() {
        let accounts: ink::env::test::DefaultAccounts<ink::env::DefaultEnvironment> =
            ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();

        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.bob);
        let res = asset_forwarder.set_code_hash(Hash::from([0; 32]));
        assert!(res.is_err());
        assert!(res.err().unwrap() == Error::OnlyAdmin());
    }

    #[ink::test]
    fn i_deposit_in_limit() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();

        let deposit_data = DepositData {
            src_token: AccountId::from([0; 32]),
            amount: 10_u128.pow(36) + 1,
            dest_amount: 1,
            partner_id: 12,
            refund_recipient: accounts.alice,
            dest_chain_id_bytes: [1; 32],
        };
        let dst_token = vec![1, 2, 3];
        let recipient = vec![1, 2, 3];
        let res = asset_forwarder.i_deposit(deposit_data, dst_token, recipient);
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::AmountToLarge());
    }

    #[ink::test]
    fn i_deposit_message_in_limit() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();

        let deposit_data = DepositData {
            src_token: AccountId::from([0; 32]),
            amount: 10_u128.pow(36) + 1,
            dest_amount: 1,
            partner_id: 12,
            refund_recipient: accounts.alice,
            dest_chain_id_bytes: [1; 32],
        };
        let dst_token = vec![1, 2, 3];
        let recipient = vec![1, 2, 3];
        let res = asset_forwarder.i_deposit_message(
            deposit_data,
            dst_token,
            recipient,
            vec![1, 2, 3, 4, 5],
        );
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::AmountToLarge());
    }

    #[ink::test]
    fn i_relay_message_in_limit() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();

        let relay_data = RelayDataMessage {
            recipient: accounts.alice.encode(),
            amount: 10_u128.pow(36) + 1,
            deposit_id: 12,
            dest_token: AccountId::from([0; 32]),
            message: vec![1, 2, 3, 4, 5],
            src_chain_id: [1; 32],
        };
        let res =
            asset_forwarder.i_relay_message(relay_data, String::from("forwarder_router_address"));
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::AmountToLarge());
    }

    #[ink::test]
    fn i_relay_in_limit() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();

        let relay_data = RelayData {
            recipient: accounts.alice.encode(),
            amount: 10_u128.pow(36) + 1,
            deposit_id: 12,
            dest_token: AccountId::from([0; 32]),
            src_chain_id: [1; 32],
        };
        let res = asset_forwarder.i_relay(relay_data, String::from("forwarder_router_address"));
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::AmountToLarge());
    }

    #[ink::test]
    fn i_deposit_when_paused() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        assert!(asset_forwarder.pause().is_ok());
        let deposit_data = DepositData {
            src_token: AccountId::from([0; 32]),
            amount: 1,
            dest_amount: 1,
            partner_id: 12,
            refund_recipient: accounts.alice,
            dest_chain_id_bytes: [1; 32],
        };
        let dst_token = vec![1, 2, 3];
        let recipient = vec![1, 2, 3];
        let res = asset_forwarder.i_deposit(deposit_data, dst_token, recipient);
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::IsPaused());
    }

    #[ink::test]
    fn i_deposit_message_when_paused() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        assert!(asset_forwarder.pause().is_ok());
        let deposit_data = DepositData {
            src_token: AccountId::from([0; 32]),
            amount: 1,
            dest_amount: 1,
            partner_id: 12,
            refund_recipient: accounts.alice,
            dest_chain_id_bytes: [1; 32],
        };
        let dst_token = vec![1, 2, 3];
        let recipient = vec![1, 2, 3];
        let res = asset_forwarder.i_deposit_message(
            deposit_data,
            dst_token,
            recipient,
            vec![1, 2, 3, 4, 5],
        );
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::IsPaused());
    }

    #[ink::test]
    fn i_relay_message_when_paused() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        assert!(asset_forwarder.pause().is_ok());
        let relay_data = RelayDataMessage {
            recipient: accounts.alice.encode(),
            amount: 1,
            deposit_id: 12,
            dest_token: AccountId::from([0; 32]),
            message: vec![1, 2, 3, 4, 5],
            src_chain_id: [1; 32],
        };
        let res =
            asset_forwarder.i_relay_message(relay_data, String::from("forwarder_router_address"));
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::IsPaused());
    }

    #[ink::test]
    fn i_relay_when_paused() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();

        let relay_data = RelayData {
            recipient: accounts.alice.encode(),
            amount: 1,
            deposit_id: 12,
            dest_token: AccountId::from([0; 32]),
            src_chain_id: [1; 32],
        };
        assert!(asset_forwarder.pause().is_ok());
        let res = asset_forwarder.i_relay(relay_data, String::from("forwarder_router_address"));
        assert!(res.is_err());
        assert!(res.unwrap_err() == Error::IsPaused());
    }

    // native deposit testing
    #[ink::test]
    fn rescue_native_token_by_admin() {
        let accounts = ink::env::test::default_accounts::<ink::env::DefaultEnvironment>();
        let mut asset_forwarder = deploy_asset_forwarder();
        // RESOURCE_SETTER
        ink::env::test::set_caller::<ink::env::DefaultEnvironment>(accounts.alice);
        let value = 100000;
        ink::env::test::set_value_transferred::<ink::env::DefaultEnvironment>(value);
        let before_balance = ink::env::balance::<ink::env::DefaultEnvironment>();
        let res = ink::env::transfer::<ink::env::DefaultEnvironment>(
            ink::env::account_id::<ink::env::DefaultEnvironment>(),
            value,
        );
        assert!(res.is_ok());
        let after_balance = ink::env::balance::<ink::env::DefaultEnvironment>();
        assert!(after_balance.checked_sub(before_balance).unwrap() == value);

        let bob_before_balance =
            ink_env::test::get_account_balance::<ink_env::DefaultEnvironment>(accounts.bob)
                .unwrap();
        let contract_before_balance = ink::env::balance::<ink::env::DefaultEnvironment>();
        assert!(asset_forwarder
            .rescue(AccountId::from(NATIVE_TOKEN), accounts.bob, 100)
            .is_ok());
        let bob_after_balance =
            ink_env::test::get_account_balance::<ink_env::DefaultEnvironment>(accounts.bob)
                .unwrap();
        let contract_after_balance = ink::env::balance::<ink::env::DefaultEnvironment>();
        assert!(bob_after_balance.checked_sub(bob_before_balance).unwrap() == 100);
        assert!(
            contract_before_balance
                .checked_sub(contract_after_balance)
                .unwrap()
                == 100
        );

        let bob_before_balance =
            ink_env::test::get_account_balance::<ink_env::DefaultEnvironment>(accounts.bob)
                .unwrap();
        let contract_before_balance = ink::env::balance::<ink::env::DefaultEnvironment>();
        assert!(asset_forwarder
            .rescue(AccountId::from(NATIVE_TOKEN), accounts.bob, 0)
            .is_ok());
        let bob_after_balance =
            ink_env::test::get_account_balance::<ink_env::DefaultEnvironment>(accounts.bob)
                .unwrap();
        let contract_after_balance = ink::env::balance::<ink::env::DefaultEnvironment>();
        assert!(
            bob_after_balance.checked_sub(bob_before_balance).unwrap() == contract_before_balance
        );
        assert!(contract_after_balance == 0);
    }
}
