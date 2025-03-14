module external_bridge::external_bridge {
    use std::error;
    use std::signer;
    use aptos_framework::event;
    use aptos_std::smart_table;

    use aptos_framework::object;
    use token_messenger_minter::token_messenger;
    use aptos_framework::fungible_asset;
    use aptos_framework::fungible_asset::{FungibleAsset};
    use aptos_framework::object::object_address;
    use aptos_framework::coin;

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Seeds
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    const STATE_SEED: vector<u8> = b"ExternalBridge";

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Errors
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    const ERR_ALREADY_INITIALIZED: u64 = 0;
    const ERR_PAUSED: u64 = 1;
    const ERR_NOT_PAUSED: u64 = 2;
    const ERR_UNKNOWN_ROLE: u64 = 3;
    const DST_NOT_EXIST: u64 = 4;
    const ERR_ZERO_AMOUNT: u64 = 5;
    const INSUFFICIENT_FEE: u64 = 6;
    const ONLY_PAUSER: u64 = 6;
    const ONLY_OWNER: u64 = 6;

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Events
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    #[event]
    struct IUSDCDeposited has drop, store {
        tx_type: u8,
        partner_id: u128,
        amount: u64,
        dest_chain_id_bytes: vector<u8>,
        usdc_nonce: u64,
        token: address,
        recipient: address,
        depositor: address,
        data: vector<u8>
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // State
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    #[resource_group_member(group = aptos_framework::object::ObjectGroup)]
    /// Store the extend ref to generate signer
    struct ObjectController has key {
        extend_ref: object::ExtendRef
    }

    struct DestDetail has store, drop, copy {
        domain_id: u32,
        base_fee: u64,
        ata_creation_fee: u64
    }

    #[resource_group_member(group = aptos_framework::object::ObjectGroup)]
    struct ExternalBridge has key {
        initialized: bool,
        paused: bool,
        pauser: address,
        owner: address,
        dst_details: smart_table::SmartTable<vector<u8>, DestDetail>,
    }

    public(friend) fun get_object_address(): address {
        object::create_object_address(&@external_bridge, STATE_SEED)
    }

    /// Generate signer from the `ExtendRef`
    fun get_signer(): signer acquires ObjectController {
        let object_address = get_object_address();
        let object_controller = borrow_global<ObjectController>(object_address);
        let object_signer =
            object::generate_signer_for_extending(&object_controller.extend_ref);
        object_signer
    }

    fun init_module(owner: &signer) {
        let constructor_ref = object::create_named_object(owner, STATE_SEED);
        let external_bridge_signer = &object::generate_signer(&constructor_ref);

         move_to(
            external_bridge_signer,
            ExternalBridge {
                initialized: false,
                paused: false,
                pauser: @deployer,
                owner: @deployer,
                dst_details: smart_table::new()
            }
        );
        let extend_ref = object::generate_extend_ref(&constructor_ref);
        move_to(external_bridge_signer, ObjectController { extend_ref });
    }

    public fun i_deposit_usdc(
        caller: &signer,
        asset: FungibleAsset,
        tx_type: u8,
        partner_id: u128,
        dest_chain_id_bytes: vector<u8>,
        mint_recipient: address,
        data: vector<u8>
    ) acquires ExternalBridge {
        let state = borrow_global_mut<ExternalBridge>(get_object_address());
        when_not_paused(state);
        assert!(
            smart_table::contains(
                &state.dst_details,
                dest_chain_id_bytes
            ),
            error::invalid_argument(DST_NOT_EXIST)
        );
        let dst_details: &DestDetail =
            smart_table::borrow(
                &state.dst_details,
                dest_chain_id_bytes
            );

        let total_fee: u64 = dst_details.base_fee;
        if (tx_type > 1) {
            total_fee = total_fee + dst_details.ata_creation_fee;
        };
        if (total_fee > 0) {
            let withdrawn_coin = coin::withdraw<aptos_framework::aptos_coin::AptosCoin>(caller, total_fee);
            aptos_framework::aptos_account::deposit_coins<aptos_framework::aptos_coin::AptosCoin>(get_object_address(), withdrawn_coin);
        };

        let metadata = fungible_asset::metadata_from_asset(&asset);
        let amount = fungible_asset::amount(&asset);
        let usdc_nonce =
            token_messenger::deposit_for_burn(
                caller,
                asset,
                dst_details.domain_id,
                mint_recipient
            );
        event::emit(
            IUSDCDeposited {
                tx_type,
                partner_id,
                amount,
                dest_chain_id_bytes,
                usdc_nonce,
                token: object_address(&metadata),
                recipient: mint_recipient, // 32 bytes vector
                depositor: signer::address_of(caller),
                data
            }
        );
    }

    public entry fun rescue_fee(
        caller: &signer,
        recipient: address,
        amount: u64
    ) acquires ExternalBridge, ObjectController {
        let state = borrow_global_mut<ExternalBridge>(get_object_address());
        only_owner(caller, state);
        let withdrawn_coin = coin::withdraw<aptos_framework::aptos_coin::AptosCoin>(&get_signer(), amount);
        coin::deposit(recipient, withdrawn_coin);
    }

    public entry fun set_dest_details(
        caller: &signer,
        dest_chain_id_bytes: vector<u8>,
        domain_id: u32,
        base_fee: u64,
        ata_creation_fee: u64
    ) acquires ExternalBridge {
        let state = borrow_global_mut<ExternalBridge>(get_object_address());
        only_owner(caller, state);
        smart_table::upsert(
            &mut state.dst_details,
            dest_chain_id_bytes,
            DestDetail { domain_id, base_fee, ata_creation_fee }
        );
    }

    public entry fun unset_dest_details(
        caller: &signer, 
        dest_chain_id_bytes: vector<u8>
    ) acquires ExternalBridge {
        let state = borrow_global_mut<ExternalBridge>(get_object_address());
        only_owner(caller, state);
        assert!(
            smart_table::contains(
                &state.dst_details,
                dest_chain_id_bytes
            ), 
            error::invalid_argument(DST_NOT_EXIST) 
        );
        smart_table::remove(&mut state.dst_details, dest_chain_id_bytes);
    }

    public entry fun pause(caller: &signer) acquires ExternalBridge {
        let state = borrow_global_mut<ExternalBridge>(get_object_address());
        only_pauser(caller, state);
        when_not_paused(state);
        state.paused = true;
    }

    public entry fun unpause(caller: &signer) acquires ExternalBridge {
        let state = borrow_global_mut<ExternalBridge>(get_object_address());
        only_pauser(caller, state);
        when_paused(state);
        state.paused = false;
    }

    public entry fun set_owner(caller: &signer, owner: address) acquires ExternalBridge {
        let state = borrow_global_mut<ExternalBridge>(get_object_address());
        only_owner(caller, state);
        state.owner = owner;
    }

    public entry fun set_pauser(caller: &signer, pauser: address) acquires ExternalBridge {
        let state = borrow_global_mut<ExternalBridge>(get_object_address());
        only_pauser(caller, state);
        state.pauser = pauser;
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // View Functions
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    #[view]
    public fun get_dst_details(dest_chain_id_bytes: vector<u8>): DestDetail acquires ExternalBridge {
        let state = borrow_global<ExternalBridge>(get_object_address());
         assert!(
            smart_table::contains(
                &state.dst_details,
                dest_chain_id_bytes
            ), 
            error::invalid_argument(DST_NOT_EXIST) 
        );
        *smart_table::borrow(
            &state.dst_details,
            dest_chain_id_bytes
        )
    }

    #[view]
    public fun get_owner(): address acquires ExternalBridge {
        let state = borrow_global<ExternalBridge>(get_object_address());
        state.owner
    }

    #[view]
    public fun get_pauser(): address acquires ExternalBridge {
        let state = borrow_global<ExternalBridge>(get_object_address());
        state.pauser
    }

    #[view]
    public fun get_paused(): bool acquires ExternalBridge {
        let state = borrow_global<ExternalBridge>(get_object_address());
        state.paused
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    // Modifiers
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    fun only_pauser(caller: &signer, state: &ExternalBridge) {
        assert!(signer::address_of(caller) == state.pauser, ONLY_PAUSER);
    }

    fun only_owner(caller: &signer, state: &ExternalBridge) {
        assert!(signer::address_of(caller) == state.owner, ONLY_OWNER);
    }

    fun when_not_paused(state: &ExternalBridge) {
        assert!(!state.paused, ERR_PAUSED);
    }

    fun when_paused(state: &ExternalBridge) {
        assert!(state.paused, ERR_NOT_PAUSED);
    }

}
