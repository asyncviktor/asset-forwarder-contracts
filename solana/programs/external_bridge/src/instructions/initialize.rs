use crate::constants::EXTERNAL_BRIDGE;
use crate::{ExternalBridgeAccount, ExternalBridgeError, AUTHORIZED_DEPLOYER};
use anchor_lang::prelude::*;
use std::str::FromStr;

#[derive(Accounts)]
pub struct Initialize<'info> {
    #[account(
        init,
        payer = signer,
        space = ExternalBridgeAccount::SIZE, 
        seeds = [EXTERNAL_BRIDGE], 
        bump
    )]
    pub external_bridge: Account<'info, ExternalBridgeAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub fn handler(
    ctx: Context<Initialize>,
    cctp_local_token: Pubkey,
    cctp_program: Pubkey,
    owner: Pubkey,
) -> Result<()> {
    if Pubkey::from_str(AUTHORIZED_DEPLOYER).unwrap_or_default() != ctx.accounts.signer.key() {
        return Err(ExternalBridgeError::UnAuthorizedDeployer.into());
    }
    let external_acc = &mut ctx.accounts.external_bridge;
    external_acc.usdc_token = cctp_local_token;
    external_acc.owner = owner;
    external_acc.usdc_token = cctp_local_token;
    external_acc.paused = false;
    external_acc.cctp_program = cctp_program;
    external_acc.self_bump = ctx.bumps.external_bridge;
    Ok(())
}
