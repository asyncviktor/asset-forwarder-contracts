use crate::constants::{ASSET_FORWARDER, RESOURCE_SETTER};
use crate::{AssetForwarderAccount, RoleAccount};
use anchor_lang::prelude::*;

#[derive(Accounts)]
pub struct Setter<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER],bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    // this will vaildate if signer have resource setter role or not
    #[account(
        seeds = [
            RESOURCE_SETTER,
            signer.key.to_bytes().as_ref()
        ],
        bump
    )]
    resource_setter_account: Account<'info, RoleAccount>,
}

pub(crate) fn set_gateway(ctx: Context<Setter>, gateway: Pubkey) -> Result<()> {
    ctx.accounts.asset_forwarder_account.gateway_authority = gateway;
    Ok(())
}
