use crate::constants::{ADMIN, AUTHORITY, EXTERNAL_BRIDGE};
use crate::{
    Balance, ExternalBridgeAccount, ExternalBridgeError, RoleAccount, AUTHORIZED_DEPLOYER,
};
use anchor_lang::prelude::*;
use std::str::FromStr;

#[derive(Accounts)]
pub struct Initialize<'info> {
    #[account(init,payer = signer,space=ExternalBridgeAccount::SIZE,seeds=[EXTERNAL_BRIDGE],bump)]
    pub external_bridge: Account<'info, ExternalBridgeAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
    // Vault Will Be Responsible For Managing Contract Balance, also responsible for signing
    #[account(init,seeds=[AUTHORITY],bump, payer = signer, space = Balance::SIZE)]
    pub authority: Account<'info, Balance>,
    // grant admin role to deployer
    #[account(init,payer = signer, space=RoleAccount::SIZE, seeds = [ADMIN,signer.key.to_bytes().as_ref()],bump)]
    pub admin_pda_account: Account<'info, RoleAccount>,
}

pub fn handler(
    ctx: Context<Initialize>,
    cctp_local_token: Pubkey,
    cctp_program: Pubkey,
) -> Result<()> {
    if Pubkey::from_str(AUTHORIZED_DEPLOYER).unwrap_or_default() != ctx.accounts.signer.key() {
        return Err(ExternalBridgeError::UnAuthorizedDeployer.into());
    }
    let external_acc = &mut ctx.accounts.external_bridge;
    external_acc.usdc_token = cctp_local_token;
    external_acc.paused = false;
    external_acc.cctp_program = cctp_program;
    let authority = &mut ctx.accounts.authority;
    external_acc.authority = authority.key();
    Ok(())
}
