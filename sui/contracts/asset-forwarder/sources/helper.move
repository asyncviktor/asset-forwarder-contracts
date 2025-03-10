module asset_forwarder::helper {
    use router_protocol::writer;
    use std::string::{Self, String};

    public(package) fun get_i_relay_msg_hash(
        amount: u64,
        src_chain_id: vector<u8>, // bytes
        deposit_id: u256,
        dest_token: String,
        recipient: address,
        self_object_id: vector<u8>, // self object id will be constent though out
    ): vector<u8> {
        let mut writer = writer::new_writer(6);
        writer.write_u256(amount as u256);
        writer.write_bytes(src_chain_id);
        writer.write_u256(deposit_id);
        writer.write_string(dest_token);
        writer.write_address(recipient);
        writer.write_bytes(self_object_id);
        sui::hash::keccak256(&writer.into_bytes())
    }
    
    public(package) fun get_i_relay_message_msg_hash(
        amount: u64,
        src_chain_id: vector<u8>, // bytes
        deposit_id: u256,
        dest_token: String,
        recipient: vector<u8>,
        message: vector<u8>, // bytes
        self_object_id: vector<u8>, // self object id will be constent though out
    ): vector<u8> {
         let mut writer = writer::new_writer(7);
        writer.write_u256(amount as u256);
        writer.write_bytes(src_chain_id);
        writer.write_u256(deposit_id);
        writer.write_string(dest_token);
        writer.write_bytes(recipient);
        writer.write_bytes(self_object_id);
        writer.write_bytes(message);
        sui::hash::keccak256(&writer.into_bytes())
    }

    public(package) fun get_handler_info(
        handler_address: &vector<u8>
    ): (address,address) { // module address,module object id 
        let mut module_vec:vector<u8> = vector::empty<u8>();
        let mut obj_vec:vector<u8> = vector::empty<u8>();

        let mut i: u64 = 0; 
        while(i < 32) {
            let b = vector::borrow(handler_address,i);
            vector::push_back(&mut module_vec, *b);
            i = i + 1;
        };
        i = 32;
        while(i < 64) {
            let b = vector::borrow(handler_address,i);
            vector::push_back(&mut obj_vec, *b);
            i = i + 1;
        };
        (sui::address::from_bytes(module_vec), sui::address::from_bytes(obj_vec))
    }

    public(package) fun get_user_balances_key(user: address, coin_type: &String): vector<u8> {
        let mut str = *string::as_bytes(coin_type);
        vector::append(&mut str,  sui::address::to_bytes(user));
        sui::hash::keccak256(&str)
    }
}