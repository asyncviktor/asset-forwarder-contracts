script {
    use aptos_framework::fungible_asset::{Metadata};
    use aptos_framework::object::{Self, Object};
    use aptos_framework::primary_fungible_store;
    use external_bridge::external_bridge;

    fun i_deposit_usdc(
        caller: &signer,
        amount: u64,
        token: address,
        tx_type: u8,
        partner_id: u128,
        dest_chain_id_bytes: vector<u8>,
        mint_recipient: address,
        data: vector<u8>
    ) {
        let token_obj: Object<Metadata> = object::address_to_object(token);
        let asset = primary_fungible_store::withdraw(caller, token_obj, amount);
        external_bridge::i_deposit_usdc(
            caller,
            asset,
            tx_type,
            partner_id,
            dest_chain_id_bytes,
            mint_recipient,
            data
        );
    }
}
