module asset_forwarder::asset_forwarder {
    use std::error;
    use std::signer;
    use std::string::String;
    use std::option;

    use aptos_framework::object;
    use aptos_framework::fungible_asset::{Self, FungibleAsset};
    use aptos_framework::primary_fungible_store;

    use asset_forwarder::events;
    use asset_forwarder::state;
    use asset_forwarder::utils;
    use asset_forwarder::pending_requests;

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Errors
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    const ERR_ALREADY_INITIALIZED: u64 = 0;
    const ERR_NOT_AUTHORIZED: u64 = 8;

    const ERR_UNKNOWN_ROLE: u64 = 3;
    const DST_NOT_EXIST: u64 = 4;
    const ERR_ZERO_AMOUNT: u64 = 5;
    const INSUFFICIENT_FEE: u64 = 6;
    const ONLY_PAUSER: u64 = 6;
    const ONLY_OWNER: u64 = 6;
    const ERR_ALREADY_EXECUTED: u64 = 6;

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // State
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    fun init_module(owner: &signer) {
        state::initialize_module(owner);
    }

    public entry fun initialize_asset_forwarder(
        caller: &signer,
        chain_id: String,
        router_middleware_base: vector<u8>,
        max_transfer_limit: u64
    ) {
        assert!(signer::address_of(caller) == @deployer, ERR_NOT_AUTHORIZED);
        assert!(
            !state::is_initialized(), error::already_exists(ERR_ALREADY_INITIALIZED)
        );
        state::initialize_state(
            caller,
            chain_id,
            router_middleware_base,
            max_transfer_limit
        );
    }

    public fun i_deposit_info(
        caller: &signer, asset: option::Option<FungibleAsset>, deposit_id: u256
    ) {
        let token = @0x0;
        let fee_amount = 0;
        let initiate_withdrawal = true;
        if (option::is_none(&asset)) {
            option::destroy_none(asset);
        } else {
            let asset = option::destroy_some(asset);
            fee_amount = fungible_asset::amount(&asset);
            let metadata = fungible_asset::asset_metadata(&asset);
            token = object::object_address(&metadata);
            initiate_withdrawal = false;
            state::deposit(asset);
        };
        events::emit_deposit_info_update_event(
            token,
            fee_amount,
            deposit_id,
            state::increase_nonce(),
            initiate_withdrawal,
            signer::address_of(caller)
        );
    }

    public fun i_deposit(
        caller: &signer,
        asset: FungibleAsset,
        // Deposit Data
        partner_id: u128,
        dest_amount: u256,
        refund_recipient: address,
        dest_chain_id_bytes: vector<u8>,
        // Bytes
        dst_token: vector<u8>,
        recipient: vector<u8>
    ) {
        state::when_not_paused();
        let amount = fungible_asset::amount(&asset);
        let metadata = fungible_asset::asset_metadata(&asset);
        let token = object::object_address(&metadata);
        state::is_in_limit(amount);
        state::deposit(asset);
        events::emit_funds_deposited_event(
            partner_id,
            amount,
            dest_chain_id_bytes,
            dest_amount,
            state::increase_nonce(),
            token,
            recipient,
            refund_recipient,
            dst_token
        );
    }

    public fun i_deposit_message(
        caller: &signer,
        asset: FungibleAsset,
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
        state::when_not_paused();
        let amount = fungible_asset::amount(&asset);
        let metadata = fungible_asset::asset_metadata(&asset);
        let token = object::object_address(&metadata);
        state::is_in_limit(amount);
        state::deposit(asset);
        events::emit_funds_deposited_with_message_event(
            partner_id,
            amount,
            dest_chain_id_bytes,
            dest_amount,
            state::increase_nonce(),
            token,
            recipient,
            refund_recipient,
            dst_token,
            message
        );
    }

    public fun i_relay(
        caller: &signer,
        asset: FungibleAsset,
        // Relay Data
        src_chain_id: vector<u8>,
        deposit_id: u256,
        recipient: address,
        // Bytes
        forwarder_router_address: String
    ) {
        state::when_not_paused();
        let amount = fungible_asset::amount(&asset);
        let metadata = fungible_asset::asset_metadata(&asset);
        let dest_token = object::object_address(&metadata);
        state::is_in_limit(amount);

        let message_hash =
            utils::get_i_relay_msg_hash(
                amount,
                src_chain_id,
                deposit_id,
                dest_token,
                recipient,
                option::none<vector<u8>>()
            );
        assert!(!state::is_executed(message_hash), ERR_ALREADY_EXECUTED);
        state::set_executed(message_hash);

        primary_fungible_store::deposit(recipient, asset);
        events::emit_funds_paid_event(
            message_hash,
            signer::address_of(caller),
            deposit_id,
            state::increase_nonce(),
            src_chain_id,
            dest_token,
            amount,
            forwarder_router_address
        );
    }

    public fun i_relay_message(
        caller: &signer,
        asset: FungibleAsset,
        // Relay Data
        src_chain_id: vector<u8>, // bytes
        deposit_id: u256,
        recipient: vector<u8>, // [package_id][object_signer]][recipient]
        message: vector<u8>,
        // Bytes
        forwarder_router_address: String
    ) {
        state::when_not_paused();
        let amount = fungible_asset::amount(&asset);
        let metadata = fungible_asset::asset_metadata(&asset);
        let dest_token = object::object_address(&metadata);
        state::is_in_limit(amount);

        let (_package_id, handler_signer, recipient) = utils::decode_recipient(&recipient);
        let message_hash =
            utils::get_i_relay_msg_hash(
                amount,
                src_chain_id,
                deposit_id,
                dest_token,
                recipient,
                option::some<vector<u8>>(message)
            );
        assert!(!state::is_executed(message_hash), ERR_ALREADY_EXECUTED);
        primary_fungible_store::deposit(recipient, asset);
        pending_requests::add_execute_dapp_i_receive(
            message_hash,
            handler_signer,
            signer::address_of(caller),
            deposit_id,
            src_chain_id,
            dest_token,
            amount,
            message,
            forwarder_router_address,
        );
    }
}
