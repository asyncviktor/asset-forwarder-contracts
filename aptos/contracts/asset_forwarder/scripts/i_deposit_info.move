script {
    use aptos_framework::fungible_asset::{Metadata};
    use aptos_framework::object::{Self, Object};
    use aptos_framework::primary_fungible_store;
    use asset_forwarder::asset_forwarder;
    use std::option;

    fun i_deposit_info(
        caller: &signer,
        deposit_id: u256,
        // if any of none then withdraw
        initiate_withdrawal: bool,
        token: address,
        amount: u64
    ) {
        let asset = option::none();
        if (!initiate_withdrawal) {
            if (token == @native_token_metadata_address) {
                let coin =
                    aptos_framework::coin::withdraw<aptos_framework::aptos_coin::AptosCoin>(
                        caller, amount
                    );
                option::fill(
                    &mut asset, aptos_framework::coin::coin_to_fungible_asset(coin)
                );
            } else {
                let token_obj: Object<Metadata> = object::address_to_object(token);
                option::fill(
                    &mut asset,
                    primary_fungible_store::withdraw(caller, token_obj, amount)
                );
            };
        };
        asset_forwarder::i_deposit_info(caller, asset, deposit_id);
    }
}
