#![cfg_attr(not(feature = "std"), no_std)]

mod state;
mod tests;

#[ink::contract]
pub mod user {
    use crate::state::utils::{Bytes32, Result};

    use ink::env::call::build_call;
    use ink::env::call::{Call, ExecutionInput, Selector};
    use ink::env::{debug_println, DefaultEnvironment};
    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    use ink::storage::Mapping;
    use scale::{Decode, Encode};

    use crate::state::utils::Bytes;

    /// Defines the storage of your contract.
    /// Add new fields to the below struct in order
    /// to add new static storage fields to your contract.
    #[derive(Default)]
    #[ink(storage)]
    pub struct User {
        /// contract owner
        pub owner: AccountId,
        /// gateway contract address
        pub gateway_contract: AccountId,
        /// router bridge contract address
        pub router_bridge_contract: InkString,
        /// string vs amount mapping
        pub balances: Mapping<InkString, u64>,
    }

    // Define the transfer amount and owner details
    #[derive(Debug, PartialEq, Eq, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub struct TransferStruct {
        pub amount: u64,
        pub owner: InkString,
    }

    // Define the transfer amount and owner details
    #[derive(Debug, PartialEq, Eq, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub struct PayloadInfo {
        pub chain_id: InkString,
        pub chain_type: u64,
        pub destination_contract_address: AccountId,
        pub amount: u64,
        pub owner: InkString,
    }

    // event BridgeContractEvent(string indexed routerBridgeContract);
    #[ink(event)]
    pub struct BridgeContractEvent {
        #[ink(topic)]
        /// router bridge contract address
        pub router_bridge_contract: InkString,
    }

    impl User {
        /// Constructor that initializes the `gateway_contract_address` and `router_bridge_contract`.
        #[ink(constructor, selector = 0x9bae9d5e)]
        pub fn new(gateway_contract_address: AccountId, router_bridge_contract: InkString) -> Self {
            Self {
                owner: Self::env().caller(),
                gateway_contract: gateway_contract_address,
                router_bridge_contract,
                balances: Mapping::default(),
            }
        }

        /// Increments the counter value which is stored in the contract's storage.
        #[ink(message, selector = 0x5d3a9208)]
        pub fn send_request_to_router(
            &mut self,
            chain_type: u64,
            chain_id: InkString,
            destination_contract_address: AccountId,
            receiver: InkString,
            amount: u64,
        ) {
            let request_to_router_selector: [u8; 4] = [0xf8, 0x72, 0x20, 0x77];
            let payload_obj: PayloadInfo = PayloadInfo {
                chain_id,
                chain_type,
                destination_contract_address,
                amount,
                owner: receiver,
            };
            let payload_bytes: Bytes = payload_obj.encode();
            let response = build_call::<DefaultEnvironment>()
                .call_type(
                    Call::new()
                        .callee(self.gateway_contract)
                        .transferred_value(0)
                        .gas_limit(5000),
                )
                .exec_input(
                    ExecutionInput::new(Selector::new(request_to_router_selector))
                        .push_arg(payload_bytes)
                        .push_arg(self.router_bridge_contract.clone()),
                )
                .returns::<Result<bool>>()
                .fire();

            let exec_status: bool = response.is_ok();
            ink::env::debug_println!(
                "One new Request is sent to the Router chain {}, {}",
                self.router_bridge_contract,
                exec_status
            );
        }

        /// Returns the counter value which is stored in this contract's storage.
        #[ink(message, selector = 0x19cdec78)]
        pub fn handle_request_from_router(
            &mut self,
            router_bridge_contract: InkString,
            paylaod: InkVec<u8>,
        ) {
            debug_println!("inside user contract handle_request_from_router function");
            assert_eq!(
                self.router_bridge_contract, router_bridge_contract,
                "The router_bridge_contract should be correct"
            );
            let mut slice: &[u8] = &&paylaod;
            let transfer_info: TransferStruct = Decode::decode(&mut slice).unwrap();
            let current_balance: u64 = self
                .balances
                .get(transfer_info.owner.clone())
                .unwrap_or_default();
            self.balances.insert(
                transfer_info.owner.clone(),
                &current_balance.checked_add(transfer_info.amount).unwrap(),
            );
            self.env().emit_event(BridgeContractEvent {
                router_bridge_contract,
            });
        }

        /// Modifies the code which is used to execute calls to this contract address (`AccountId`).
        #[ink(message, selector = 0x694fb50f)]
        pub fn set_code(&mut self, code_hash: [u8; 32]) {
            if self.env().caller() != self.owner {
                panic!("the caller is not the owner");
            }
            ink::env::set_code_hash(&code_hash).unwrap_or_else(|err| {
                panic!(
                    "Failed to `set_code_hash` to {:?} due to {:?}",
                    code_hash, err
                )
            });
            ink::env::debug_println!("Switched code hash to {:?}.", code_hash);
        }

        #[ink(message)]
        pub fn get_balance(&self, owner: InkString) -> u64 {
            self.balances.get(owner).unwrap_or_default()
        }

        /// Simply returns the contract's address.
        #[ink(message)]
        pub fn get_contract_address(&self) -> Bytes32 {
            debug_println!("{:?} timeout", self.env().block_timestamp());
            let address: AccountId = self.env().account_id();
            let byte_add: &Bytes32 = address.as_ref();
            byte_add.clone()
        }

        /// Simply returns the contract's address.
        #[ink(message)]
        pub fn get_gateway_contract_address(&self) -> Bytes32 {
            debug_println!("{:?} timeout", self.env().block_timestamp());
            let address: AccountId = self.gateway_contract;
            let byte_add: &Bytes32 = address.as_ref();
            byte_add.clone()
        }

        /// Simply returns the contract's address.
        #[ink(message)]
        pub fn get_router_bridge_address(&self) -> InkString {
            self.router_bridge_contract.clone()
        }
    }
}
