#[starknet::contract]
pub mod AssetForwarder {
    use AccessControlComponent::InternalTrait;
    use starknet::SyscallResultTrait;
    use starknet::ContractAddress;
    use starknet::{eth_address, EthAddress};
    use starknet::syscalls::call_contract_syscall;
    use starknet::get_caller_address;
    use starknet::get_contract_address;
    use starknet::ClassHash;
    use starknet::storage::Map;
    use core::serde::Serde;
    use core::integer::BoundedInt;
    use openzeppelin::access::accesscontrol::AccessControlComponent;
    use openzeppelin::introspection::src5::SRC5Component;
    use openzeppelin::access::ownable::OwnableComponent;
    use openzeppelin::security::reentrancyguard::{
        ReentrancyGuardComponent,
        ReentrancyGuardComponent::InternalTrait as InternalReentrancyGuardImpl,
    };
    use openzeppelin::security::initializable::InitializableComponent;
    use openzeppelin::upgrades::UpgradeableComponent;
    use openzeppelin::upgrades::interface::IUpgradeable;
    use openzeppelin::security::pausable::PausableComponent;
    use asset_forwarder::interface::asset_forwarder_interface::{IAssetForwarder};
    use asset_forwarder::interface::erc20_interface::{IERC20Dispatcher, IERC20DispatcherTrait};
    use asset_forwarder::utils::Utils::{RelayData, RelayDataMessage, DestDetails, DepositData};

    component!(path: OwnableComponent, storage: ownable, event: OwnableEvent);
    component!(path: AccessControlComponent, storage: access_control, event: AccessControlEvent);
    component!(path: SRC5Component, storage: SRC5_supported_interfaces, event: SRC5ComponentEvent);
    component!(path: InitializableComponent, storage: initializable, event: InitializableEvent);
    component!(
        path: ReentrancyGuardComponent, storage: reentrancy_guard, event: ReentrancyGuardEvent,
    );
    component!(path: UpgradeableComponent, storage: upgradeable, event: UpgradeableEvent);
    component!(path: PausableComponent, storage: pausable, event: PausableEvent);

    #[abi(embed_v0)]
    impl OwnableTwoStepImpl = OwnableComponent::OwnableTwoStepImpl<ContractState>;
    impl OwnableInternalImpl = OwnableComponent::InternalImpl<ContractState>;

    #[abi(embed_v0)]
    impl InitializableTwoStepImpl =
        InitializableComponent::InitializableImpl<ContractState>;
    impl InitializableInternalImpl = InitializableComponent::InternalImpl<ContractState>;

    #[abi(embed_v0)]
    impl SRC5Impl = SRC5Component::SRC5Impl<ContractState>;

    #[abi(embed_v0)]
    impl AccessControlComponentImpl =
        AccessControlComponent::AccessControlImpl<ContractState>;
    impl AccessControlComponentInternalImpl = AccessControlComponent::InternalImpl<ContractState>;

    #[abi(embed_v0)]
    impl PausableImpl = PausableComponent::PausableImpl<ContractState>;
    impl PausableInternalImpl = PausableComponent::InternalImpl<ContractState>;
    // impl ReentrancyGuardImpl = InternalReentrancyGuardImpl<ContractState>;

    // #[abi(embed_v0)]
    impl UpgradeableInternalImpl = UpgradeableComponent::InternalImpl<ContractState>;

    #[storage]
    struct Storage {
        chain_id: felt252,
        router_middleware_base: felt252,
        gateway_contract: ContractAddress,
        deposit_nonce: u256,
        execute_record: Map<u256, bool>,
        min_gas_threshold: u256,
        dest_details: Map<felt252, DestDetails>,
        pause_stake_amount_min: u256,
        pause_stake_amount_max: u256,
        total_staked_amount: u256,
        is_community_paused_enabled: bool,
        // token_messenger: ITokenMessengerDispatcher,
        #[substorage(v0)]
        ownable: OwnableComponent::Storage,
        #[substorage(v0)]
        access_control: AccessControlComponent::Storage,
        #[substorage(v0)]
        initializable: InitializableComponent::Storage,
        #[substorage(v0)]
        reentrancy_guard: ReentrancyGuardComponent::Storage,
        #[substorage(v0)]
        upgradeable: UpgradeableComponent::Storage,
        #[substorage(v0)]
        pausable: PausableComponent::Storage,
        #[substorage(v0)]
        SRC5_supported_interfaces: SRC5Component::Storage,
    }


