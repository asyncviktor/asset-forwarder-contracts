use crate::constants::EXTERNAL_BRIDGE;
use crate::{
    ExternalBridgeAccount, ExternalBridgeError, UpdatedPause, _when_not_pause, _when_pause,
};
use anchor_lang::prelude::*;

#[event_cpi]
#[derive(Accounts)]
#[instruction()]
pub struct Pauseable<'info> {
    #[account(mut, seeds=[EXTERNAL_BRIDGE], bump = external_bridge_account.self_bump)]
    pub external_bridge_account: Account<'info, ExternalBridgeAccount>,
    #[account(
        mut,
        constraint = external_bridge_account.owner == signer.key() @ExternalBridgeError::OnlyOwner
    )]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub fn pause(ctx: Context<Pauseable>) -> Result<()> {
    _when_not_pause(&ctx.accounts.external_bridge_account)?;
    ctx.accounts.external_bridge_account.paused = true;
    emit_cpi!(UpdatedPause { pause: true });
    Ok(())
}

pub fn unpause(ctx: Context<Pauseable>) -> Result<()> {
    _when_pause(&ctx.accounts.external_bridge_account)?;
    ctx.accounts.external_bridge_account.paused = false;
    emit_cpi!(UpdatedPause { pause: false });
    Ok(())
}

pub fn switch_pause(ctx: Context<Pauseable>) -> Result<()> {
    ctx.accounts.external_bridge_account.paused = !ctx.accounts.external_bridge_account.paused;
    emit_cpi!(UpdatedPause {
        pause: ctx.accounts.external_bridge_account.paused
    });
    Ok(())
}
