use crate::constants::{ADMIN, ASSET_FORWARDER, VAULT};
use crate::{
    AssetForwarderAccount, Balance, RoleAccount, _is_native, _transfer_native_from,
    _transfer_token_from_pda,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[derive(Accounts)]
pub struct Rescue<'info> {
    #[account(mut, seeds = [ASSET_FORWARDER], bump = asset_forwarder_account.asset_forwarder_bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut)]
    signer: Signer<'info>,
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    #[account(mut)]
    pub recipient_associate_token: Option<InterfaceAccount<'info, TokenAccount>>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    // Vault Will Be Responsible For Managing Contract Balance, also responsible for signing
    #[account(mut, seeds=[VAULT], bump = asset_forwarder_account.vault_bump)]
    pub vault: Account<'info, Balance>,
    #[account(mut)]
    pub vault_assosicate_token: Option<InterfaceAccount<'info, TokenAccount>>,
    // this will vaildate if signer have resource setter role or not
    #[account(
        seeds = [
            ADMIN,
            signer.key.to_bytes().as_ref()
        ],
        bump
    )]
    pub admin_pda_account: Account<'info, RoleAccount>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn handle(
    ctx: Context<Rescue>,
    src_token: Pubkey,
    amount: u64,
    decimals: Option<u8>,
) -> Result<()> {
    if _is_native(src_token) {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.vault.to_account_info(),
            ctx.accounts.recipient.to_account_info(),
            amount,
            true,
        )?;
    } else {
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let vault_assosicate_token = ctx.accounts.vault_assosicate_token.clone().unwrap();
        let recipient_associate_token = ctx.accounts.recipient_associate_token.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        _transfer_token_from_pda(
            token_program.to_account_info(),
            vault_assosicate_token.to_account_info(),
            recipient_associate_token.to_account_info(),
            ctx.accounts.vault.to_account_info(),
            ctx.accounts.asset_forwarder_account.vault_bump,
            mint.to_account_info(),
            amount,
            decimals.unwrap(),
        )?;
    }
    Ok(())
}