    pub mod Errors {
        pub const MALFORMED_CURRENT_VALIDATOR_SET: felt252 = 'Malformed Current Validator Set';
        pub const INCORRECT_CHECKPOINT: felt252 = 'Incorrect Checkpoint';
        pub const IS_PAUSED: felt252 = 'Is Paused';
        pub const INCORRECT_DEST_CHAIN_ID: felt252 = 'Incorrect Dest Chain ID';
        pub const ZERO_ADDRESS: felt252 = 'Address is zero';
        pub const NONCE_ALREADY_EXECUTED: felt252 = 'Nonce already executed';
        pub const EMPTY_RECIPIENT: felt252 = 'Recipient is empty';
        pub const ACK_NONCE_ALREADY_EXECUTED: felt252 = 'Ack nonce already executed';
        pub const INVALID_GATEWAY: felt252 = 'Invalid Gateway';
        pub const INVALID_REQUEST_SENDER: felt252 = 'Invalid Request Sender';
        pub const INVALID_REFUND_DATA: felt252 = 'Invalid Refund Data';
        pub const COMMUNITY_PAUSE_DISABLED: felt252 = 'Community pause disabled';
        pub const SET_STAKE_RANGE: felt252 = 'Set Stake Range';
        pub const OUT_OF_RANGE: felt252 = 'Out of range';
    }

    pub mod constants {
        pub const DEFAULT_ADMIN_ROLE: felt252 = 0;
        pub const RESOURCE_SETTER_ROLE: felt252 = 0;
        pub const PAUSER: felt252 = 0;
        pub const INVALID_REQUEST_RESPONSE: u256 = 0_u256;
        pub const CHECK_POINT_METHOD_NAME: u256 =
            0x636865636b706f696e74000000000000000000000000000000000000000000;
        pub const IRECEIVE_METHOD_NAME: u256 =
            0x69526563656976650000000000000000000000000000000000000000000000;
        pub const IACK_METHOD_NAME: u256 =
            0x6941636b000000000000000000000000000000000000000000000000000000;
        pub const IACK_METHOD_NAME2: u256 =
            0x6941636b000000000000000000000000000000000000000000000000000000;
        pub const CONSTANT_POWER_THRESHOLD: u64 = 2791728742_u64;
        pub const MSG_PREFIX: felt252 = 'x19Ethereum Signed Message:\n31';
    }


    // #[flat]
    #[derive(Drop, starknet::Event)]
    #[event]
    pub enum Event {
        FundsDeposited: FundsDeposited,
        FundsDepositedWithMessage: FundsDepositedWithMessage,
        FundsPaid: FundsPaid,
        DepositInfoUpdate: DepositInfoUpdate,
        FundsPaidWithMessage: FundsPaidWithMessage,
        AmountTooLarge: AmountTooLarge,
        MessageAlreadyExecuted: MessageAlreadyExecuted,
        CommunityPaused: CommunityPaused,
        OwnableEvent: OwnableComponent::Event,
        AccessControlEvent: AccessControlComponent::Event,
        InitializableEvent: InitializableComponent::Event,
        ReentrancyGuardEvent: ReentrancyGuardComponent::Event,
        UpgradeableEvent: UpgradeableComponent::Event,
        PausableEvent: PausableComponent::Event,
        SRC5ComponentEvent: SRC5Component::Event,
    }

    #[derive(Drop, starknet::Event)]
    struct CommunityPaused {
        pauser: ContractAddress,
        staked_amount: u256,
    }

