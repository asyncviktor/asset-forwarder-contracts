use crate::{
    AssetForwarderAccount, AssetForwarderError, Balance, DepositInfoUpdate, _is_in_limit,
    _is_native, _transfer_native_from, _transfer_token_from, ASSET_FORWARDER, AUTHORITY,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[derive(Accounts)]
pub struct IDepositInfo<'info> {
    #[account(mut,seeds=[ASSET_FORWARDER],bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,

    #[account(mut)]
    pub depositor: Signer<'info>,

    #[account(mut)]
    pub from_ata: Option<InterfaceAccount<'info, TokenAccount>>,
    /// CHECK: will have to move it to sysyem account, authority key
    #[account(mut,seeds=[AUTHORITY],bump)]
    pub to: Option<Account<'info, Balance>>,
    #[account(
        init_if_needed,
        associated_token::mint = mint,
        associated_token::authority = to,
        payer = depositor,
    )]
    pub to_ata: Option<InterfaceAccount<'info, TokenAccount>>,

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
        emit!(DepositInfoUpdate {
            src_token,
            fee_amount,
            deposit_id,
            event_nonce: af_account.deposit_nonce,
            initiate_withdrawal,
            depositor: ctx.accounts.depositor.key()
        });
        return Ok(af_account.deposit_nonce);
    }

    _is_in_limit(fee_amount)?;

    let to = &ctx.accounts.to.clone().unwrap();
    if af_account.authority != to.key() {
        return Err(AssetForwarderError::WrongAuthorityRecipient.into());
    }

    if _is_native(src_token) {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            to.to_account_info(),
            fee_amount,
            false,
        )?;
    } else {
        let from_ata = &ctx.accounts.from_ata.clone().unwrap();
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let to_ata = ctx.accounts.to_ata.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        _transfer_token_from(
            token_program.to_account_info(),
            from_ata.to_account_info(),
            to_ata.to_account_info(),
            to.to_account_info(),
            mint.to_account_info(),
            ctx.bumps.to,
            fee_amount,
            src_token_decimals.unwrap(),
        )?;
    }

    emit!(DepositInfoUpdate {
        src_token,
        fee_amount,
        deposit_id,
        event_nonce: af_account.deposit_nonce,
        initiate_withdrawal,
        depositor: ctx.accounts.depositor.key()
    });
    Ok(af_account.deposit_nonce)
}
