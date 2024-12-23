pub mod Utils {
    use starknet::ContractAddress;

    #[derive(Drop, Serde)]
    pub struct RelayData {
        pub amount: u256,
        pub src_chain_id: u256,
        pub deposit_id: u256,
        pub dest_token: ContractAddress,
        pub recipient: ContractAddress,
        pub depositor: Array<felt252>,
    }

    #[derive(Drop, Serde)]
    pub struct RelayDataMessage {
        pub amount: u256,
        pub src_chain_id: u256,
        pub deposit_id: u256,
        pub dest_token: ContractAddress,
        pub recipient: ContractAddress,
        pub depositor: Array<felt252>,
        pub message: Array<felt252>,
    }

    #[derive(Copy, Drop, Serde, starknet::Store)]
    pub struct DestDetails {
        pub domain_id: u32,
        pub fee: u256,
        pub is_set: bool,
    }

    #[derive(Drop, Serde)]
    pub struct DepositData {
        pub partner_id: u256,
        pub amount: u256,
        pub dest_amount: u256,
        pub src_token_address: ContractAddress,
        pub refund_recipient: ContractAddress,
        pub dest_chain_id_bytes: felt252,
    }

}
