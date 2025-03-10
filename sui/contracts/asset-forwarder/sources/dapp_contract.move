module asset_forwarder::dapp_contract {
    use std::string::{Self};
    use gateway::gateway_contract;
    use asset_forwarder::asset_forwarder;
    use sui::transfer::Receiving;
    use router_protocol::reader;
    use asset_forwarder::helper;

    public entry fun i_receive(self: &mut asset_forwarder::AssetForwarder, gateway_contract_obj: &mut gateway_contract::GatewayContract, sent: Receiving<gateway_contract::ExecuteDappIReceive>, ctx: &mut TxContext) {
        let execute_dapp: gateway_contract::ExecuteDappIReceive = transfer::public_receive(asset_forwarder::borrow_mut_id(self), sent);
        let (_request_sender, packet, _src_chain_id) = gateway_contract::get_i_receive_args(&execute_dapp);
        let reader = reader::new_reader(packet);
        let recipient = reader::read_address(&reader, 0);
        let tokens = reader::read_vector_bytes(&reader, 1);
        let amounts = reader::read_vector_u256(&reader, 2);
        let mut i = 0;
        while(i < tokens.length()) {
            // users_balance   
            let token = string::utf8(*vector::borrow(&tokens,i));
            let user_key = helper::get_user_balances_key(recipient, &token);
            let amount: u64 = *amounts.borrow(i) as u64;
            asset_forwarder:: add_withdrawable_balance(self, user_key, amount);
            i = i + 1;
        };
        gateway_contract::executed_i_receive_dapp(gateway_contract_obj, execute_dapp, vector[], true, ctx)
    }

}

