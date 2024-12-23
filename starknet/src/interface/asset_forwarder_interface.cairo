use starknet::ContractAddress;
use asset_forwarder::utils::Utils::{RelayData, RelayDataMessage, DestDetails, DepositData};

#[starknet::interface]
pub trait IAssetForwarder<TContractState> {
    fn initialize(
        ref self: TContractState,
        gateway_address: ContractAddress,
        router_middleware_base: Array<felt252>,
        chain_id: felt252,
        min_gas_threshold: u256,
    );

    fn update_chain_id(ref self: TContractState, new_chain_id: felt252);

    fn update_gateway(ref self: TContractState, gateway_address: ContractAddress);

    fn set_dest_details(
        ref self: TContractState,
        dest_chain_id_bytes: Array<felt252>,
        dest_details: Array<DestDetails>,
    );

    fn pause(ref self: TContractState);

    fn unpause(ref self: TContractState);

    fn i_deposit_info_update(
        ref self: TContractState,
        src_token_address: ContractAddress,
        fee_amount: u256,
        deposit_id: u256,
        initiate_withdrawal: bool,
    );

    fn i_deposit(
        ref self: TContractState,
        deposit_data: DepositData,
        dest_token_address: felt252,
        recipient: Array<felt252>,
    );

    fn i_deposit_message(
        ref self: TContractState,
        deposit_data: DepositData,
        dest_token_address: felt252,
        recipient: Array<felt252>,
        message: Array<felt252>,
    );

    fn i_relay(ref self: TContractState, relay_data: RelayData, forwarder_router_address: felt252);

    fn i_relay_message(
        ref self: TContractState, relay_data: RelayDataMessage, forwarder_router_address: felt252,
    );

    fn i_receive(ref self: TContractState, request_sender: felt252, packet: Span<felt252>);

    fn toggle_community_pause(ref self: TContractState);

    fn community_pause(ref self: TContractState, value: u256, token: ContractAddress);

    fn withdraw_stake_amount(ref self: TContractState, token: ContractAddress);

    fn get_router_middleware_base(self: @TContractState) -> felt252;

    fn get_gateway_contract(self: @TContractState) -> ContractAddress;

    fn get_deposit_nonce(self: @TContractState) -> u256;

    fn get_execute_record(self: @TContractState, value: u256) -> bool;

    fn get_min_gas_threshold(self: @TContractState) -> u256;

    fn get_chain_id(self: @TContractState) -> felt252;

    fn get_paused(self: @TContractState) -> bool;

    fn get_total_staked_amount(self: @TContractState) -> u256;

    fn get_is_community_paused_enabled(self: @TContractState) -> bool;
}
