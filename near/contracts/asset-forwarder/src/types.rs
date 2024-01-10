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
    pub deposit_id: U128,
    pub dest_token: AccountId,
    pub recipient: Vec<u8>,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct RelayDataMessage {
    pub amount: U128,
    pub src_chain_id: Bytes32,
    pub deposit_id: U128,
    pub dest_token: AccountId,
    pub recipient: Vec<u8>,
    pub message: Vec<u8>,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct DepositData {
    pub partner_id: U128,
    pub amount: U128,
    pub dest_amount: U128,
    pub src_token: AccountId,
    pub refund_recipient: AccountId,
    pub dest_chain_id_bytes: Bytes32,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct IDepositArgs {
    pub deposit_data: DepositData,
    pub dest_token: Vec<u8>,
    pub recipient: Vec<u8>,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct IDepositMessageArgs {
    pub deposit_data: DepositData,
    pub dest_token: Vec<u8>,
    pub recipient: Vec<u8>,
    pub message: Vec<u8>,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct IDepositInfoUpdateArgs {
    pub src_token: AccountId,
    pub fee_amount: U128,
    pub deposit_id: U128,
    pub initiate_withdrawal: bool,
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
