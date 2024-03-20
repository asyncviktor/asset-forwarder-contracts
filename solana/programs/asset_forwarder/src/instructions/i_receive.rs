use crate::{
    AssetForwarderAccount, AssetForwarderError, Balance, DepositData, _is_in_limit, _is_native,
    _transfer_native_from, _transfer_token_from, AUTHORITY,
};
use anchor_lang::prelude::*;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};
use ethabi_solana::{decode, ParamType, Token};

#[derive(Accounts)]
pub struct IReceive<'info> {
    #[account(mut)]
    pub dapp_account: Account<'info, AssetForwarderAccount>,

    #[account()]
    pub gateway_authority: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub fn handle(
    ctx: Context<IReceive>,
    request_sender: String,
    packet: Vec<u8>,
    src_chain_id: String,
) -> Result<Vec<u8>> {
    let af_account = &ctx.accounts.dapp_account;
    if ctx.accounts.gateway_authority.key() != af_account.gateway {
        return Err(AssetForwarderError::UnAuthorizedGateway.into());
    }

    let (recipient, tokens_array, amounts_array) = decode_ireceive_packet(&packet)?;
    if tokens_array.len() != amounts_array.len() {
        return Err(AssetForwarderError::InvalidRefundData.into());
    }
    for idx in 0..tokens_array.len() {
        //TODO: will need to filter account info from remaining accounts
        // if amounts_array[idx] > 0 {
        //     if tokens_array[idx] != self.native_token {
        //         transfer(tokens_array[idx], recipient, amounts_array[idx], &[])?;
        //     } else {
        //         self._transfer_native(recipient, amounts_array[idx])?;
        //     }
        // }
    }
    Ok(vec![])
}

fn decode_ireceive_packet(payload: &Vec<u8>) -> Result<(Pubkey, Vec<Pubkey>, Vec<u128>)> {
    let decoded_data = decode(
        &[
            ParamType::String,
            ParamType::Array(Box::new(ParamType::Bytes)),
            ParamType::Array(Box::new(ParamType::Uint(128))),
        ],
        &payload,
    );

    if decoded_data.is_err() {
        return Err(AssetForwarderError::DecodeError.into());
    }
    let decoded = decoded_data.unwrap();

    let recipient: Pubkey = Pubkey::try_from(
        decoded[0]
            .clone()
            .into_bytes()
            .expect("refund_forwarder: could not decode recipient address into string"),
    )
    .expect("refund_forwarder: could not convert recipient into Pubkey");

    let tokens_array_token: Vec<Token> = decoded[1]
        .clone()
        .into_array()
        .expect("refund_forwarder: could not decode token addresses array from payload");
    let mut tokens_array: Vec<Pubkey> = vec![];
    for i in 0..tokens_array_token.len() {
        tokens_array.push(
            Pubkey::try_from(
                tokens_array_token[i]
                    .clone()
                    .into_bytes()
                    .expect("refund_forwarder: could not get string out of token addresses vec"),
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
    return Ok((recipient, tokens_array, amounts_array));
}
