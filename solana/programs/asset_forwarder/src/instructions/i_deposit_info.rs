use crate::{
    AssetForwarderAccount, Balance, DepositInfoUpdate, _is_in_limit, _is_native,
    _transfer_native_from, _transfer_token_from, ASSET_FORWARDER, VAULT,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[event_cpi]
#[derive(Accounts)]
pub struct IDepositInfo<'info> {
    #[account(mut, seeds = [ASSET_FORWARDER], bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(mut)]
    pub depositor_associate_token: Option<InterfaceAccount<'info, TokenAccount>>,
    /// CHECK: will have to move it to sysyem account, authority key
    #[account(mut, seeds= [VAULT], bump = asset_forwarder_account.vault_bump)]
    pub vault: Option<Account<'info, Balance>>,
    #[account(
        mut,
        // associated_token::mint = mint,
        // associated_token::authority = vault,
        // token::token_program = token_program
    )]
    pub vault_associate_token: Option<InterfaceAccount<'info, TokenAccount>>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    pub system_program: Program<'info, System>,
}

pub fn handle(
    ctx: Context<IDepositInfo>,
    src_token: Pubkey,
    fee_amount: u64,
    deposit_id: u128,
    initiate_withdrawal: bool,
    src_token_decimals: Option<u8>,
) -> Result<u128> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    af_account.deposit_nonce = af_account.deposit_nonce + 1;
    if initiate_withdrawal {
        emit_cpi!(DepositInfoUpdate {
            src_token: Pubkey::from([0; 32]),
            fee_amount: 0,
            deposit_id,
            event_nonce: af_account.deposit_nonce,
            initiate_withdrawal,
            depositor: ctx.accounts.depositor.key()
        });
        return Ok(af_account.deposit_nonce);
    }
    _is_in_limit(fee_amount)?;
    let vault = &ctx.accounts.vault.clone().unwrap();
    if _is_native(src_token) {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            vault.to_account_info(),
            fee_amount,
            false,
        )?;
    } else {
        let depositor_associate_token = &ctx.accounts.depositor_associate_token.clone().unwrap();
        let token_program: Interface<TokenInterface> = ctx.accounts.token_program.clone().unwrap();
        let vault_associate_token = ctx.accounts.vault_associate_token.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        _transfer_token_from(
            token_program.to_account_info(),
            depositor_associate_token.to_account_info(),
            vault_associate_token.to_account_info(),
            vault.to_account_info(),
            mint.to_account_info(),
            af_account.vault_bump,
            fee_amount,
            src_token_decimals.unwrap(),
        )?;
    }
    emit_cpi!(DepositInfoUpdate {
        src_token,
        fee_amount,
        deposit_id,
        event_nonce: af_account.deposit_nonce,
        initiate_withdrawal,
        depositor: ctx.accounts.depositor.key()
    });
    Ok(af_account.deposit_nonce)
}
