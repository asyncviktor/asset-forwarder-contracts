script {
    use aptos_framework::fungible_asset::{Metadata};
    use aptos_framework::object::{Self, Object};
    use aptos_framework::primary_fungible_store;
    use asset_forwarder::asset_forwarder;
    use std::string::String;

    fun i_relay(
        caller: &signer,
        // asset
        token: address,
        amount: u64,
        // Relay Data
        src_chain_id: vector<u8>, // bytes
        deposit_id: u256,
        recipient: address,
        // Bytes
        forwarder_router_address: String
    ) {
        let asset;
        if (token == @native_token_metadata_address) {
            let coin =
                aptos_framework::coin::withdraw<aptos_framework::aptos_coin::AptosCoin>(
                    caller, amount
                );
            asset = aptos_framework::coin::coin_to_fungible_asset(coin);
        } else {
            let token_obj: Object<Metadata> = object::address_to_object(token);
            asset = primary_fungible_store::withdraw(caller, token_obj, amount);
        };
        asset_forwarder::i_relay(
            caller,
            asset,
            // Relay Data
            src_chain_id, // bytes
            deposit_id,
            recipient,
            forwarder_router_address
        );
    }
}
