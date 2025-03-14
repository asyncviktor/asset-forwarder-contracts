module message_handler::message_handler {
    use std::signer;
    use aptos_framework::object;
    use std::error;
    use asset_forwarder::pending_requests;
    use aptos_framework::primary_fungible_store;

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

    const MESSAGE_HANDLER_STATE_SEED: vector<u8> = b"message-handler";
    struct MessageHandlerStorage has key {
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
        let constructor_ref = object::create_named_object(owner, MESSAGE_HANDLER_STATE_SEED);
        let message_handler_signer = &object::generate_signer(&constructor_ref);
        let extend_ref = object::generate_extend_ref(&constructor_ref);
        move_to(message_handler_signer, ObjectController { extend_ref });
    }

    public entry fun initialize_message_handler(caller: &signer, owner: address) acquires ObjectController {
        assert!(signer::address_of(caller) == @deployer, ERR_NOT_AUTHORIZED);
        assert!(
            !exists<MessageHandlerStorage>(get_object_address()),
            error::already_exists(ERR_ALREADY_INITIALIZED)
        );
        move_to(
            &get_signer(get_object_address()),
            MessageHandlerStorage { owner }
        );
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Execute
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    //TODO: need to verify, caller should not be passed here, relayer should verify it
    public entry fun handle_message(message_hash: vector<u8>) acquires ObjectController {
        let object_address = get_object_address();
        let (message_hash_receipt, asset, _message) =
            pending_requests::get_execute_dapp_i_receive(
                &get_signer(object_address), message_hash
            );
        primary_fungible_store::deposit(object_address, asset);
        pending_requests::complete_i_relay_message(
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
        object::create_object_address(&@message_handler, MESSAGE_HANDLER_STATE_SEED)
    }

    fun get_signer(object_address: address): signer acquires ObjectController {
        let object_controller = borrow_global<ObjectController>(object_address);
        let object_signer =
            object::generate_signer_for_extending(&object_controller.extend_ref);
        object_signer
    }
}
