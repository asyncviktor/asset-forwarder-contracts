use casper_types::{account::AccountHash, CLType, CLTyped, U128, U256, U512};

use casper_types::bytesrepr::{Error, FromBytes, ToBytes};
use serde::{Deserialize, Serialize};
extern crate alloc;
use alloc::{boxed::Box, string::String, vec::Vec};

pub type Bytes20 = [u8; 20];
pub type Bytes32 = [u8; 32];
pub type Bytes = Vec<u8>;

pub fn bytes20_type() -> CLType {
    CLType::ByteArray(20)
}

pub fn bytes32_type() -> CLType {
    CLType::ByteArray(32)
}

pub fn bytes_type() -> CLType {
    CLType::List(Box::new(CLType::U8))
}

#[derive(Debug, Serialize, Deserialize, PartialEq, Eq, Clone)]
#[serde(rename_all = "snake_case")]
pub struct DepositData {
    pub partner_id: U128,
    pub amount: U512,
    pub dest_amount: U128,
    pub src_token: String,
    pub refund_recipient: AccountHash,
    pub dest_chain_id_bytes: Bytes,
}

#[derive(Clone, Debug, Serialize, Deserialize, PartialEq, Eq, Copy)]
pub struct DestDetails {
    pub domain_id: U128,
    pub fee: U256,
    pub is_set: bool,
}

impl ToBytes for DestDetails {
    fn to_bytes(&self) -> Result<Vec<u8>, Error> {
        let mut result = Vec::new();
        result.extend(self.domain_id.to_bytes()?);
        result.extend(self.fee.to_bytes()?);
        result.extend(self.is_set.to_bytes()?);
        Ok(result)
    }

    fn serialized_length(&self) -> usize {
        self.domain_id.serialized_length()
            + self.fee.serialized_length()
            + self.is_set.serialized_length()
    }
}

impl FromBytes for DestDetails {
    fn from_bytes(bytes: &[u8]) -> Result<(Self, &[u8]), Error> {
        let (domain_id, remainder) = U128::from_bytes(bytes)?;
        let (fee, remainder) = U256::from_bytes(remainder)?;
        let (is_set, remainder) = bool::from_bytes(remainder)?;

        Ok((
            DestDetails {
                domain_id,
                fee,
                is_set,
            },
            remainder,
        ))
    }
}
impl CLTyped for DestDetails {
    fn cl_type() -> CLType {
        CLType::Any
    }
}

#[derive(Debug, Serialize, Deserialize, PartialEq, Eq, Clone)]
#[serde(rename_all = "snake_case")]
pub struct RelayData {
    pub amount: U128,
    pub src_chain_id: Bytes32,
    pub deposit_id: U128,
    pub dest_token: String,
    pub recipient: Vec<u8>,
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub struct RelayDataMessage {
    pub amount: U128,
    pub src_chain_id: Bytes32,
    pub deposit_id: U128,
    pub dest_token: String,
    pub recipient: Vec<u8>,
    pub message: Vec<u8>,
}

#[derive(Debug, PartialEq, Eq, Serialize, Deserialize, Clone)]
#[serde(rename_all = "snake_case")]
pub struct IDepositArgs {
    pub deposit_data: DepositData,
    pub dest_token: Vec<u8>,
    pub recipient: Vec<u8>,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
pub struct IDepositMessageArgs {
    pub deposit_data: DepositData,
    pub dest_token: Vec<u8>,
    pub recipient: Vec<u8>,
    pub message: Vec<u8>,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
pub struct IDepositInfoUpdateArgs {
    pub src_token: String,
    pub fee_amount: U128,
    pub deposit_id: U128,
    pub initiate_withdrawal: bool,
}

#[derive(Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
pub struct ForwarderBalances {
    pub forwarder: AccountHash,
    pub token: String,
}
