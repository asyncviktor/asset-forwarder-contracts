script {
    use aptos_framework::fungible_asset::{Metadata};
    use aptos_framework::object::{Self, Object};
    use aptos_framework::primary_fungible_store;
    use asset_forwarder::asset_forwarder;

    fun i_deposit_message(
        caller: &signer,
        token: address,
        amount: u64,
        // Deposit Data
        partner_id: u128,
        dest_amount: u256,
        refund_recipient: address,
        dest_chain_id_bytes: vector<u8>,
        // Bytes
        dst_token: vector<u8>,
        recipient: vector<u8>,
        message: vector<u8>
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
        asset_forwarder::i_deposit_message(
            caller,
            asset,
            partner_id,
            dest_amount,
            refund_recipient,
            dest_chain_id_bytes,
            dst_token,
            recipient,
            message
        );
    }
}