    #[derive(Drop, starknet::Event)]
    pub struct FundsDeposited {
        pub partner_id: u256,
        pub amount: u256,
        pub dest_chain_id_bytes: felt252,
        pub dest_amount: u256,
        pub deposit_id: u256,
        pub src_token: ContractAddress,
        pub recipient: Array<felt252>,
        pub refund_recipient: ContractAddress,
        // pub dest_token: felt252
    }
    #[derive(Drop, starknet::Event)]
    pub struct FundsDepositedWithMessage {
        pub partner_id: u256,
        pub amount: u256,
        pub dest_chain_id_bytes: felt252,
        pub dest_amount: u256,
        pub deposit_id: u256,
        pub src_token: ContractAddress,
        pub recipient: Array<felt252>,
        pub refund_recipient: ContractAddress,
        pub message: Array<felt252>,
    }

    #[derive(Drop, starknet::Event)]
    pub struct FundsPaid {
        pub message_hash: u256,
        // pub forwarder: ContractAddress,
        pub nonce: u256,
        pub forwarder_router_address: felt252,
    }

    #[derive(Drop, starknet::Event)]
    pub struct DepositInfoUpdate {
        pub src_token_address: ContractAddress,
        pub fee_amount: u256,
        pub deposit_id: u256,
        pub event_nonce: u256,
        pub initiate_withdrawal: bool,
        pub depositor: ContractAddress,
    }

    #[derive(Drop, starknet::Event)]
    pub struct FundsPaidWithMessage {
        pub message_hash: u256,
        pub forwarder: ContractAddress,
        pub nonce: u256,
        pub forwarder_router_address: felt252,
        pub exec_flag: bool,
        pub exec_data: Span<felt252>,
    }

    #[derive(Drop, starknet::Event)]
    pub struct AmountTooLarge {}

    #[derive(Drop, starknet::Event)]
    pub struct MessageAlreadyExecuted {}

    #[abi(embed_v0)]
    impl AssetForwarderImpl of IAssetForwarder<ContractState> {
        fn initialize(
            ref self: ContractState,
            gateway_address: ContractAddress,
            router_middleware_base: Array<felt252>,
            chain_id: felt252,
            min_gas_threshold: u256,
        ) {
            self.initializable.initialize();
            let caller = get_caller_address();
            self.ownable.initializer(caller);
            self.access_control._grant_role(constants::DEFAULT_ADMIN_ROLE, caller);
            self.access_control._grant_role(constants::RESOURCE_SETTER_ROLE, caller);
            self.access_control._grant_role(constants::PAUSER, caller);
            self.chain_id.write(chain_id);
            self.gateway_contract.write(gateway_address);
            self.is_community_paused_enabled.write(true);
            self
                .router_middleware_base
                .write(
                    core::pedersen::pedersen(
                        *router_middleware_base.at(0), *router_middleware_base.at(1),
                    ),
                );
            self.min_gas_threshold.write(min_gas_threshold);
        }


        fn update_chain_id(ref self: ContractState, new_chain_id: felt252) {
            self.chain_id.write(new_chain_id);
        }

        fn update_gateway(ref self: ContractState, gateway_address: ContractAddress) {
            self.gateway_contract.write(gateway_address);
        }

        fn set_dest_details(
            ref self: ContractState,
            dest_chain_id_bytes: Array<felt252>,
            dest_details: Array<DestDetails>,
        ) {
            assert(dest_chain_id_bytes.len() == dest_details.len(), 'Invalid Length');
            let mut i = 0;
            loop {
                if (i >= dest_chain_id_bytes.len()) {
                    break;
                }
                self.dest_details.write(*dest_chain_id_bytes.at(i), *dest_details.at(i));
                i += 1;
            }
        }

        fn pause(ref self: ContractState) {
            self.access_control.assert_only_role(constants::PAUSER);
            self.pausable.pause();
        }

        fn unpause(ref self: ContractState) {
            self.access_control.assert_only_role(constants::PAUSER);
            self.pausable.unpause();
        }

