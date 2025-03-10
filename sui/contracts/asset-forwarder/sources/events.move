module asset_forwarder::events{
    use std::string::{String};
    use sui::event;
    
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  FundsDeposited
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public struct FundsDeposited has drop, copy {
        partner_id: u128,
        amount: u64, //NOTE: coin standard follows u64
        dest_chain_id_bytes: vector<u8>,
        dest_amount: u256,
        deposit_id: u256,
        src_token: String, 
        recipient: vector<u8>,
        depositor: address,
        dest_token: vector<u8>,
    }

    public(package) fun emit_funds_deposited_event(
        partner_id: u128,
        amount: u64,
        dest_chain_id_bytes: vector<u8>,
        dest_amount: u256,
        deposit_id: u256,
        src_token: String,
        recipient: vector<u8>,
        depositor: address,
        dest_token: vector<u8>,
    ) {
        event::emit(
            FundsDeposited {
                partner_id,
                amount,
                dest_chain_id_bytes,
                dest_amount,
                deposit_id,
                src_token,
                recipient,
                depositor,
                dest_token
            }        
        )
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  FundsDepositedWithMessage
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    
    public struct FundsDepositedWithMessage has drop, copy {
        partner_id: u128,
        amount: u64, //NOTE: coin standard follows u64
        dest_chain_id_bytes: vector<u8>,
        dest_amount: u256,
        deposit_id: u256,
        src_token: String, 
        recipient: vector<u8>,
        depositor: address,
        dest_token: vector<u8>,
        message: vector<u8>,
    }

    public(package) fun emit_funds_deposited_with_message_event(
        partner_id: u128,
        amount: u64,
        dest_chain_id_bytes: vector<u8>,
        dest_amount: u256,
        deposit_id: u256,
        src_token: String,
        recipient: vector<u8>,
        depositor: address,
        dest_token: vector<u8>,
        message: vector<u8>,
    ) {
        event::emit(
            FundsDepositedWithMessage {
                partner_id,
                amount,
                dest_chain_id_bytes,
                dest_amount,
                deposit_id,
                src_token,
                recipient,
                depositor,
                dest_token,
                message
            }
        )
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  FundsPaid
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public struct FundsPaid has drop, copy {
        message_hash: vector<u8>,
        forwarder: address,
        nonce: u256,
        deposit_id: u256,
        src_chain_id: vector<u8>, // Bytes32
        dest_token: String,
        dest_amount: u64,
        actual_amount: u64,
        forwarder_router_address: String,
    }

    public(package) fun emit_funds_paid_event(
        message_hash: vector<u8>,
        forwarder: address,
        nonce: u256,
        deposit_id: u256,
        src_chain_id: vector<u8>, // Bytes32
        dest_token: String,
        dest_amount: u64,
        actual_amount: u64,
        forwarder_router_address: String,
    ) {
        event::emit(
            FundsPaid {
                message_hash,
                forwarder,
                nonce,
                deposit_id,
                src_chain_id, // Bytes32
                dest_token,
                dest_amount,
                actual_amount,
                forwarder_router_address,
            }
        )
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  FundsPaidWithMessage
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    public struct FundsPaidWithMessage has drop, copy {
        message_hash: vector<u8>,
        forwarder: address,
        nonce: u256,
        deposit_id: u256,
        src_chain_id: vector<u8>, // Bytes32
        dest_token: String,
        dest_amount: u64,
        actual_amount: u64,
        exec_data: vector<u8>,
        exec_flag: bool,
        forwarder_router_address: String,
    }

    public(package) fun emit_funds_paid_with_message_event(
        message_hash: vector<u8>,
        forwarder: address,
        nonce: u256,
        deposit_id: u256,
        src_chain_id: vector<u8>, // Bytes32
        dest_token: String,
        dest_amount: u64,
        actual_amount: u64,
        exec_data: vector<u8>,
        exec_flag: bool,
        forwarder_router_address: String,
    ) {
        event::emit(
            FundsPaidWithMessage {
                message_hash,
                forwarder,
                nonce,
                deposit_id,
                src_chain_id, // Bytes32
                dest_token,
                dest_amount,
                actual_amount,
                exec_data,
                exec_flag,
                forwarder_router_address,
            }
        )
    }

    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    ///  DepositInfoUpdate
    ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    // /// Event emitted when the contract receives ack for corresponding isend
    public struct DepositInfoUpdate has drop, copy {
        src_token: String,
        fee_amount: u64,
        deposit_id: u256,
        event_nonce: u256,
        initiate_withdrawal: bool,
        depositor: address,
    }
    
    public(package) fun emit_deposit_info_update_event(
        src_token: String,
        fee_amount: u64,
        deposit_id: u256,
        event_nonce: u256,
        initiate_withdrawal: bool,
        depositor: address,
    ) {
        event::emit(
            DepositInfoUpdate {
                src_token,
                fee_amount,
                deposit_id,
                event_nonce,
                initiate_withdrawal,
                depositor,
            }
        )
    }
} 