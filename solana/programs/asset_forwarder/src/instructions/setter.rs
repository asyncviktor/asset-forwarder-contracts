use crate::_internal::_keccak256;
use crate::constants::{ASSET_FORWARDER, RESOURCE_SETTER};
use crate::{AssetForwarderAccount, EmptyAccount};
use anchor_lang::prelude::*;

#[derive(Accounts)]
pub struct Setter<'info> {
    #[account(mut, seeds = [ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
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
    resource_setter_account: Account<'info, EmptyAccount>,
}

pub(crate) fn set_gateway(ctx: Context<Setter>, gateway: Pubkey) -> Result<()> {
    ctx.accounts.asset_forwarder_account.gateway_authority = gateway;
    Ok(())
}

pub(crate) fn set_chain_id(ctx: Context<Setter>, chain_id: String) -> Result<()> {
    ctx.accounts.asset_forwarder_account.chain_id = chain_id;
    Ok(())
}

pub(crate) fn set_router_middleware_base(
    ctx: Context<Setter>,
    router_middleware_base: String,
) -> Result<()> {
    ctx.accounts.asset_forwarder_account.router_middleware_base =
        _keccak256(&router_middleware_base.as_bytes().to_vec());
    Ok(())
}

#[derive(Accounts)]
pub struct Getter<'info> {
    #[account(seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
}
