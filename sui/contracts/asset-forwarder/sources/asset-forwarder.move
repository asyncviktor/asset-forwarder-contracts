module asset_forwarder::asset_forwarder {
    use sui::object_bag::{Self, ObjectBag};
    use std::string::{Self, String};
    use sui::table::{Self, Table};
    use sui::coin::{Self, Coin};
    use asset_forwarder::events;
    use asset_forwarder::helper;
    use gateway::gateway_contract;
    use sui::transfer::Receiving;
    use router_protocol::reader;
    use std::type_name;
    
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Errors
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    const ERR_ALREADY_INITIALIZE: u64 = 0;
    const ERR_PAUSED: u64 = 1;
    const ERR_NOT_PAUSED: u64 = 2;
    const ERR_ALREADY_EXECUTED: u64 = 3;
    const ERR_INSUFFICIENT_BALANCE: u64 = 4;
    const ERR_NOT_IN_LIMIT: u64 = 5;
    const ERR_UNKNOWN_ROLE: u64 = 6;
    const ERR_ONLY_CREATOR: u64 = 7;

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  AdminCap | ResourceSetterCap | PauseCap
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    public struct AdminCap has key, store {
        id: UID
    }

    public struct PauseCap has key, store {
        id: UID
    }

    public struct ResourceSetterCap has key, store {
        id: UID
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Data Storage Struct
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
     
    #[allow(lint(coin_field))]
    public struct IRelayMessageArgsWithCoin<phantom T> has key, store {
        id: UID,
        creator: address,
        message_hash: vector<u8>,
        forwarder: address,
        deposit_id: u256,
        src_chain_id: vector<u8>, // Bytes32
        dest_token: String,
        packet: vector<u8>,
        forwarder_router_address: String,
        coin: Coin<T>,
    }

    public struct IRelayMessageArgsWithoutCoin has key, store {
        id: UID,
        message_hash: vector<u8>,
        forwarder: address,
        deposit_id: u256,
        src_chain_id: vector<u8>, // Bytes32
        dest_token: String,
        amount: u64,
        forwarder_router_address: String,
    }

    //NOTE: will have to check, whether object size limit can exceed or not
    public struct AssetForwarder has key, store {
        id: UID,
        // chain_id of this chain
        chain_id: String,
        // keccak256(bytes(router_middleware_address))
        router_middleware_base: vector<u8>,
        // deposit nonce counter
        deposit_nonce: u256,
        max_transfer_limit: u64,
        // hash -> is_executed?
        execute_record: Table<vector<u8>, bool>, // message_hash[u8;32] => true/false
        // bool suggesting if the contract is paused
        paused: bool,
        initialized: bool,
        // to store balances
        balances: ObjectBag,
        users_balance: Table<vector<u8>, u64>, // address + token_type => amount 
    }

    fun init(ctx: &mut TxContext) {
        let asset_forwarder = AssetForwarder {
            id: object::new(ctx),
            chain_id:string::utf8(vector[]),
            deposit_nonce: 0u256,
            execute_record: table::new(ctx),
            paused: false,
            initialized: false,
            balances: object_bag::new(ctx),
            router_middleware_base: vector::empty<u8>(),
            max_transfer_limit: 0u64,
            users_balance: table::new(ctx),
        };
        transfer::public_transfer(ResourceSetterCap {
            id: object::new(ctx)
        }, tx_context::sender(ctx));
        transfer::public_transfer(AdminCap {
            id: object::new(ctx)
        }, tx_context::sender(ctx));
        transfer::public_transfer(PauseCap {
            id: object::new(ctx)
        }, tx_context::sender(ctx));
        transfer::share_object(asset_forwarder);
    }

    public entry fun initialize(
        self: &mut AssetForwarder,
        _admin_cap: &mut AdminCap,
        chain_id: String,
        router_middleware_base: String,
        max_transfer_limit: u64,
        _ctx: &mut TxContext
    ) {
        assert!(!self.initialized, ERR_ALREADY_INITIALIZE);
        self.router_middleware_base = sui::hash::keccak256(string::as_bytes(&router_middleware_base));
        self.initialized = true;
        self.max_transfer_limit = max_transfer_limit;
        self.chain_id = chain_id;
        return
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Execute
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    public entry fun i_deposit_info_withdraw(
        self: &mut AssetForwarder,
        // Deposit Data
        deposit_id: u256,
        ctx: &mut TxContext
    ): u256 {
        when_not_paused(self);
        self.deposit_nonce=  self.deposit_nonce + 1u256;
        events::emit_deposit_info_update_event(
            string::utf8(vector[]),
            0,
            deposit_id,
            self.deposit_nonce,
            true,
            tx_context::sender(ctx),
        );
        self.deposit_nonce
    }

    public entry fun i_deposit_info_fee<T>(
        self: &mut AssetForwarder,
        coin: Coin<T>,
        // Deposit Data
        deposit_id: u256,
        ctx: &mut TxContext
    ): u256 {
        when_not_paused(self);
        let fee_amount = coin::value(&coin);
        is_in_limit(self, fee_amount);
        let src_token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        if(object_bag::contains(&self.balances, src_token)) {
            let prev: &mut Coin<T> = object_bag::borrow_mut(&mut self.balances, src_token);
            coin::join(prev, coin);
        } else {
            object_bag::add(&mut self.balances, src_token , coin);
        };

        self.deposit_nonce=  self.deposit_nonce + 1u256;
        events::emit_deposit_info_update_event(
            src_token,
            fee_amount,
            deposit_id,
            self.deposit_nonce,
            false,
            tx_context::sender(ctx),
        );
        self.deposit_nonce
    }

    public entry fun i_deposit<T>(
        self: &mut AssetForwarder,
        coin: Coin<T>,
        // Deposit Data
        partner_id: u128,
        dest_amount: u256,
        refund_recipient: address,
        dest_chain_id_bytes: vector<u8>,
        // Bytes
        dst_token: vector<u8>,
        recipient: vector<u8>,
        _ctx: &mut TxContext
    ): u256 {
        when_not_paused(self);
        let amount = coin::value(&coin);
        is_in_limit(self, amount);
        let src_token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        if(object_bag::contains(&self.balances, src_token)) {
            let prev: &mut Coin<T> = object_bag::borrow_mut(&mut self.balances, src_token);
            coin::join(prev, coin);
        } else {
            object_bag::add(&mut self.balances, src_token , coin);
        };
        self.deposit_nonce  =  self.deposit_nonce + 1u256;
        events::emit_funds_deposited_event(
            partner_id,
            amount,
            dest_chain_id_bytes,
            dest_amount,
            self.deposit_nonce,
            src_token,
            recipient,
            refund_recipient,
            dst_token
        );
        self.deposit_nonce
    }

    public entry fun i_deposit_message<T>(
        self: &mut AssetForwarder,
        coin: Coin<T>,
        // Deposit Data
        partner_id: u128,
        dest_amount: u256,
        refund_recipient: address,
        dest_chain_id_bytes: vector<u8>,
        // Bytes
        dst_token: vector<u8>,
        recipient: vector<u8>,
        message: vector<u8>,
        _ctx: &mut TxContext
    ): u256 {
        when_not_paused(self);
        let amount = coin::value(&coin);
        is_in_limit(self, amount);
        let src_token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        if(object_bag::contains(&self.balances, src_token)) {
            let prev: &mut Coin<T> = object_bag::borrow_mut(&mut self.balances, src_token);
            coin::join(prev, coin);
        } else {
            object_bag::add(&mut self.balances, src_token , coin);
        };
        self.deposit_nonce  =  self.deposit_nonce + 1u256;
        events::emit_funds_deposited_with_message_event(
            partner_id,
            amount,
            dest_chain_id_bytes,
            dest_amount,
            self.deposit_nonce,
            src_token,
            recipient,
            refund_recipient,
            dst_token,
            message
        );
        self.deposit_nonce
    }

    public entry fun i_relay<T>(
        self: &mut AssetForwarder,
        coin: Coin<T>,
        // Relay Data 
        src_chain_id: vector<u8>, // bytes
        deposit_id: u256,
        recipient: address,
        // Bytes
        forwarder_router_address: String,
        ctx: &mut TxContext
    ) {
        when_not_paused(self);
        let amount = coin::value(&coin);
        is_in_limit(self, amount);
        let dest_token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        //TODO: need to figure out dest_token validation, as forwarder can pass random token while passing correct dest_token as input, 
        // can be done via taking CoinMetadata<T> but let's data old token dont't have it then it will cause issue
        let message_hash = helper::get_i_relay_msg_hash(
            amount,
            src_chain_id,
            deposit_id,
            dest_token,
            recipient,
            object::uid_to_bytes(&self.id)
        );
        assert!(!table::contains(&self.execute_record, message_hash), ERR_ALREADY_EXECUTED);
        table::add(&mut self.execute_record, message_hash, true);

        transfer::public_transfer(coin, recipient);
        self.deposit_nonce  =  self.deposit_nonce + 1u256;
        events::emit_funds_paid_event(
            message_hash,
            tx_context::sender(ctx),
            self.deposit_nonce,
            deposit_id,
            src_chain_id, // Bytes32
            dest_token,
            amount,
            forwarder_router_address,
        )
    }

    public entry fun i_relay_message<T>(
        self: &mut AssetForwarder,
        coin: Coin<T>,
        // Relay Data
        src_chain_id: vector<u8>, // bytes
        deposit_id: u256,
        recipient: vector<u8>,
        message: vector<u8>,
        // Bytes
        forwarder_router_address: String,
        ctx: &mut TxContext
    ) {
        when_not_paused(self);
        let amount = coin::value(&coin);
        is_in_limit(self, amount);
        let dest_token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        //TODO: need to figure out dest_token validation, as forwarder can pass random token while passing correct dest_token as input, 
        // can be done via taking CoinMetadata<T> but let's data old token dont't have it then it will cause issue
        let message_hash = helper::get_i_relay_message_msg_hash(
            amount,
            src_chain_id,
            deposit_id,
            dest_token,
            recipient,
            message,
            object::uid_to_bytes(&self.id)
        );
        assert!(!table::contains(&self.execute_record, message_hash), ERR_ALREADY_EXECUTED);
        let (_mh_module_address, mh_object_id) = helper::get_handler_info(&recipient);

        //NOTE: USER Just Cann't Receive This Object And Take Coin, Instead They Have To Destroy By Calling get_handler_message_args
        let iargs = IRelayMessageArgsWithCoin {
            id: object::new(ctx),
            creator: tx_context::sender(ctx),
            message_hash,
            forwarder: tx_context::sender(ctx),
            deposit_id,
            src_chain_id,
            dest_token,
            packet: message,
            forwarder_router_address,
            coin,
        };
        transfer::public_transfer(iargs, mh_object_id)
    }

    public fun get_handler_message_args<T>(
        self: &AssetForwarder,
        iargs: IRelayMessageArgsWithCoin<T>,
        ctx: &mut TxContext
    ): (IRelayMessageArgsWithoutCoin, Coin<T>, String, vector<u8>) {
        when_not_paused(self);
        let IRelayMessageArgsWithCoin {
            id,
            creator: _,
            message_hash,
            forwarder,
            deposit_id,
            src_chain_id,
            dest_token,
            packet,
            forwarder_router_address,
            coin,
        } = iargs;
        id.delete();
        let iargs = IRelayMessageArgsWithoutCoin {
            id: object::new(ctx),
            message_hash,
            forwarder,
            deposit_id,
            src_chain_id,
            dest_token,
            amount: coin::value(&coin),
            forwarder_router_address,
        };
        (iargs, coin, dest_token, packet)
    }

   /**
    * @dev dapp can execute this fn only once for a given i_relay_with_message
    */
    public fun executed_i_relay_message(
        self: &mut AssetForwarder,
        iargs: IRelayMessageArgsWithoutCoin,
        exec_data: vector<u8>,
        exec_flag: bool
    ) {
        when_not_paused(self);
        self.deposit_nonce  =self.deposit_nonce + 1u256;
        let IRelayMessageArgsWithoutCoin{  
            id,
            message_hash,
            forwarder,
            deposit_id,
            src_chain_id,
            dest_token,
            amount,
            forwarder_router_address,
        } = iargs;
        id.delete();
        assert!(!table::contains(&self.execute_record, message_hash), ERR_ALREADY_EXECUTED);
        table::add(&mut self.execute_record, message_hash, true);
        events::emit_funds_paid_with_message_event(
            message_hash,
            forwarder,
            self.deposit_nonce,
            deposit_id,
            src_chain_id, // Bytes32
            dest_token,
            amount,
            exec_data,
            exec_flag,
            forwarder_router_address,
        );
    }

    public entry fun i_receive(self: &mut AssetForwarder, gateway_contract_obj: &mut gateway_contract::GatewayContract, sent: Receiving<gateway_contract::ExecuteDappIReceive>, ctx: &mut TxContext) {
        let execute_dapp: gateway_contract::ExecuteDappIReceive = transfer::public_receive(&mut self.id, sent);
        let (_request_sender, packet, _src_chain_id) = gateway_contract::get_i_receive_args(&execute_dapp);
        let reader = reader::new_reader(packet);
        let recipient = reader::read_address(&reader, 0);
        let tokens = reader::read_vector_bytes(&reader, 1);
        let amounts = reader::read_vector_u256(&reader, 2);
        let mut i = 0;
        while(i < tokens.length()) {
            // users_balance   
            let token = string::utf8(*vector::borrow(&tokens,i));
            let user_key = get_user_balances_key(recipient, &token);
            let amount: u64 = *amounts.borrow(i) as u64;
            if(table::contains(&self.users_balance, user_key)) {
                let prev_amount: &mut u64 = table::borrow_mut(&mut self.users_balance, user_key);
                *prev_amount = *prev_amount + amount;
            } else {
                table::add(&mut self.users_balance, user_key, amount);
            };
            i = i + 1;
        };
        gateway_contract::executed_i_receive_dapp(gateway_contract_obj, execute_dapp, vector[], true, ctx)
    }

    public entry fun withdraw_funds<T>(self: &mut AssetForwarder, amount: u64, ctx: &mut TxContext) {
        let src_token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        let user_key = get_user_balances_key(tx_context::sender(ctx), &src_token);
        let prev_amount: &mut u64 = table::borrow_mut(&mut self.users_balance, user_key);
        assert!(*prev_amount >= amount, ERR_INSUFFICIENT_BALANCE);
        *prev_amount = *prev_amount - amount;
        if(*prev_amount == 0) {
          let _ = table::remove(&mut self.users_balance, user_key);
        };
        let coin_balance: &mut Coin<T> = object_bag::borrow_mut(&mut self.balances, src_token);
        assert!(coin::value(coin_balance) >= amount, ERR_INSUFFICIENT_BALANCE);
        let take_amount = coin::split(coin_balance, amount, ctx);
        // sending to sender instead of taking recipient else some contract can take benefit to withdraw on behalf of user
        transfer::public_transfer(take_amount, tx_context::sender(ctx)) 
    }

    //TODO: Not Required: Only Admin
    public entry fun rescue<T>(self: &mut AssetForwarder, _admin_cap: &mut AdminCap, amount: u64, ctx: &mut TxContext) {
        let token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        let coin_balance: &mut Coin<T> = object_bag::borrow_mut(&mut self.balances, token);
        assert!(coin::value(coin_balance) >= amount, ERR_INSUFFICIENT_BALANCE);
        let take_amount = coin::split(coin_balance, amount, ctx);
        transfer::public_transfer(take_amount, tx_context::sender(ctx)) 
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Setters
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    public entry fun set_router_middleware_base(self: &mut AssetForwarder, _resource_setter_cap: &mut ResourceSetterCap, router_middleware_base: String, _ctx: &TxContext) {
        self.router_middleware_base = sui::hash::keccak256(string::as_bytes(&router_middleware_base));
    }

    public entry fun set_chain_id(self: &mut AssetForwarder, _resource_setter_cap: &mut ResourceSetterCap, chain_id: String, _ctx: &TxContext) {
        self.chain_id = chain_id;
    }

    public entry fun pause(self: &mut AssetForwarder, _pause_cap: &mut PauseCap, _ctx: &TxContext) {
        when_not_paused(self);
        self.paused = true;
    }

    public entry fun unpause(self: &mut AssetForwarder, _pause_cap: &mut PauseCap, __ctx: &TxContext) {
        when_paused(self);
        self.paused = false;
    }

    public entry fun grant_role(_admin_cap: &mut AdminCap, role_type: u8, grant_to: address, ctx: &mut TxContext) {
        if(role_type == 0){
            transfer::public_transfer(AdminCap{
                id: object::new(ctx)
            } ,grant_to)
        } else {
            if(role_type == 1) {
                transfer::public_transfer(ResourceSetterCap{
                    id: object::new(ctx)
                } ,grant_to)
            } else {
                if(role_type == 2) {
                    transfer::public_transfer(PauseCap{
                        id: object::new(ctx)
                    } ,grant_to)
                } else {
                    abort ERR_UNKNOWN_ROLE
                }
            }
        }
    }
    
    public entry fun revoke_pause_role(_admin_cap: &mut AdminCap, pause_cap: PauseCap, _ctx: &mut TxContext) {
        let PauseCap {
            id
        } = pause_cap;
        id.delete()
    }

    public entry fun revoke_resource_setter_role(_admin_cap: &mut AdminCap, resource_setter_cap: ResourceSetterCap, _ctx: &mut TxContext) {
        let ResourceSetterCap {
            id
        } = resource_setter_cap;
        id.delete()
    }

    public entry fun renounce_admin_cap(admin_cap : AdminCap, _ctx: &TxContext) {
        let AdminCap {
            id
        } = admin_cap;
        id.delete()
    }

    public entry fun renounce_pause_cap(pause_cap : PauseCap, _ctx: &TxContext) {
        let PauseCap {
            id
        } = pause_cap;
        id.delete()
    }

    public entry fun renounce_resource_setter_cap(resource_setter_cap : ResourceSetterCap, _ctx: &TxContext) {
        let ResourceSetterCap {
            id
        } = resource_setter_cap;
        id.delete()
    }

     ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Object Fn
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    /**
    * @dev Allows the forwarder to delete a message object and retrieve the stored coins.
    * A malicious forwarder could block the destination transfer by calling `i_relay_message` 
    * without executing the intended logic on the dApp contract.
    * 
    * Additionally, if one forwarder has already relayed a message, another forwarder could 
    * delete the message after the relay has been initiated.
    */
    public entry fun delete_i_relay_message_args<T>(self: &AssetForwarder, iargs: IRelayMessageArgsWithCoin<T>,  ctx: &TxContext) {
        when_not_paused(self);
        let IRelayMessageArgsWithCoin {
            id,
            creator,
            message_hash: _,
            forwarder: _,
            deposit_id: _,
            src_chain_id: _,
            dest_token:_,
            packet: _,
            forwarder_router_address: _,
            coin,
        } = iargs;
        id.delete();
        assert!(creator == tx_context::sender(ctx), ERR_ONLY_CREATOR);
        transfer::public_transfer(coin,creator)
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Getters
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    public entry fun get_contract_balance<T>(self: &AssetForwarder): u64 {
        let src_token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        let coin: &Coin<T> = object_bag::borrow(&self.balances, src_token);
        coin::value(coin)
    }

    public entry fun get_user_balance<T>(self: &AssetForwarder): u64 {
        let src_token = string::from_ascii(type_name::into_string(type_name::get<T>()));
        let coin: &Coin<T> = object_bag::borrow(&self.balances, src_token);
        coin::value(coin)
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Internals
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    fun get_user_balances_key(user: address, coin_type: &String): vector<u8> {
        let mut str = *string::as_bytes(coin_type);
        vector::append(&mut str,  sui::address::to_bytes(user));
        sui::hash::keccak256(&str)
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  Modifiers
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    fun when_not_paused(self: &AssetForwarder) {
        assert!(!self.paused, ERR_PAUSED);
    }

    fun when_paused(self: &AssetForwarder) {
        assert!(self.paused, ERR_NOT_PAUSED);
    }

    fun is_in_limit(self: &AssetForwarder, amount: u64) {
        assert!(amount <= self.max_transfer_limit, ERR_NOT_IN_LIMIT);
    }
}