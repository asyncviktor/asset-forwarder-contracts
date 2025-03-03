module asset_forwarder::state {
    use std::string::String;
    use aptos_std::smart_table;
    use aptos_framework::object;
    use aptos_framework::primary_fungible_store;
    use aptos_framework::fungible_asset;
    use aptos_framework::fungible_asset::Metadata;
    use std::vector;

    friend asset_forwarder::asset_forwarder;
    friend asset_forwarder::dapp;

    const ERR_NOT_IN_LIMIT: u64 = 0;
    const ERR_PAUSED: u64 = 1;
    const ERR_NOT_PAUSED: u64 = 2;

    #[resource_group_member(group = aptos_framework::object::ObjectGroup)]
    /// Store the extend ref to generate signer
    struct ObjectController has key {
        extend_ref: object::ExtendRef
    }

    const STATE_SEED: vector<u8> = b"AssetForwarder";
    struct AssetForwarder has key {
        // chain_id of this chain
        chain_id: String,
        // keccak256(bytes(router_middleware_address))
        router_middleware_base: vector<u8>,
        // deposit nonce counter
        deposit_nonce: u256,
        max_transfer_limit: u64,
        // hash -> is_executed?
        execute_record: smart_table::SmartTable<vector<u8>, bool>, // message_hash[u8;32] => true/false
        // bool suggesting if the contract is paused
        paused: bool
    }

    public(friend) fun initialize_module(owner: &signer) {
        let constructor_ref = object::create_named_object(owner, state_seed());
        let asset_forwarder_signer = &object::generate_signer(&constructor_ref);
        let extend_ref = object::generate_extend_ref(&constructor_ref);
        move_to(asset_forwarder_signer, ObjectController { extend_ref });
    }

    public(friend) fun initialize_state(
        _owner: &signer,
        chain_id: String,
        router_middleware_base: vector<u8>,
        max_transfer_limit: u64
    ) acquires ObjectController {
        move_to(
            &get_signer(get_object_address()),
            AssetForwarder {
                chain_id,
                router_middleware_base,
                deposit_nonce: 0u256,
                max_transfer_limit,
                execute_record: smart_table::new(),
                paused: false
            }
        );
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Getters
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public(friend) fun is_initialized(): bool {
        exists<AssetForwarder>(get_object_address())
    }

    public(friend) fun get_object_address(): address {
        object::create_object_address(&@asset_forwarder, STATE_SEED)
    }

    public(friend) fun state_seed(): vector<u8> {
        STATE_SEED
    }

    #[view]
    public fun paused(): bool acquires AssetForwarder {
        borrow_global<AssetForwarder>(get_object_address()).paused
    }

    #[view]
    public fun chain_id(): String acquires AssetForwarder {
        borrow_global<AssetForwarder>(get_object_address()).chain_id
    }

    #[view]
    public fun get_deposit_nonce(): u256 acquires AssetForwarder {
        borrow_global<AssetForwarder>(get_object_address()).deposit_nonce
    }

    #[view]
    public fun get_max_transfer_limit(): u64 acquires AssetForwarder {
        borrow_global<AssetForwarder>(get_object_address()).max_transfer_limit
    }

    #[view]
    public fun is_executed(message_hash: vector<u8>): bool acquires AssetForwarder {
        smart_table::contains(
            &borrow_global<AssetForwarder>(get_object_address()).execute_record,
            message_hash
        )
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Setters Internal
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public(friend) fun increase_nonce(): u256 acquires AssetForwarder {
        let state = borrow_global_mut<AssetForwarder>(get_object_address());
        state.deposit_nonce = state.deposit_nonce + 1;
        state.deposit_nonce
    }

    public(friend) fun set_executed(message_hash: vector<u8>) acquires AssetForwarder {
        smart_table::add(
            &mut borrow_global_mut<AssetForwarder>(get_object_address()).execute_record,
            message_hash,
            true
        )
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Manage Funds
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public(friend) fun deposit(asset: fungible_asset::FungibleAsset) {
        primary_fungible_store::deposit(get_object_address(), asset);
    }

    public(friend) fun withdraw(
        recipient: address, tokens: vector<address>, amounts: vector<u64>
    ) acquires ObjectController {
        let owner: &signer = &get_signer(get_object_address());
        let n = vector::length(&tokens);
        for (i in 0..n) {
            let metadata: object::Object<Metadata> =
                object::address_to_object(*vector::borrow(&tokens, i));
            let asset =
                primary_fungible_store::withdraw(
                    owner, metadata, *vector::borrow(&amounts, i)
                );
            primary_fungible_store::deposit(recipient, asset);
        }
    }

    public(friend) fun get_signer(object_address: address): signer acquires ObjectController {
        let object_controller = borrow_global<ObjectController>(object_address);
        let object_signer =
            object::generate_signer_for_extending(&object_controller.extend_ref);
        object_signer
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Modifiers
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public fun when_not_paused() acquires AssetForwarder {
        assert!(!paused(), ERR_PAUSED);
    }

    public fun when_paused() acquires AssetForwarder {
        assert!(paused(), ERR_NOT_PAUSED);
    }

    public fun is_in_limit(amount: u64) acquires AssetForwarder {
        assert!(
            amount > 0 && amount <= get_max_transfer_limit(),
            ERR_NOT_IN_LIMIT
        );
    }
}
