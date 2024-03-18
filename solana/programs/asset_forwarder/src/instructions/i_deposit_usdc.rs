use crate::{AssetForwarderAccount, Bytes32, DepositData, FundsDepositedUSDC, _is_in_limit};
use anchor_lang::prelude::*;
use anchor_lang::system_program::{transfer, Transfer};
use anchor_spl::token::Burn;
use anchor_spl::*;
use ethabi_solana::Bytes;

#[derive(Accounts)]
pub struct IDepositUSDC<'info> {
    #[account(mut)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,

    #[account(mut)]
    pub depositor: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub fn handle(
    ctx: Context<IDepositUSDC>,
    partner_id: u128,
    dst_domain: u32,
    recipient: Bytes32,
    amount: u64,
) -> Result<u128> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    _is_in_limit(amount)?;

    // self._pull_or_transfer(
    //     deposit_data.src_token,
    //     self.env().caller(),
    //     self.env().account_id(),
    //     deposit_data.amount,
    // )?;

    let usdc_nonce = 0;

    // emit!(FundsDepositedUSDC {
    //     partner_id,
    //     amount,
    //     src_token: deposit_data.src_token,
    //     recipient,
    //     depositor: deposit_data.refund_recipient,
    //     usdc_nonce,
    //     dst_domain
    // });
    Ok(usdc_nonce)
}
