use crate::constants::{ADMIN, ASSET_FORWARDER, AUTHORITY};
use crate::{AssetForwarderAccount, Balance, RoleAccount, _keccak256};
use anchor_lang::prelude::*;

#[derive(Accounts)]
pub struct Initialize<'info> {
    #[account(init,payer = signer,space=AssetForwarderAccount::SIZE,seeds=[ASSET_FORWARDER],bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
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
    chain_id: String,
    router_middleware_base: String,
    gateway: Pubkey,
) -> Result<()> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    af_account.chain_id = chain_id.clone();
    af_account.deposit_nonce = 0;
    af_account.paused = false;
    af_account.gateway = gateway;
    af_account.router_middleware_base = _keccak256(&router_middleware_base.as_bytes().to_vec());
    let authority = &mut ctx.accounts.authority;
    af_account.authority = authority.key();
    Ok(())
}
