use crate::constants::{ADMIN, ASSET_FORWARDER, AUTHORITY, RESOURCE_SETTER};
use crate::{
    AssetForwarderAccount, Balance, DstDetails, RoleAccount, _is_native, _transfer_native_from,
    _transfer_token_from,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[derive(Accounts)]
pub struct Rescue<'info> {
    #[account(mut,seeds=[ASSET_FORWARDER],bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut)]
    signer: Signer<'info>,
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    #[account(mut)]
    pub recipient_ata: Option<InterfaceAccount<'info, TokenAccount>>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    // Vault Will Be Responsible For Managing Contract Balance, also responsible for signing
    #[account(mut,seeds=[AUTHORITY],bump)]
    pub authority: Account<'info, Balance>,
    #[account(mut,constraint = asset_forwarder_account.authority == authority.key())]
    pub authority_ata: Option<InterfaceAccount<'info, TokenAccount>>,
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

pub fn handle(
    ctx: Context<Rescue>,
    src_token: Pubkey,
    amount: u64,
    decimals: Option<u8>,
) -> Result<()> {
    if _is_native(src_token) {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.authority.to_account_info(),
            ctx.accounts.recipient.to_account_info(),
            amount,
            true,
        )?;
    } else {
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let authority_ata = ctx.accounts.authority_ata.clone().unwrap();
        let recipient_ata = ctx.accounts.recipient_ata.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        _transfer_token_from(
            token_program.to_account_info(),
            authority_ata.to_account_info(),
            recipient_ata.to_account_info(),
            ctx.accounts.authority.to_account_info(),
            mint.to_account_info(),
            ctx.bumps.authority,
            amount,
            decimals.unwrap(),
        )?;
    }
    Ok(())
}
