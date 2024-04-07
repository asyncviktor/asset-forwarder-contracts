module message_handler::message_handler {
    use asset_forwarder::asset_forwarder::{Self, AssetForwarder};
    use sui::transfer::{Self, Receiving};
    use sui::tx_context::{Self, TxContext};
    use router_protocol::reader;
    use sui::address;
    use sui::coin::{Self, Coin};

    public struct MessageHandler has key, store {
        id: UID
    }

    public struct MESSAGE_HANDLER has drop {}

    fun init(
            _witness: MESSAGE_HANDLER,
            ctx: &mut TxContext) 
        {
        let message_handler = MessageHandler {
            id: object::new(ctx)
        };
        transfer::share_object(message_handler)
    }

    public entry fun i_deposit_info_withdraw(
        self: &mut MessageHandler,
        asset_forwarder: &mut AssetForwarder,
        // Deposit Data
        deposit_id: u256,
        ctx: &mut TxContext
    ): u256 {
        asset_forwarder::i_deposit_info_withdraw(
            asset_forwarder,
            deposit_id,
            ctx
        )
    }

    public entry fun i_deposit_info_fee<T>(
        self: &mut MessageHandler,
        asset_forwarder: &mut AssetForwarder,
        coin: Coin<T>,
        // Deposit Data
        deposit_id: u256,
        ctx: &mut TxContext
    ): u256 {
        asset_forwarder::i_deposit_info_fee<T>(
            asset_forwarder,
            coin,
            deposit_id,
            ctx
        )
    }

    public entry fun i_deposit<T>(
        self: &mut MessageHandler,
        asset_forwarder: &mut AssetForwarder,
        coin: Coin<T>,
        // Deposit Data
        partner_id: u128,
        dest_amount: u256,
        refund_recipient: address,
        dest_chain_id_bytes: vector<u8>,
        // Bytes
        dst_token: vector<u8>,
        recipient: vector<u8>,
        ctx: &mut TxContext
    ): u256 {
        asset_forwarder::i_deposit<T>(
            asset_forwarder,
            coin,
            partner_id,
            dest_amount,
            refund_recipient,
            dest_chain_id_bytes,
            dst_token,
            recipient,
            ctx
        )
    }

    public entry fun i_deposit_message<T>(
        self: &mut MessageHandler,
        asset_forwarder: &mut AssetForwarder,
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
        ctx: &mut TxContext
    ): u256 {
        asset_forwarder::i_deposit_message<T>(
            asset_forwarder,
            coin,
            partner_id,
            dest_amount,
            refund_recipient,
            dest_chain_id_bytes,
            dst_token,
            recipient,
            message,
            ctx
        )
    } 

    public entry fun handle_message<T>(self: &mut MessageHandler, asset_forwarder: &mut asset_forwarder::AssetForwarder, sent: Receiving<asset_forwarder::IRelayMessageArgsWithCoin<T>>, ctx: &mut TxContext) {
        let iargs_with_coin = transfer::public_receive(&mut self.id, sent);
        let (iargs_without_coin, sent_coin, dest_token_id, packet) =  asset_forwarder::get_handler_message_args<T>(asset_forwarder, iargs_with_coin, ctx);
        let reader = reader::new_reader(packet);
        let recipient = address::from_bytes(reader::read_bytes(&reader, 0));
        transfer::public_transfer(sent_coin, recipient);
        asset_forwarder::executed_i_relay_message(asset_forwarder, iargs_without_coin, vector[], true)
    }
}   