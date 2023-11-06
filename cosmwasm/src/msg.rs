use cosmwasm_schema::{cw_serde, QueryResponses};
use cosmwasm_std::{Uint256, Uint128, Binary};
use cw_ownable::{cw_ownable_execute, cw_ownable_query};

pub type Bytes = Vec<u8>;


#[cw_serde]
pub struct InstantiateMsg {
    pub owner: String,
    pub chain_id: String,
    pub wrapped_native_token_address: String,
    pub gateway_contract: String,
    pub router_middleware_base: String,
}

#[cw_ownable_execute]
#[cw_serde]
pub enum ExecuteMsg {
    IDepositFunds {
        partner_id: Uint256,
        dest_chain_id: String,
        recipient: String,
        amount: Uint128,
        src_token: String,
    },
    IRelay {
        relay_data: RelayInputData,
    },
    IReceive {
        src_chain_id: String,
        request_sender: String,
        packet: Binary,
    }
}


#[cw_ownable_query]
#[cw_serde]
#[derive(QueryResponses)]
pub enum QueryMsg {
    // #[returns(String)]
    // Vault {},
    // #[returns(IbcEndpoint)]
    // AllowedCounterpartyEndpoint {},
    // #[returns(Coin)]
    // BridgeFees {},
    // #[returns(bool)]
    // PauseParam {},
    // #[returns(IbcEndpoint)]
    // Channel {},
    // #[returns(String)]
    // ASM {},
}

#[cw_serde]
pub struct RelayInputData {
    pub dest_token: String,
    pub amount: Uint128,
    pub src_chain_id: String,
    pub deposit_id: String,
    pub recipient: String,
    pub depositor: String,
}

#[cw_serde]
pub struct RelayData {
    pub relay_input_data: RelayInputData,
    pub contract_addr: String,
}

impl RelayData {
    pub fn get_abi_encoded_bytes(&self) -> Bytes {
        let mut bytes: Bytes = vec![];
        bytes.append(&mut self.relay_input_data.amount.u128().to_be_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.src_chain_id.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.deposit_id.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.dest_token.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.recipient.as_bytes().to_vec());
        bytes.append(&mut self.relay_input_data.depositor.as_bytes().to_vec());
        bytes.append(&mut self.contract_addr.as_bytes().to_vec());

        return bytes;
    }
}
