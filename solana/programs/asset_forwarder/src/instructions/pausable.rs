use crate::_internal::{_when_not_pause, _when_pause};
use crate::constants::{ASSET_FORWARDER, PAUSER};
use crate::{
    AssetForwarderAccount, AssetForwarderError, EmptyAccount, UpdatedPause, ADMIN,
    DEFAULT_ROLE_ADMIN,
};
use anchor_lang::prelude::*;

#[event_cpi]
#[derive(Accounts)]
#[instruction()]
pub struct Pauseable<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    // Pauser Account
    #[account(seeds = [PAUSER, signer.key.as_ref()], bump)]
    pub pauser_acc: Option<Account<'info, EmptyAccount>>,
    // Pauser ADMIN Account
    #[account(seeds = [PAUSER, ADMIN, signer.key.as_ref()], bump)]
    pub pauser_role_admin_acc: Option<Account<'info, EmptyAccount>>,
    // DEFAULT ADMIN Account
    #[account(seeds = [DEFAULT_ROLE_ADMIN, signer.key.as_ref()], bump)]
    pub default_admin_acc: Option<Account<'info, EmptyAccount>>,
    pub system_program: Program<'info, System>,
}

fn _validate_access(ctx: &Context<Pauseable>) -> Result<()> {
    if ctx.accounts.default_admin_acc.is_none()
        && ctx.accounts.pauser_acc.is_none()
        && ctx.accounts.pauser_role_admin_acc.is_none()
    {
        return Err(AssetForwarderError::UnAuthorized.into());
    }
    Ok(())
}

pub(crate) fn pause(ctx: Context<Pauseable>) -> Result<()> {
    _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
    _validate_access(&ctx)?;
    ctx.accounts.asset_forwarder_account.paused = true;
    emit_cpi!(UpdatedPause { pause: true });
    Ok(())
}

pub(crate) fn unpause(ctx: Context<Pauseable>) -> Result<()> {
    _when_pause(&ctx.accounts.asset_forwarder_account)?;
    _validate_access(&ctx)?;
    ctx.accounts.asset_forwarder_account.paused = false;
    emit_cpi!(UpdatedPause { pause: false });
    Ok(())
}

pub(crate) fn switch_pause(ctx: Context<Pauseable>) -> Result<()> {
    _validate_access(&ctx)?;
    ctx.accounts.asset_forwarder_account.paused = !ctx.accounts.asset_forwarder_account.paused;
    emit_cpi!(UpdatedPause {
        pause: ctx.accounts.asset_forwarder_account.paused
    });
    Ok(())
}
