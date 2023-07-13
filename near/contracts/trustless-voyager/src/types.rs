use near_sdk::{
    borsh::{self, BorshDeserialize, BorshSerialize},
    json_types::U128,
    serde::{Deserialize, Serialize},
    AccountId,
};

pub type Bytes32 = [u8; 32];

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct RelayData {
    pub amount: U128,
    pub src_chain_id: Bytes32,
    pub relayer_fee_pct: U128,
    pub deposit_id: U128,
    pub dest_token: AccountId,
    pub recipient: Vec<u8>,
    pub depositor: Vec<u8>,
    pub router_address: Vec<u8>,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct RoleData {
    pub members: Vec<AccountId>,
    pub admin_role: Vec<u8>,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct ForwarderBalances {
    pub forwarder: AccountId,
    pub token: AccountId,
}
