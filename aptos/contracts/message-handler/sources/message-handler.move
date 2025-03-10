module message_handler::message_handler {
    use std::option;
    use std::string::String;
    use std::signer;
    use aptos_framework::object;
    use aptos_std::smart_vector;
    use std::error;
    use gateway::gateway;
    use gateway::pending_request;
    use aptos_framework::fungible_asset::{Self, FungibleAsset};

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Errors
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    const ERR_ALREADY_INITIALIZED: u64 = 1;
    const ERR_PAUSED: u64 = 2;
    const ERR_NOT_PAUSED: u64 = 3;
    const ERR_INVALID_VALSET_NONCE: u64 = 4;
    const ERR_MALFORMED_NEW_VALIDATOR_SET: u64 = 5;
    const ERR_NONCE_ALREADY_EXECUTED: u64 = 6;
    const ERR_INCORRECT_CHECKPOINT: u64 = 7;
    const ERR_NOT_AUTHORIZED: u64 = 8;
    const ERR_EMPTY_RECIPIENT: u64 = 9;
    const ERR_ACK_NONCE_ALREADY_EXECUTED: u64 = 10;

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // State
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    const DAPP_STATE_SEED: vector<u8> = b"Dapp";
    struct DappStorage has key {
        owner: address
    }

    #[resource_group_member(group = aptos_framework::object::ObjectGroup)]
    /// Store the extend ref to generate signer
    struct ObjectController has key {
        extend_ref: object::ExtendRef
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Contructor
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    fun init_module(owner: &signer) {
        let constructor_ref = object::create_named_object(owner, DAPP_STATE_SEED);
        let dapp_signer = &object::generate_signer(&constructor_ref);
        let extend_ref = object::generate_extend_ref(&constructor_ref);
        move_to(dapp_signer, ObjectController { extend_ref });
    }

    public entry fun initialize_dapp(caller: &signer, owner: address) acquires ObjectController {
        assert!(signer::address_of(caller) == @deployer, ERR_NOT_AUTHORIZED);
        assert!(
            !exists<DappStorage>(get_object_address()),
            error::already_exists(ERR_ALREADY_INITIALIZED)
        );
        move_to(
            &get_signer(get_object_address()),
            DappStorage { owner }
        );
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Execute
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public entry fun set_dapp_metadata(
        _caller: &signer, 
        i_send_fee: option::Option<FungibleAsset>,
        fee_payer_address: String
    ) acquires ObjectController {
        // check of caller has owner role or no
        gateway::set_dapp_metadata(
            &get_signer(get_object_address()),
            i_send_fee,
            @dapp,
            fee_payer_address
        );
    }

    public fun i_send(
        _caller: &signer,
        i_send_fee: option::Option<FungibleAsset>,
        version: u128,
        route_amount: u64,
        route_recipient: String,
        dest_chain_id: String,
        request_metadata: vector<u8>,
        request_packet: vector<u8>
    ) acquires ObjectController {
        gateway::i_send(
            &get_signer(get_object_address()),
            i_send_fee,
            version,
            route_amount,
            route_recipient,
            dest_chain_id,
            request_metadata,
            request_packet
        );
    }

    //TODO: need to verify, caller should not be passed here, relayer should verify it
    public entry fun i_receive(message_hash: vector<u8>) acquires ObjectController {
        let object_address = get_object_address();
        let (message_hash_receipt, _request_sender, _packet, _src_chain_id) =
            pending_request::get_execute_dapp_i_receive(
                &get_signer(object_address), message_hash
            );
        pending_request::complete_i_receive(
            &get_signer(object_address),
            message_hash_receipt,
            vector[],
            true
        );
    }

    public entry fun i_ack(message_hash: vector<u8>) acquires ObjectController {
        let object_address = get_object_address();
        let (message_hash_receipt, _request_identifier, _exec_flag, _exec_data) =
            pending_request::get_execute_dapp_i_ack(
                &get_signer(object_address), message_hash
            );
        pending_request::complete_i_ack(
            &get_signer(object_address),
            message_hash_receipt,
            vector[],
            true
        );
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Internal
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    fun get_object_address(): address {
        object::create_object_address(&@dapp, DAPP_STATE_SEED)
    }

    fun get_signer(object_address: address): signer acquires ObjectController {
        let object_controller = borrow_global<ObjectController>(object_address);
        let object_signer =
            object::generate_signer_for_extending(&object_controller.extend_ref);
        object_signer
    }
}
