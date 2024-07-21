use crate::_internal::_keccak256;
use crate::constants::{ASSET_FORWARDER, RESOURCE_SETTER};
use crate::{
    AssetForwarderAccount, AssetForwarderError, ChainIdUpdated, EmptyAccount, GatewayUpdated,
    RouterMiddlewareUpdated, ADMIN, DEFAULT_ROLE_ADMIN,
};
use anchor_lang::prelude::*;

#[event_cpi]
#[derive(Accounts)]
pub struct Setter<'info> {
    #[account(mut, seeds = [ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    // this will vaildate if signer have resource setter role or not
    #[account(seeds = [RESOURCE_SETTER, signer.key.as_ref()], bump)]
    resource_setter_acc: Option<Account<'info, EmptyAccount>>,
    #[account(seeds = [RESOURCE_SETTER, ADMIN, signer.key.as_ref()], bump)]
    resource_setter_admin_acc: Option<Account<'info, EmptyAccount>>,
    // DEFAULT ADMIN Account
    #[account(seeds = [DEFAULT_ROLE_ADMIN, signer.key.as_ref()], bump)]
    pub default_admin_acc: Option<Account<'info, EmptyAccount>>,
}

fn _validate_access(ctx: &Context<Setter>) -> Result<()> {
    if ctx.accounts.default_admin_acc.is_none()
        && ctx.accounts.resource_setter_acc.is_none()
        && ctx.accounts.resource_setter_admin_acc.is_none()
    {
        return Err(AssetForwarderError::UnAuthorized.into());
    }
    Ok(())
}

pub(crate) fn set_gateway(ctx: Context<Setter>, gateway: Pubkey) -> Result<()> {
    _validate_access(&ctx)?;
    ctx.accounts.asset_forwarder_account.gateway_authority = gateway;
    emit_cpi!(GatewayUpdated { gateway });
    Ok(())
}

pub(crate) fn set_chain_id(ctx: Context<Setter>, chain_id: String) -> Result<()> {
    _validate_access(&ctx)?;
    ctx.accounts.asset_forwarder_account.chain_id = chain_id.clone();
    emit_cpi!(ChainIdUpdated { chain_id });
    Ok(())
}

pub(crate) fn set_router_middleware_base(
    ctx: Context<Setter>,
    router_middleware_base: String,
) -> Result<()> {
    _validate_access(&ctx)?;
    ctx.accounts.asset_forwarder_account.router_middleware_base =
        _keccak256(&router_middleware_base.as_bytes().to_vec());
    emit_cpi!(RouterMiddlewareUpdated {
        middleware: router_middleware_base
    });
    Ok(())
}
