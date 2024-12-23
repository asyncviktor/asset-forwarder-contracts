use starknet::ContractAddress;
use snforge_std::{declare, ContractClassTrait, spy_events};
use snforge_std::{EventSpy, EventSpyAssertionsTrait, EventSpyTrait};
use asset_forwarder::asset_forwarder::AssetForwarder::{
    Event, FundsDeposited, FundsDepositedWithMessage, FundsPaid,
};
use asset_forwarder::utils::Utils::{DepositData, RelayData};
use core::integer::BoundedInt;
use asset_forwarder::interface::asset_forwarder_interface::{
    IAssetForwarderDispatcher, IAssetForwarderDispatcherTrait,
};
use asset_forwarder::interface::erc20_interface::{IERC20Dispatcher, IERC20DispatcherTrait};
use core::array::ArrayTrait;

// Helper function to deploy the contract
fn deploy_contract(name: ByteArray) -> ContractAddress {
    let contract = declare(name).unwrap();
    let (contract_address, _) = contract.deploy(@ArrayTrait::new());
    contract_address
}

fn initialize_forwarder(dispatcher: IAssetForwarderDispatcher) {
    let gateway_address: ContractAddress = 0x1.try_into().unwrap();
    let mut router_middleware_base: Array<felt252> = ArrayTrait::new();
    router_middleware_base.append(0x123.try_into().unwrap());
    router_middleware_base.append(0x456.try_into().unwrap());
    let chain_id: felt252 = 0x534e5f5345504f4c4941;
    let min_gas_threshold: u256 = 0;

    dispatcher.initialize(gateway_address, router_middleware_base, chain_id, min_gas_threshold);
}

fn deploy_forwarder() -> ContractAddress {
    deploy_contract("AssetForwarder")
}

fn deploy_and_initialize_tokens(
    forwarder_address: ContractAddress,
) -> (ContractAddress, ContractAddress) {
    let token1_contract_address = deploy_contract("ERC20");
    let token2_contract_address = deploy_contract("ERC20");
    let (route, eth) = get_erc20_tokens(token1_contract_address, token2_contract_address);

    //Initializing the tokens
    // route.initialize('Route Token', 'ROUTE', 18_u8);
    // eth.initialize('Ethereum', 'ETH', 18_u8);

    //Approving and transferring tokens to the voyager contract
    // route.approve(forwarder_address, 10000000_u256);
    // eth.approve(forwarder_address, 10000000_u256);
    // route.transfer(forwarder_address, 10000000_u256);
    // route.transfer(forwarder_address, 10000000_u256);
    (token1_contract_address, token2_contract_address)
}

fn get_erc20_tokens(
    route: ContractAddress, eth: ContractAddress,
) -> (IERC20Dispatcher, IERC20Dispatcher) {
    let res1 = IERC20Dispatcher { contract_address: route };
    let res2 = IERC20Dispatcher { contract_address: eth };
    (res1, res2)
}

fn get_forwarder(forwarder_address: ContractAddress) -> IAssetForwarderDispatcher {
    IAssetForwarderDispatcher { contract_address: forwarder_address }
}

#[test]
fn test_initialize() {
    let contract_address = deploy_contract("AssetForwarder");
    let dispatcher = IAssetForwarderDispatcher { contract_address };

    initialize_forwarder(dispatcher);

    assert(
        dispatcher.get_gateway_contract() == 0x1.try_into().unwrap(), 'Gateway contract mismatch',
    );
    assert(dispatcher.get_chain_id() == 0x534e5f5345504f4c4941, 'Wrong chain ID');
    assert(dispatcher.get_min_gas_threshold() == 0, 'Wrong gas threshold');

    // Verify router middleware base hash calculation
    let expected_hash = core::pedersen::pedersen(0x123, 0x456);
    assert(dispatcher.get_router_middleware_base() == expected_hash, 'Wrong middleware base');

    // Verify community pause setting
    assert(dispatcher.get_is_community_paused_enabled(), 'Community pause not enabled');
}

fn route_token(forwarder_address: ContractAddress) -> ContractAddress {
    let contract_address = deploy_contract("ERC20");
    let dispatcher = IERC20Dispatcher { contract_address };
    dispatcher.initialize('Route Token', 'ROUTE', 18_u8);
    //Approving and transferring tokens to the voyager contract
    dispatcher.approve(forwarder_address, 10000000_u256);
    dispatcher.transfer(forwarder_address, 10000000_u256);
    contract_address
}


#[test]
fn test_i_deposit() {
    let forwarder_address = deploy_forwarder();
    let forwarder_dispatcher = get_forwarder(forwarder_address);
    let route = route_token(forwarder_address);
    initialize_forwarder(forwarder_dispatcher);
    let deposit_data = DepositData {
        partner_id: 1_u256,
        amount: 1000_u256,
        dest_amount: 1000_u256,
        src_token_address: route,
        refund_recipient: 0x0.try_into().unwrap(),
        dest_chain_id_bytes: 'router',
    };

    let mut recipient: Array<felt252> = ArrayTrait::new();
    recipient.append(0x03038ae29ffd0258880b34b9ffdd37a02bd1b7a7e15ff183c69a0a1c18d30998);

    let mut spy = spy_events();
    forwarder_dispatcher.i_deposit(deposit_data, 'router', recipient.clone());
    assert(forwarder_dispatcher.get_deposit_nonce() == 1, 'Deposit nonce should be 1');
    let event_val: FundsDeposited = FundsDeposited {
        partner_id: 1_u256,
        amount: 1000_u256,
        dest_chain_id_bytes: 'router',
        dest_amount: 1000_u256,
        deposit_id: 1,
        src_token: route,
        recipient: recipient,
        refund_recipient: 0x0.try_into().unwrap(),
    };
    spy.assert_emitted(@array![(forwarder_address, Event::FundsDeposited(event_val))]);
}

