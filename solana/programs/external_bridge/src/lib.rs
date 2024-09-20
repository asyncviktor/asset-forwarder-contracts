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
declare_id!("8FfnVtQ4oS5bU6hhmuJJZmxbG7EzYLKqBm2somvkXR9x");

pub use _internal::*;
pub use constants::*;
pub use error::*;
pub use events::*;
pub use state::*;

#[program]
pub mod external_bridge {
    use super::*;
    pub use instructions::*;

    pub fn initialize(
        ctx: Context<Initialize>,
        usdc_token: Pubkey,
        cctp_prgram: Pubkey,
        owner: Pubkey,
    ) -> Result<()> {
        initialize::handler(ctx, usdc_token, cctp_prgram, owner)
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

    pub fn set_owner(ctx: Context<Setter>, owner: Pubkey) -> Result<()> {
        setter::set_owner(ctx, owner)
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
        ctx: Context<UnsetDstDetails>,
        dst_chain_id_bytes: Pubkey,
    ) -> Result<()> {
        emit_cpi!(DstDetailsRemoved { dst_chain_id_bytes });
        Ok(())
    }

    pub fn rescue(ctx: Context<Rescue>, amount: u64, decimals: Option<u8>) -> Result<()> {
        rescue::handle(ctx, amount, decimals)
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
}
