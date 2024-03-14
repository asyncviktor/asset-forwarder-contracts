pub mod utils {
    use crate::types::types::{Bytes, Error, RelayData, RelayDataMessage, Result};
    use ethabi::ethereum_types::U256;
    use ethabi::{decode, encode, ParamType, Token};
    use ink::prelude::boxed::Box as InkBox;
    use ink::prelude::format as InkFormat;
    use ink::prelude::string::String;

    use crate::types::types::Bytes32;
    use ink::env::hash::{HashOutput, Keccak256};
    use ink::prelude::format;
    use ink::prelude::vec;
    use ink::prelude::vec::Vec as InkVec;
    use ink::primitives::AccountId;

    // get bytes to string
    pub fn _get_utf8_bytes_to_string(bytes_string: &Bytes) -> String {
        String::from_utf8_lossy(&bytes_string.as_slice()).into()
    }

    pub fn keccak256(input: &InkVec<u8>) -> Bytes32 {
        let mut checkpoint = <Keccak256 as HashOutput>::Type::default(); // 256-bit buffer
        ink::env::hash_bytes::<Keccak256>(&input, &mut checkpoint);
        checkpoint
    }

    pub fn get_account_id_from_str(mut str_account: &str) -> Result<AccountId> {
        if str_account.starts_with("0x") {
            str_account = &str_account[2..];
        }
        let bytes: InkVec<u8> = hex::decode(str_account).unwrap();
        let array_data: [u8; 32] = bytes.try_into().unwrap();
        let account = AccountId::try_from(array_data).expect("You should handle this properly.");
        Ok(account)
    }

    pub fn get_hex_str_from_account_id(account_id: &AccountId) -> String {
        format!("0x{}", hex::encode(account_id))
    }

    pub fn get_account_id_to_vec(account_id: &AccountId) -> [u8; 32] {
        let array_data: [u8; 32] = *account_id.clone().as_ref();
        array_data
    }

    pub fn get_account_id_from_vec(account_id: InkVec<u8>) -> Result<AccountId> {
        let array_data: [u8; 32] = account_id.try_into().unwrap();
        let account = AccountId::try_from(array_data).expect("You should handle this properly.");
        Ok(account)
    }

    pub(crate) fn decode_ireceive_packet(
        payload: &InkVec<u8>,
    ) -> (AccountId, InkVec<AccountId>, InkVec<u128>) {
        let decoded_data = decode(
            &[
                ParamType::String,
                ParamType::Array(InkBox::new(ParamType::String)),
                ParamType::Array(InkBox::new(ParamType::Uint(128))),
            ],
            &payload,
        );

        if decoded_data.is_err() {
            let format_str: String = InkFormat!("deposit: could not decode payload into recipient,tokens and amounts. Error in decoding: {:?}", decoded_data.unwrap_err());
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

        let tokens_array_token: InkVec<Token> = decoded[1]
            .clone()
            .into_array()
            .expect("refund_forwarder: could not decode token addresses array from payload");
        let mut tokens_array: InkVec<AccountId> = vec![];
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

        let amounts_token: InkVec<Token> = decoded[2]
            .clone()
            .into_array()
            .expect("refund_forwarder: could not decode amounts array from payload");
        let mut amounts_array: InkVec<u128> = vec![];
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

    pub(crate) fn get_i_relay_msg_hash(
        relay_data: &RelayData,
        self_account_id: &AccountId,
    ) -> Result<Bytes32> {
        let amount_token: Token = Token::Uint(U256::from(u128::from(relay_data.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
        let dest_token: Token =
            Token::String(get_hex_str_from_account_id(&relay_data.dest_token.clone()));
        let recipient_token: Token = Token::String(get_hex_str_from_account_id(
            &get_account_id_from_vec(relay_data.recipient.clone())?,
        ));
        let contract_address_token: Token =
            Token::String(get_hex_str_from_account_id(self_account_id));
        let encoded_data: InkVec<u8> = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_token,
            recipient_token,
            contract_address_token,
        ]);
        let msg_hash = keccak256(&encoded_data).try_into();
        if msg_hash.is_err() {
            return Err(Error::MessageHashCalculateError());
        }
        Ok(msg_hash.unwrap())
    }

    pub(crate) fn get_i_relay_message_msg_hash(
        relay_data: &RelayDataMessage,
        self_account_id: &AccountId,
    ) -> Result<Bytes32> {
        let amount_token: Token = Token::Uint(U256::from(u128::from(relay_data.amount.clone())));
        let src_chain_id_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
        let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
        let dest_token: Token =
            Token::String(get_hex_str_from_account_id(&relay_data.dest_token.clone()));
        let recipient_token: Token = Token::String(get_hex_str_from_account_id(
            &get_account_id_from_vec(relay_data.recipient.clone())?,
        ));
        let contract_address_token: Token =
            Token::String(get_hex_str_from_account_id(self_account_id));
        let message_token: Token = Token::Bytes(relay_data.message.clone());

        let encoded_data: InkVec<u8> = encode(&[
            amount_token,
            src_chain_id_token,
            deposit_id_token,
            dest_token,
            recipient_token,
            contract_address_token,
            message_token,
        ]);

        let msg_hash = keccak256(&encoded_data).try_into();
        if msg_hash.is_err() {
            return Err(Error::MessageHashCalculateError());
        }
        Ok(msg_hash.unwrap())
    }
}

pub use utils::*;