#[test]
fn test_i_deposit_message() {
    let forwarder_address = deploy_forwarder();
    let forwarder_dispatcher = get_forwarder(forwarder_address);
    let route = route_token(forwarder_address);
    initialize_forwarder(forwarder_dispatcher);
    let deposit_data = DepositData {
        partner_id: 1_u256,
        amount: 1000_u256,
        dest_amount: 1000_u256,
        src_token_address: route,
        refund_recipient: 0x0.try_into().unwrap(),
        dest_chain_id_bytes: 'router',
    };
    let mut recipient: Array<felt252> = ArrayTrait::new();
    recipient.append(0x03038ae29ffd0258880b34b9ffdd37a02bd1b7a7e15ff183c69a0a1c18d30998);

    let mut message: Array<felt252> = ArrayTrait::new();
    let message_element = 'chainId';
    Serde::serialize(@message_element, ref message);

    let mut spy = spy_events();
    forwarder_dispatcher
        .i_deposit_message(deposit_data, 'router', recipient.clone(), message.clone());
    assert(forwarder_dispatcher.get_deposit_nonce() == 1, 'Deposit nonce should be 1');
    let event_val: FundsDepositedWithMessage = FundsDepositedWithMessage {
        partner_id: 1_u256,
        amount: 1000_u256,
        dest_chain_id_bytes: 'router',
        dest_amount: 1000_u256,
        deposit_id: 1,
        src_token: route,
        recipient: recipient,
        refund_recipient: 0x0.try_into().unwrap(),
        message: message,
    };
    spy.assert_emitted(@array![(forwarder_address, Event::FundsDepositedWithMessage(event_val))]);
}

#[test]
#[should_panic(expected: 'u256_sub Overflow')]
fn test_i_deposit_max_amount() {
    let forwarder_address = deploy_forwarder();
    let forwarder_dispatcher = get_forwarder(forwarder_address);

    let route = route_token(forwarder_address);

    initialize_forwarder(forwarder_dispatcher);

    let mut recipient: Array<felt252> = ArrayTrait::new();
    recipient.append(0x03038ae29ffd0258880b34b9ffdd37a02bd1b7a7e15ff183c69a0a1c18d30998);

    let deposit_data = DepositData {
        partner_id: 1_u256,
        amount: BoundedInt::max(),
        dest_amount: 1000_u256,
        src_token_address: route,
        refund_recipient: 0x0.try_into().unwrap(),
        dest_chain_id_bytes: 'router',
    };
    forwarder_dispatcher.i_deposit(deposit_data, 'router', recipient);
}


#[test]
fn test_i_relay() {
    let owner_address = starknet::contract_address_const::<100>();
    let forwarder_address = deploy_forwarder();
    let forwarder_dispatcher = get_forwarder(forwarder_address);
    // snforge_std::start_cheat_caller_address(forwarder_address, owner_address);
    let route = route_token(forwarder_address);
    initialize_forwarder(forwarder_dispatcher);

    let mut depositor: Array<felt252> = ArrayTrait::new();
    depositor.append(0x03038ae29ffd0258880b34b9ffdd37a02bd1b7a7e15ff183c69a0a1c18d30998);

    let recipient = starknet::contract_address_const::<200>();
    let relay_data: RelayData = RelayData {
        amount: 1000_u256,
        src_chain_id: 'chainId'.into(),
        deposit_id: 1_u256,
        dest_token: route,
        recipient: recipient,
        depositor: depositor,
    };
    let forwarder_router_address =
        0x03038ae29ffd0258880b34b9ffdd37a02bd1b7a7e15ff183c69a0a1c18d30998;

    let mut container: Array<felt252> = ArrayTrait::new();
    Serde::serialize(@relay_data.amount, ref container);
    Serde::serialize(@relay_data.src_chain_id, ref container);
    Serde::serialize(@relay_data.deposit_id, ref container);
    Serde::serialize(@relay_data.dest_token, ref container);
    Serde::serialize(@relay_data.recipient, ref container);
    Serde::serialize(@forwarder_address, ref container);

    let mut message_hash: felt252 = core::pedersen::pedersen(0, *container.at(0));
    let mut i = 1;
    loop {
        if (i >= container.len()) {
            break;
        }
        message_hash = core::pedersen::pedersen(message_hash, *container.at(i));
        i = i + 1;
    };

    let mut spy = spy_events();
    forwarder_dispatcher.i_relay(relay_data, forwarder_router_address);
    // snforge_std::stop_cheat_caller_address(forwarder_address);

    assert(forwarder_dispatcher.get_deposit_nonce() == 1, 'Deposit nonce should be 1');
    let event_val: FundsPaid = FundsPaid {
        message_hash: message_hash.into(),
        // forwarder: owner_address,
        nonce: 1_u256,
        forwarder_router_address: forwarder_router_address,
    };
    spy.assert_emitted(@array![(forwarder_address, Event::FundsPaid(event_val))]);
}

#[test]
fn test_toggle_community_pause() {
    let forwarder_address = deploy_forwarder();
    let forwarder_dispatcher = get_forwarder(forwarder_address);
    initialize_forwarder(forwarder_dispatcher);
    forwarder_dispatcher.toggle_community_pause();
    let val1 = forwarder_dispatcher.get_is_community_paused_enabled();
    assert(val1 == false, 'Incorrect');
}