        fn i_deposit(
            ref self: ContractState,
            deposit_data: DepositData,
            dest_token_address: felt252,
            recipient: Array<felt252>,
        ) {
            self.reentrancy_guard.start();
            IERC20Dispatcher { contract_address: deposit_data.src_token_address }
                .transfer_from(get_caller_address(), get_contract_address(), deposit_data.amount);
            self.deposit_nonce.write(self.deposit_nonce.read() + 1_u256);
            self
                .emit(
                    Event::FundsDeposited(
                        FundsDeposited {
                            partner_id: deposit_data.partner_id,
                            amount: deposit_data.amount,
                            dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
                            dest_amount: deposit_data.dest_amount,
                            deposit_id: self.deposit_nonce.read(),
                            src_token: deposit_data.src_token_address,
                            recipient: recipient,
                            refund_recipient: deposit_data.refund_recipient,
                            // dest_token: dest_token_address,
                        },
                    ),
                );

            self.reentrancy_guard.end();
        }

        fn i_deposit_message(
            ref self: ContractState,
            deposit_data: DepositData,
            dest_token_address: felt252,
            recipient: Array<felt252>,
            message: Array<felt252>,
        ) {
            self.reentrancy_guard.start();
            if (deposit_data.amount > BoundedInt::max()
                || deposit_data.dest_amount > deposit_data.amount) {
                self.emit(Event::AmountTooLarge(AmountTooLarge {}));
            }

            IERC20Dispatcher { contract_address: deposit_data.src_token_address }
                .transfer_from(get_caller_address(), get_contract_address(), deposit_data.amount);

            self.deposit_nonce.write(self.deposit_nonce.read() + 1_u256);
            self
                .emit(
                    Event::FundsDepositedWithMessage(
                        FundsDepositedWithMessage {
                            partner_id: deposit_data.partner_id,
                            amount: deposit_data.amount,
                            dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
                            dest_amount: deposit_data.dest_amount,
                            deposit_id: self.deposit_nonce.read(),
                            src_token: deposit_data.src_token_address,
                            recipient: recipient,
                            refund_recipient: deposit_data.refund_recipient,
                            message: message,
                        },
                    ),
                );
            self.reentrancy_guard.end();
        }


        fn i_deposit_info_update(
            ref self: ContractState,
            src_token_address: ContractAddress,
            fee_amount: u256,
            deposit_id: u256,
            initiate_withdrawal: bool,
        ) {
            self.reentrancy_guard.start();
            // self..assert_not_paused();

            if (fee_amount > BoundedInt::max()) {
                self.emit(Event::AmountTooLarge(AmountTooLarge {}));
            }

            IERC20Dispatcher { contract_address: src_token_address }
                .transfer_from(get_caller_address(), get_contract_address(), fee_amount);
            self.deposit_nonce.write(self.deposit_nonce.read() + 1_u256);
            self
                .emit(
                    Event::DepositInfoUpdate(
                        DepositInfoUpdate {
                            src_token_address,
                            fee_amount,
                            deposit_id,
                            event_nonce: self.deposit_nonce.read(),
                            initiate_withdrawal,
                            depositor: get_caller_address(),
                        },
                    ),
                );

            self.reentrancy_guard.end();
        }


