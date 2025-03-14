module asset_forwarder::utils {
    use std::vector;
    use std::bcs;
    use std::aptos_hash;
    use std::option;
    use std::from_bcs;

    #[test_only]
    use std::debug;

    public fun decode_recipient(recipient: &vector<u8>): (address, address, address) {
        (
            from_bcs::to_address(vector::slice(recipient, 0, 32)), // package_id
            from_bcs::to_address(vector::slice(recipient, 32, 64)), // object signer
            from_bcs::to_address(vector::slice(recipient, 64, 96))  // recipient
        ) 
    }

    public fun get_i_relay_msg_hash(
        amount: u64,
        src_chain_id: vector<u8>, // bytes
        deposit_id: u256,
        dest_token: address,
        recipient: address,
        message: option::Option<vector<u8>>
    ): vector<u8> {
        let writer = vector::empty();
        vector::append(&mut writer, bcs::to_bytes(&amount));
        vector::append(&mut writer, bcs::to_bytes(&src_chain_id));
        vector::append(&mut writer, bcs::to_bytes(&deposit_id));
        vector::append(&mut writer, bcs::to_bytes(&dest_token));
        vector::append(&mut writer, bcs::to_bytes(&recipient));
        vector::append(&mut writer, bcs::to_bytes(&@asset_forwarder));
        if (option::is_some(&message)) {
            vector::append(&mut writer, bcs::to_bytes(&option::extract(&mut message)));
        };
        aptos_hash::keccak256(writer)
    }

    #[test]
    public fun test_get_i_relay_msg_hash() {
        let message_hash =
            get_i_relay_msg_hash(
                190,
                x"3433313133000000000000000000000000000000000000000000000000000000",
                10,
                @0xa,
                @0x9c87d99d43e8417c0c65990bbf6974926f76a0242e321444882050c49513c9f6,
                option::none()
            );
        assert!(
            message_hash
                == x"7563edd04a8fffbe487fdc2105e4d671686501d092232f1cb93d6e1957dffafd"
        );
    }
}
