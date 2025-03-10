#[test_only]
module asset_forwarder::tests {
    use asset_forwarder::helper;
    use std::string::{Self, String};
    use sui::test_scenario;
    use sui::test_utils;
    use std::debug;
    use router_protocol::writer;

    #[test]
    fun i_send_with_zero_fee() { 
        let amount = 10;
        let src_chain_id = vector [
            52, 51, 49, 49, 51, 0, 0, 0, 0,
            0,  0,  0,  0,  0, 0, 0, 0, 0,
            0,  0,  0,  0,  0, 0, 0, 0, 0,
            0,  0,  0,  0,  0
        ];

        let deposit_id = 99;
        let dest_token = vector[
            97,  97, 99, 52,  51,  54,  56,  56,  57,  49,  48, 50,
        57,  51, 52, 99, 101,  48, 102,  56,  98,  54,  52, 55,
        55, 100, 50, 99,  57, 102,  51, 100, 102, 101,  99, 50,
        57,  53, 56, 50,  52, 102,  98, 102,  48,  97,  57, 97,
        51,  52, 52, 97,  53, 101,  53,  48, 102,  54, 101, 98,
        50,  48, 54, 49,  58,  58, 117, 115, 100, 116,  58, 58,
        85,  83, 68, 84
        ];

        let recipient = @0x9c87d99d43e8417c0c65990bbf6974926f76a0242e321444882050c49513c9f6;
        let  self_object_id = object::id_to_bytes(&object::id_from_address(@0xccf53fb5b057f6ff1190c58bf177b61b3dfee452730f1b34cb1dd6f200005cb6));
        let message_hash = helper::get_i_relay_msg_hash(
            amount as u64,
            src_chain_id,
            99,
            string::utf8(dest_token),
            recipient,
            object::id_to_bytes(&object::id_from_address(@0xccf53fb5b057f6ff1190c58bf177b61b3dfee452730f1b34cb1dd6f200005cb6))
        );
        debug::print(&message_hash);

        let mut writer = writer::new_writer(6);
        writer.write_u256(amount as u256);
        writer.write_bytes(src_chain_id);
        writer.write_u256(deposit_id);
        writer.write_string(string::utf8(dest_token));
        writer.write_address(recipient);
        writer.write_bytes(self_object_id);

        debug::print(&writer.into_bytes());
    }
}