        fn i_relay(
            ref self: ContractState, relay_data: RelayData, forwarder_router_address: felt252,
        ) {
            self.reentrancy_guard.start();
            self.pausable.assert_not_paused();
            let contract_address = get_contract_address();
            let mut container: Array<felt252> = ArrayTrait::new();
            Serde::serialize(@relay_data.amount, ref container);
            Serde::serialize(@relay_data.src_chain_id, ref container);
            Serde::serialize(@relay_data.deposit_id, ref container);
            Serde::serialize(@relay_data.dest_token, ref container);
            Serde::serialize(@relay_data.recipient, ref container);
            Serde::serialize(@contract_address, ref container);
            let mut message_hash: felt252 = core::pedersen::pedersen(0, *container.at(0));
            let mut i = 1;

            loop {
                if (i >= container.len()) {
                    break;
                }

                let value = *container.at(i);
                message_hash = core::pedersen::pedersen(message_hash, value);
                i = i + 1;
            };
            if (self.execute_record.read(message_hash.into())) {
                self.emit(Event::MessageAlreadyExecuted(MessageAlreadyExecuted {}));
            }
            self.execute_record.write(message_hash.into(), true);

            IERC20Dispatcher { contract_address: relay_data.dest_token }
                .transfer_from(get_caller_address(), relay_data.recipient, relay_data.amount);

            self.deposit_nonce.write(self.deposit_nonce.read() + 1_u256);
            let value = self.deposit_nonce.read();
            self
                .emit(
                    Event::FundsPaid(
                        FundsPaid {
                            message_hash: message_hash.into(),
                            // forwarder: get_caller_address(),
                            nonce: value,
                            forwarder_router_address: forwarder_router_address,
                        },
                    ),
                );
            self.reentrancy_guard.end();
        }

        fn i_relay_message(
            ref self: ContractState,
            relay_data: RelayDataMessage,
            forwarder_router_address: felt252,
        ) {
            self.reentrancy_guard.start();
            self.pausable.assert_not_paused();
            let contract_address = get_contract_address();
            let mut container: Array<felt252> = ArrayTrait::new();
            Serde::serialize(@relay_data.amount, ref container);
            Serde::serialize(@relay_data.src_chain_id, ref container);
            Serde::serialize(@relay_data.deposit_id, ref container);
            Serde::serialize(@relay_data.dest_token, ref container);
            Serde::serialize(@relay_data.recipient, ref container);
            Serde::serialize(@contract_address, ref container);
            Serde::serialize(@relay_data.message, ref container);

            let mut message_hash: felt252 = core::pedersen::pedersen(0, *container.at(0));
            let mut i = 0;

            loop {
                if (i >= container.len()) {
                    break;
                }

                let value = *container.at(i);
                message_hash = core::pedersen::pedersen(message_hash, value);
                i = i + 1;
            };
            if (self.execute_record.read(message_hash.into())) {
                self.emit(Event::MessageAlreadyExecuted(MessageAlreadyExecuted {}));
            }
            self.execute_record.write(message_hash.into(), true);
            IERC20Dispatcher { contract_address: relay_data.dest_token }
                .transfer_from(get_caller_address(), relay_data.recipient, relay_data.amount);

            let mut array_input: Array<felt252> = ArrayTrait::new();
            Serde::serialize(@relay_data.dest_token, ref array_input);
            Serde::serialize(@relay_data.amount, ref array_input);
            Serde::serialize(@relay_data.message.span(), ref array_input);

            let mut res = starknet::syscalls::call_contract_syscall(
                address: relay_data.recipient,
                entry_point_selector: selector!("handleMessage"),
                calldata: array_input.span(),
            );

            let exec_flag: bool = ResultTrait::is_ok(@res);
            let mut output = res.unwrap_syscall();
            self.deposit_nonce.write(self.deposit_nonce.read() + 1_u256);
            let value = self.deposit_nonce.read();

            self
                .emit(
                    Event::FundsPaidWithMessage(
                        FundsPaidWithMessage {
                            message_hash: message_hash.into(),
                            forwarder: get_caller_address(),
                            nonce: value,
                            forwarder_router_address: forwarder_router_address,
                            exec_flag: exec_flag,
                            exec_data: output,
                        },
                    ),
                );
            self.reentrancy_guard.end();
        }

        fn i_receive(ref self: ContractState, request_sender: felt252, mut packet: Span<felt252>) {
            assert(get_caller_address() == self.gateway_contract.read(), Errors::INVALID_GATEWAY);
            assert(
                self.router_middleware_base.read() == (core::pedersen::pedersen(0, request_sender)),
                Errors::INVALID_REQUEST_SENDER,
            );

            let recipient: ContractAddress = Serde::<ContractAddress>::deserialize(ref packet)
                .unwrap();
            let tokens: Array<ContractAddress> = Serde::<
                Array<ContractAddress>,
            >::deserialize(ref packet)
                .unwrap();
            let amounts: Array<u256> = Serde::<Array<u256>>::deserialize(ref packet).unwrap();

            assert(tokens.len() == amounts.len(), Errors::INVALID_REFUND_DATA);
            let mut i = 0;
            loop {
                if (i >= tokens.len()) {
                    break;
                }
                IERC20Dispatcher { contract_address: *tokens.at(i) }
                    .transfer(recipient, *amounts.at(i));
                i += 1;
            };
        }

