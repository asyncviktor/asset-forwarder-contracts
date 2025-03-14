module asset_forwarder::dapp {
    use asset_forwarder::state;
    use std::vector;
    use std::from_bcs;
    use gateway::pending_requests;

    #[test_only]
    use std::debug;

    const EINVALID_LENGTH: u64 = 0;

    public entry fun i_receive(message_hash: vector<u8>) {
        let object_address = state::get_object_address();
        let (message_hash_receipt, _request_sender, packet, _src_chain_id) =
            pending_requests::get_execute_dapp_i_receive(
                &state::get_signer(object_address), message_hash
            );
        let (recipient, tokens, amounts) = decode_packet(packet);

       //TODO: balance not there fail it
        state::withdraw(recipient, tokens, amounts);
        pending_requests::complete_i_receive(
            &state::get_signer(object_address),
            message_hash_receipt,
            vector[],
            true
        );
    }

    fun decode_packet(packet: vector<u8>): (address, vector<address>, vector<u64>) {
        let offset = 0;
        let tokens: vector<address> = vector[];
        let amounts: vector<u64> = vector[];
        let recipient: address =
            from_bcs::to_address(vector::slice(&packet, offset, offset + 32));
        offset = offset + 32;
        let tokens_length = from_bcs::to_u32(vector::slice(&packet, offset, offset + 4));
        offset = offset + 4;
        for (i in 0..tokens_length) {
            vector::push_back(
                &mut tokens,
                from_bcs::to_address(vector::slice(&packet, offset, offset + 32))
            );
            offset = offset + 32;
        };
        let amounts_length = from_bcs::to_u32(vector::slice(&packet, offset, offset + 4));
        assert!(tokens_length == amounts_length, EINVALID_LENGTH);
        offset = offset + 4;
        for (i in 0..amounts_length) {
            vector::push_back(
                &mut amounts,
                from_bcs::to_u64(vector::slice(&packet, offset, offset + 8))
            );
            offset = offset + 8;
        };
        (recipient, tokens, amounts)
    }

    #[test]
    public fun test_decode_packet() {
        let expected_recipient: address =
            @0x8669af6c531f7da9f2ec956f3a2e175ef3d2339fafc7a7e7792187f3aef44d62;
        let expected_tokens: vector<address> = vector[
            @0xe3bd9e89d7ce9893c37e6924c53d77da296f732cb76b5e391b3135b311815b29,
            @0x8769af6c531f7da9f2ec956f3a2e175ef3d2339fafc7a7e7792187f3aef44d62
        ];
        let expected_amounts: vector<u64> = vector[1212223, 102229090];

        let (recipient, tokens, amounts) =
            decode_packet(
                x"8669af6c531f7da9f2ec956f3a2e175ef3d2339fafc7a7e7792187f3aef44d6202000000e3bd9e89d7ce9893c37e6924c53d77da296f732cb76b5e391b3135b311815b298769af6c531f7da9f2ec956f3a2e175ef3d2339fafc7a7e7792187f3aef44d62020000003f7f12000000000062e4170600000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000"
            );
        assert!(recipient == expected_recipient);
        assert!(tokens == expected_tokens);
        assert!(amounts == expected_amounts);
    }
}
