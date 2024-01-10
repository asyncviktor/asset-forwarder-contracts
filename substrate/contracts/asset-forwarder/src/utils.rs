pub mod utils {

    use crate::types::types::{Error, Result};
    use core::str::FromStr;
    use ethabi::{decode, ParamType, Token};
    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    use ink::primitives::AccountId;
    use ink::storage::traits::StorageLayout;
    use scale::KeyedVec;

    use ink::env::{debug_println, ecdsa_recover, ecdsa_to_eth_address};

    use crate::types::types::{Bytes20, Bytes32};
    use ink::env::hash::{HashOutput, Keccak256};

    // use ink_prelude::string::String as InkString;

    pub fn keccak256(input: &InkVec<u8>) -> Bytes32 {
        let mut checkpoint = <Keccak256 as HashOutput>::Type::default(); // 256-bit buffer
        ink::env::hash_bytes::<Keccak256>(&input, &mut checkpoint);
        checkpoint
    }

    // pub fn get_str_from_account_id(account_id: &AccountId) -> Result<InkString> {
    //     let slice: &[u8; 32] = account_id.as_ref();
    //     let ss58_address = sp_core::crypto::AccountId32::from_slice(slice).unwrap();
    //     Ok(ss58_address.to_ss58check())
    // }

    pub fn get_account_id_from_str(str_account: &str) -> Result<AccountId> {
        // let ss58_address: sp_core::crypto::AccountId32 =
        //     sp_core::crypto::AccountId32::from_str(str_account).unwrap();
        // let slice = ss58_address.as_slice();
        // let res = <&[u8] as TryInto<[u8; 32]>>::try_into(slice);
        // if res.is_err() {
        //     return Err(Error::InvalidAddress());
        // }
        // Ok(AccountId::from(res.unwrap()))
        let bytes: Vec<u8> = hex::decode(str_account).unwrap();
        let array_data: [u8; 32] = bytes.try_into().unwrap();
        let account = AccountId::try_from(array_data).expect("You should handle this properly.");
        Ok(account)
    }

    pub fn get_str_from_account_id(account_id: &AccountId) -> InkString {
        hex::encode(account_id)
    }

    pub fn get_account_id_to_vec(account_id: &AccountId) -> [u8; 32] {
        let array_data: [u8; 32] = *account_id.clone().as_ref();
        array_data
    }

    pub(crate) fn decode_ireceive_packet(
        payload: &Vec<u8>,
    ) -> (AccountId, Vec<AccountId>, Vec<u128>) {
        let decoded_data = decode(
            &[
                ParamType::String,
                ParamType::Array(Box::new(ParamType::String)),
                ParamType::Array(Box::new(ParamType::Uint(128))),
            ],
            &payload,
        );

        if decoded_data.is_err() {
            let format_str: String = format!("deposit: could not decode payload into recipient,tokens and amounts. Error in decoding: {:?}", decoded_data.unwrap_err());
            panic!("{}", &format_str);
        }
        let decoded = decoded_data.unwrap();

        let recipient: AccountId = get_account_id_from_str(
            &decoded[0]
                .clone()
                .into_string()
                .expect("refund_forwarder: could not decode recipient address into string"),
        )
        .expect("refund_forwarder: could not convert recipient into AccountId");

        let tokens_array_token: Vec<Token> = decoded[1]
            .clone()
            .into_array()
            .expect("refund_forwarder: could not decode token addresses array from payload");
        let mut tokens_array: Vec<AccountId> = vec![];
        for i in 0..tokens_array_token.len() {
            tokens_array.push(
                get_account_id_from_str(
                    &tokens_array_token[i].clone().into_string().expect(
                        "refund_forwarder: could not get string out of token addresses vec",
                    ),
                )
                .expect("refund_forwarder: could not get account id from token address"),
            );
        }

        let amounts_token: Vec<Token> = decoded[2]
            .clone()
            .into_array()
            .expect("refund_forwarder: could not decode amounts array from payload");
        let mut amounts_array: Vec<u128> = vec![];
        for i in 0..amounts_token.len() {
            amounts_array.push(
                amounts_token[i]
                    .clone()
                    .into_uint()
                    .expect("refund_forwarder: could not get uint out of amount vec")
                    .as_u128(),
            );
        }

        if tokens_array.len() != amounts_array.len() {
            panic!("{}", "refund_forwarder: array length mismatch");
        }

        return (recipient, tokens_array, amounts_array);
    }
}
