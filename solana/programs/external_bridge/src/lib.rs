pub mod _internal;
pub mod constants;
pub mod error;
pub mod events;
pub mod instructions;
pub mod state;

use anchor_lang::prelude::*;
use anchor_lang::{
    prelude::{Context, Pubkey},
    solana_program::{rent::Rent, sysvar::Sysvar},
    Key, Result, ToAccountInfo,
};

pub const AUTHORIZED_DEPLOYER: &str = "AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N";
declare_id!("ENgJbaAvq1SmYMzVEhfqUjgQRgHcn6HCnC8bvSof2b5C");

pub use _internal::*;
pub use constants::*;
pub use error::*;
pub use events::*;
pub use instructions::*;
pub use state::*;

#[program]
pub mod external_bridge {
    use super::*;

    pub fn initialize(
        ctx: Context<Initialize>,
        usdc_token: Pubkey,
        cctp_prgram: Pubkey,
    ) -> Result<()> {
        initialize::handler(ctx, usdc_token, cctp_prgram)
    }

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// Execute
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn i_deposit_usdc(
        ctx: Context<IDepositUSDC>,
        partner_id: u64,
        dst_chain_id_bytes: Pubkey,
        mint_recipient: Pubkey,
        amount: u64,
    ) -> Result<u64> {
        _when_not_pause(&ctx.accounts.external_bridge_account)?;
        i_deposit_usdc::handle(ctx, partner_id, dst_chain_id_bytes, mint_recipient, amount)
    }

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// Setter
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn set_usdc_token(ctx: Context<Setter>, usdc_token: Pubkey) -> Result<()> {
        setter::set_usdc_token(ctx, usdc_token)
    }

    pub fn set_cctp_program(ctx: Context<Setter>, cctp_program: Pubkey) -> Result<()> {
        setter::set_cctp_program(ctx, cctp_program)
    }

    pub fn set_dst_details(
        ctx: Context<SetDstDetails>,
        dst_chain_id_bytes: Pubkey,
        dst_domain: u32,
        forwarding_fee: u64,
    ) -> Result<()> {
        setter::set_dst_details(ctx, dst_chain_id_bytes, dst_domain, forwarding_fee)
    }

    pub fn unset_dst_details(
        _ctx: Context<UnsetDstDetails>,
        _dst_chain_id_bytes: Pubkey,
    ) -> Result<()> {
        Ok(())
    }

    pub fn rescue(
        ctx: Context<Rescue>,
        src_token: Pubkey,
        amount: u64,
        decimals: Option<u8>,
    ) -> Result<()> {
        rescue::handle(ctx, src_token, amount, decimals)
    }

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// Impl Pausable
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn pause(ctx: Context<Pauseable>) -> Result<()> {
        pausable::pause(ctx)
    }

    pub fn unpause(ctx: Context<Pauseable>) -> Result<()> {
        pausable::unpause(ctx)
    }

    pub fn switch_pause(ctx: Context<Pauseable>) -> Result<()> {
        pausable::switch_pause(ctx)
    }

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// Impl Access Control
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn grant_role(
        ctx: Context<GrantRole>,
        role: String,
        grantee_pub_key: Pubkey,
    ) -> Result<()> {
        access_control::grant_role(ctx, role, grantee_pub_key)
    }

    pub fn revoke_role(
        ctx: Context<RevokeRole>,
        role: String,
        revokee_pub_key: Pubkey,
    ) -> Result<()> {
        access_control::revoke_role(ctx, role, revokee_pub_key)
    }
}
