use crate::constants::EXTERNAL_BRIDGE;
use crate::{
     ExternalBridgeAccount, ExternalBridgeError, _transfer_native_from, _transfer_token_from
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[derive(Accounts)]
pub struct Rescue<'info> {
    #[account(
        mut,
        seeds = [EXTERNAL_BRIDGE], 
        bump
    )]
    pub external_bridge_account: Account<'info, ExternalBridgeAccount>,
    #[account(
        mut,
        constraint = external_bridge_account.owner == signer.key() @ExternalBridgeError::OnlyOwner
    )]
    signer: Signer<'info>,
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    #[account(mut)]
    pub recipient_ata: Option<InterfaceAccount<'info, TokenAccount>>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    #[account(mut)]
    pub external_bridge_ata: Option<InterfaceAccount<'info, TokenAccount>>,
    pub system_program: Program<'info, System>,
}

pub fn handle(
    ctx: Context<Rescue>,
    amount: u64,
    decimals: Option<u8>,
) -> Result<()> {
    if ctx.accounts.mint.is_none() {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.external_bridge_account.to_account_info(),
            ctx.accounts.recipient.to_account_info(),
            amount,
            true,
        )?;
    } else {
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let external_bridge_ata = ctx.accounts.external_bridge_ata.clone().unwrap();
        let recipient_ata = ctx.accounts.recipient_ata.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        _transfer_token_from(
            token_program.to_account_info(),
            external_bridge_ata.to_account_info(),
            recipient_ata.to_account_info(),
            ctx.accounts.external_bridge_account.to_account_info(),
            mint.to_account_info(),
            ctx.accounts.external_bridge_account.self_bump,
            amount,
            decimals.unwrap(),
        )?;
    }
    Ok(())
}
