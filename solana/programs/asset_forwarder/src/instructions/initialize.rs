use std::str::FromStr;

use crate::_internal::_keccak256;
use crate::constants::{ASSET_FORWARDER, AUTHORITY};
use crate::{
    AssetForwarderAccount, AssetForwarderError, EmptyAccount, AUTHORIZED_DEPLOYER,
    DEFAULT_ROLE_ADMIN,
};
use anchor_lang::prelude::*;

#[derive(Accounts)]
pub struct Initialize<'info> {
    #[account(init, seeds=[ASSET_FORWARDER], bump,  payer = signer, space = 8 + AssetForwarderAccount::INIT_SPACE)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(mut)]
    pub signer: Signer<'info>,
    // responsible for signing
    #[account(init, seeds=[AUTHORITY], bump, payer = signer, space = 8 + EmptyAccount::INIT_SPACE)]
    pub authority: Account<'info, EmptyAccount>,
    // grant admin role to deployer
    #[account(
        init,
        payer = signer,
        seeds = [
            DEFAULT_ROLE_ADMIN,
            signer.key.as_ref()
        ],
        space= 8 + EmptyAccount::INIT_SPACE,
        bump,
    )]
    pub default_admin_role: Account<'info, EmptyAccount>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn handler(
    ctx: Context<Initialize>,
    chain_id: String,
    router_middleware_base: String,
    gateway_authority: Pubkey,
) -> Result<()> {
    if Pubkey::from_str(AUTHORIZED_DEPLOYER).unwrap_or_default() != ctx.accounts.signer.key() {
        return Err(AssetForwarderError::UnAuthorized.into());
    }
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    af_account.chain_id = chain_id.clone();
    af_account.deposit_nonce = 0;
    af_account.paused = false;
    af_account.gateway_authority = gateway_authority;
    af_account.router_middleware_base = _keccak256(&router_middleware_base.as_bytes().to_vec());
    af_account.authority_bump = ctx.bumps.authority;
    af_account.self_bump = ctx.bumps.asset_forwarder_account;
    Ok(())
}