        fn toggle_community_pause(ref self: ContractState) {
            self.access_control.assert_only_role(constants::DEFAULT_ADMIN_ROLE);
            let is_community_paused_enabled: bool = self.is_community_paused_enabled.read();
            let res: bool = !is_community_paused_enabled;
            self.is_community_paused_enabled.write(res);
        }

        fn community_pause(ref self: ContractState, value: u256, token: ContractAddress) {
            self.pausable.assert_not_paused();
            let caller = get_caller_address();
            let is_community_paused_enabled: bool = self.is_community_paused_enabled.read();
            assert(is_community_paused_enabled == true, Errors::COMMUNITY_PAUSE_DISABLED);
            assert(self.pause_stake_amount_min.read() != 0_u256, Errors::SET_STAKE_RANGE);
            assert(self.pause_stake_amount_max.read() != 0_u256, Errors::SET_STAKE_RANGE);
            assert(value >= self.pause_stake_amount_min.read(), Errors::OUT_OF_RANGE);
            assert(value <= self.pause_stake_amount_max.read(), Errors::OUT_OF_RANGE);

            let new_total_staked_amount = self.total_staked_amount.read() + value;
            self.total_staked_amount.write(new_total_staked_amount);

            self.pausable.pause();
            self.emit(CommunityPaused { pauser: caller, staked_amount: value });
        }


        fn withdraw_stake_amount(ref self: ContractState, token: ContractAddress) {
            self.access_control.assert_only_role(constants::DEFAULT_ADMIN_ROLE);
            let caller = get_caller_address();
            let total_staked_amount = self.total_staked_amount.read();
            let balance = IERC20Dispatcher { contract_address: token }
                .balance_of(get_contract_address());
            assert(balance >= total_staked_amount, 'Insufficient Funds');
            let withdrawal_amount: u256 = total_staked_amount;
            self.total_staked_amount.write(0_u256);
            IERC20Dispatcher { contract_address: token }.transfer(caller, withdrawal_amount);
        }

        fn get_router_middleware_base(self: @ContractState) -> felt252 {
            self.router_middleware_base.read()
        }

        fn get_gateway_contract(self: @ContractState) -> ContractAddress {
            self.gateway_contract.read()
        }

        fn get_deposit_nonce(self: @ContractState) -> u256 {
            self.deposit_nonce.read()
        }

        fn get_execute_record(self: @ContractState, value: u256) -> bool {
            self.execute_record.read(value)
        }

        fn get_min_gas_threshold(self: @ContractState) -> u256 {
            self.min_gas_threshold.read()
        }

        fn get_chain_id(self: @ContractState) -> felt252 {
            self.chain_id.read()
        }

        fn get_paused(self: @ContractState) -> bool {
            self.pausable.is_paused()
        }

        fn get_total_staked_amount(self: @ContractState) -> u256 {
            self.total_staked_amount.read()
        }

        fn get_is_community_paused_enabled(self: @ContractState) -> bool {
            self.is_community_paused_enabled.read()
        }
    }

    #[generate_trait]
    impl GatewayContractInternalImpl of GatewayContractInternal {}

    #[abi(embed_v0)]
    impl UpgradeableImpl of IUpgradeable<ContractState> {
        fn upgrade(ref self: ContractState, new_class_hash: ClassHash) {
            // This function can only be called by the owner
            // self.ownable.assert_only_owner();

            // Replace the class hash upgrading the contract
            self.upgradeable.upgrade(new_class_hash);
        }
    }
}
