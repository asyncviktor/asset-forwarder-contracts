use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};
use crate::_internal::{_is_in_limit, _transfer_token_from};
use crate::constants::USER_ACCOUNT;
use crate::state::UserAccount;
use crate::{AssetForwarderAccount, AssetForwarderError, DepositData, FundsDeposited, ASSET_FORWARDER};

#[event_cpi]
#[derive(Accounts)]
pub struct SwapAndIDeposit<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(
        mut, 
        seeds=[
            USER_ACCOUNT, 
            &depositor.key.as_ref()
        ], 
        bump = depositor_local_account.bump, 
    )]
    pub depositor_local_account: Account<'info, UserAccount>,
    #[account(
        mut, 
        token::token_program = token_program,
        constraint = depositor_local_associate_token.mint.key() == mint.key() @AssetForwarderError::MismatchOwnerOrMint,
        constraint = depositor_local_associate_token.owner.key() == depositor_local_account.key() @AssetForwarderError::MismatchOwnerOrMint,
    )]
    pub depositor_local_associate_token: InterfaceAccount<'info, TokenAccount>,
    #[account(
        init_if_needed, 
        associated_token::mint = mint,
        associated_token::authority = asset_forwarder_account,
        token::token_program = token_program,
        payer = depositor
    )]
    pub asset_forwarder_associate_token: InterfaceAccount<'info, TokenAccount>,
    #[account(mut)]
    pub mint: InterfaceAccount<'info, Mint>,
    pub token_program: Interface<'info, TokenInterface>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn handle(
    ctx: Context<SwapAndIDeposit>,
    swap_deposit_data: DepositData,
    max_amount: u64,
    dst_token: Vec<u8>,
    recipient: Vec<u8>,
) -> Result<u128> {
    let af_account: &mut Account<'_, AssetForwarderAccount> = &mut ctx.accounts.asset_forwarder_account;
    let mut amount = ctx.accounts.depositor_local_associate_token.amount;
    // if  min_return > total_amount
    if swap_deposit_data.amount > amount {
        return Err(AssetForwarderError::SlippageToleranceExceed.into());
    }
    if max_amount != 0 && amount > max_amount {
        amount = max_amount;
    }
    _is_in_limit(amount)?;

    let mut src_token: [u8; 64] = [0; 64];
    src_token[0..32].copy_from_slice(ctx.accounts.token_program.key.as_ref());
    src_token[32..64].copy_from_slice(ctx.accounts.mint.key().as_ref());

    _transfer_token_from(
        ctx.accounts.token_program.to_account_info(),
        ctx.accounts.depositor_local_associate_token.to_account_info(),
        ctx.accounts.asset_forwarder_associate_token.to_account_info(),
        ctx.accounts.depositor_local_account.to_account_info(),
        ctx.accounts.mint.to_account_info(),
        amount,
        ctx.accounts.mint.decimals,
        &[&[USER_ACCOUNT, &ctx.accounts.depositor.key().as_ref(), &[ctx.accounts.depositor_local_account.bump]]]
    )?;

    af_account.deposit_nonce = af_account.deposit_nonce + 1;
    emit_cpi!(FundsDeposited {
        partner_id: swap_deposit_data.partner_id,
        amount: amount,
        dest_chain_id_bytes: swap_deposit_data.dest_chain_id_bytes,
        dest_amount: swap_deposit_data.dest_amount,
        deposit_id: af_account.deposit_nonce,
        src_token,
        recipient,
        depositor: swap_deposit_data.refund_recipient,
        dest_token: dst_token,
    });
    Ok(af_account.deposit_nonce)
}



