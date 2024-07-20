use crate::_internal::{_when_not_pause, _when_pause};
use crate::constants::{ASSET_FORWARDER, PAUSER};
use crate::{AssetForwarderAccount, EmptyAccount};
use anchor_lang::prelude::*;

#[derive(Accounts)]
#[instruction()]
pub struct Pauseable<'info> {
    #[account(mut,seeds=[ASSET_FORWARDER],bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,

    #[account(mut)]
    pub signer: Signer<'info>,
    // Role Based Account
    #[account(
        seeds = [
            PAUSER,
            signer.key.to_bytes().as_ref()
        ],
        bump
    )]
    pub pauser_pda_account: Account<'info, EmptyAccount>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn pause(ctx: Context<Pauseable>) -> Result<()> {
    _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
    ctx.accounts.asset_forwarder_account.paused = true;
    Ok(())
}

pub(crate) fn unpause(ctx: Context<Pauseable>) -> Result<()> {
    _when_pause(&ctx.accounts.asset_forwarder_account)?;
    ctx.accounts.asset_forwarder_account.paused = false;
    Ok(())
}

pub(crate) fn switch_pause(ctx: Context<Pauseable>) -> Result<()> {
    ctx.accounts.asset_forwarder_account.paused = !ctx.accounts.asset_forwarder_account.paused;
    Ok(())
}
