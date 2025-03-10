module asset_forwarder::pending_requests {
    use std::signer;
    use std::vector;
    use std::string::String;
    use aptos_std::smart_table;
    use aptos_std::smart_vector;
    use asset_forwarder::state;
    use asset_forwarder::events;
    use aptos_framework::fungible_asset;

    friend asset_forwarder::asset_forwarder;

    const EUNAUTHORIZED: u64 = 0;
    const ENOT_EXIST: u64 = 1;

    struct MessageHashReceipt {
        message_hash: vector<u8>
    }

    struct ExecuteIRelayMessage has store {
        message_hash: vector<u8>,
        dapp_signer: address,
        forwarder: address,
        deposit_id: u256,
        src_chain_id: vector<u8>,
        dest_token: address,
        dest_amount: u64,
        packet: vector<u8>,
        forwarder_router_address: String
    }

    struct PendingRequest has key {
        // message hash[Bytes32] => data
        i_relay_message_requests: smart_table::SmartTable<vector<u8>, ExecuteIRelayMessage>,
        // dapp pending request: object signer => vector<message_hash>
        handler_pending_i_relay_message_requests: smart_table::SmartTable<address, smart_vector::SmartVector<vector<u8>>>
    }

    public(friend) fun initialize_state(object_signer: &signer) {
        move_to(
            object_signer,
            PendingRequest {
                i_relay_message_requests: smart_table::new(),
                handler_pending_i_relay_message_requests: smart_table::new()
            }
        );
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Getters
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public fun get_execute_dapp_i_receive(
        caller: &signer, message_hash: vector<u8>
    ): (MessageHashReceipt, fungible_asset::FungibleAsset, vector<u8>) acquires PendingRequest {
        let request =
            smart_table::borrow(
                &borrow_global<PendingRequest>(state::get_object_address()).i_relay_message_requests,
                message_hash
            );
        assert!(request.dapp_signer == signer::address_of(caller), EUNAUTHORIZED);
        let object_signer: &signer = &state::get_signer(state::get_object_address());
        let asset =
            state::withdraw_asset(
                object_signer,
                request.dest_token,
                request.dest_amount
            );
        (MessageHashReceipt { message_hash }, asset, request.packet)
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Setters
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public(friend) fun add_execute_dapp_i_receive(
        message_hash: vector<u8>,
        dapp_signer: address,
        forwarder: address,
        deposit_id: u256,
        src_chain_id: vector<u8>,
        dest_token: address,
        dest_amount: u64,
        packet: vector<u8>,
        forwarder_router_address: String,
    ) acquires PendingRequest {
        let state = borrow_global_mut<PendingRequest>(state::get_object_address());
        insert_message_hash(
            &mut state.handler_pending_i_relay_message_requests, dapp_signer, message_hash
        );
        // will abort if already added
        smart_table::add(
            &mut state.i_relay_message_requests,
            message_hash,
            ExecuteIRelayMessage {
                message_hash,
                dapp_signer,
                forwarder,
                deposit_id,
                src_chain_id,
                dest_token,
                dest_amount,
                packet,
                forwarder_router_address,
            }
        );
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Execute
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public fun complete_i_relay_message(
        caller: &signer,
        data: MessageHashReceipt,
        exec_data: vector<u8>,
        exec_flag: bool
    ) acquires PendingRequest {
        let state = borrow_global_mut<PendingRequest>(state::get_object_address());
        let MessageHashReceipt { message_hash } = data;
        let request = smart_table::borrow(&state.i_relay_message_requests, message_hash);
        assert!(request.dapp_signer == signer::address_of(caller), EUNAUTHORIZED);
        assert!(!state::is_executed(message_hash));
        state::set_executed(message_hash);

        events::emit_funds_paid_with_message_event(
            message_hash,
            request.forwarder,
            state::increase_nonce(),
            request.src_chain_id, 
            request.dest_token,
            request.dest_amount,
            exec_data,
            exec_flag,
            request.forwarder_router_address
        );        
        remove_message_hash(
            &mut state.handler_pending_i_relay_message_requests,
            request.dapp_signer,
            &message_hash
        );
        destroy_execut_i_relay_message(
            smart_table::remove(&mut state.i_relay_message_requests, message_hash)
        );
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Internal
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    fun destroy_execut_i_relay_message(v: ExecuteIRelayMessage) {
        let ExecuteIRelayMessage {
                message_hash: _,
                dapp_signer: _,
                forwarder: _,
                deposit_id: _,
                src_chain_id: _,
                dest_token: _,
                dest_amount: _,
                packet: _,
                forwarder_router_address: _,
        } = v;
    }

    fun insert_message_hash(
        state: &mut smart_table::SmartTable<address, smart_vector::SmartVector<vector<u8>>>,
        dapp_signer: address,
        message_hash: vector<u8>
    ) {
        if (smart_table::contains(state, dapp_signer)) {
            smart_vector::push_back(
                smart_table::borrow_mut(state, dapp_signer),
                message_hash
            );
        } else {
            smart_table::add(
                state,
                dapp_signer,
                smart_vector::singleton(message_hash)
            );
        };
    }

    fun remove_message_hash(
        state: &mut smart_table::SmartTable<address, smart_vector::SmartVector<vector<u8>>>,
        dapp_signer: address,
        message_hash: &vector<u8>
    ) {
        let state = smart_table::borrow_mut(state, dapp_signer);
        //NOTE: length will be small only max 100
        let (exist, index) = smart_vector::index_of(state, message_hash);
        assert!(exist, ENOT_EXIST);
        smart_vector::remove(state, index);
    }
}
