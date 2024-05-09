use crate::constants::{ADMIN, ASSET_FORWARDER, AUTHORITY, VAULT};
use crate::{AssetForwarderAccount, Balance, RoleAccount, _keccak256};
use anchor_lang::prelude::*;

#[derive(Accounts)]
pub struct Initialize<'info> {
    #[account(init, seeds=[ASSET_FORWARDER], bump,  payer = signer, space = AssetForwarderAccount::SIZE)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(mut)]
    pub signer: Signer<'info>,
    // Vault Will Be Responsible For Managing Contract Balance,
    #[account(init, seeds=[VAULT], bump, payer = signer, space = Balance::SIZE)]
    pub vault: Account<'info, Balance>,
    // responsible for signing
    #[account(init, seeds=[AUTHORITY], bump, payer = signer, space = Balance::SIZE)]
    pub authority: Account<'info, Balance>,
    // grant admin role to deployer
    #[account(init, payer = signer, space= RoleAccount::SIZE, seeds = [ADMIN, signer.key.to_bytes().as_ref()], bump)]
    pub admin_pda_account: Account<'info, RoleAccount>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn handler(
    ctx: Context<Initialize>,
    chain_id: String,
    router_middleware_base: String,
    gateway_authority: Pubkey,
) -> Result<()> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    af_account.chain_id = chain_id.clone();
    af_account.deposit_nonce = 0;
    af_account.paused = false;
    af_account.gateway_authority = gateway_authority;
    af_account.router_middleware_base = _keccak256(&router_middleware_base.as_bytes().to_vec());
    af_account.authority_bump = ctx.bumps.authority;
    af_account.vault_bump = ctx.bumps.vault;
    af_account.asset_forwarder_bump = ctx.bumps.asset_forwarder_account;
    Ok(())
}
