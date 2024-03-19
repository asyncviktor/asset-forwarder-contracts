pub mod _internal;
pub mod constants;
pub mod error;
pub mod events;
pub mod instructions;
pub mod state;
pub mod types;

use anchor_lang::prelude::*;
use anchor_lang::{
    prelude::{Context, Pubkey},
    solana_program::{rent::Rent, sysvar::Sysvar},
    Key, Result, ToAccountInfo,
};
// RouterAssetForwarderAFEqxhqXtJWUMfLWybctdsq
declare_id!("EU617X6Kr3FtHBZygTh2Vjiknafef92g6XGdjvaRzJnt");

pub use _internal::*;
pub use constants::*;
pub use error::*;
pub use events::*;
pub use instructions::*;
pub use state::*;
pub use types::*;

#[program]
pub mod asset_forwarder {
    use super::*;

    pub fn initialize(
        ctx: Context<Initialize>,
        chain_id: String,
        router_middleware_base: String,
        gateway: Pubkey,
    ) -> Result<()> {
        initialize::handler(ctx, chain_id, router_middleware_base, gateway)
    }

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// Execute
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn i_deposit(
        ctx: Context<IDeposit>,
        deposit_data: DepositData,
        dst_token: Vec<u8>,
        recipient: Vec<u8>,
    ) -> Result<u128> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_deposit::handle(ctx, deposit_data, dst_token, recipient)
    }

    pub fn i_deposit_message(
        ctx: Context<IDepositMessage>,
        deposit_data: DepositData,
        dst_token: Bytes,
        recipient: Bytes,
        message: Bytes,
    ) -> Result<u128> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_deposit_message::handle(ctx, deposit_data, dst_token, recipient, message)
    }

    pub fn i_deposit_usdc(
        ctx: Context<IDepositUSDC>,
        partner_id: u64,
        dst_domain: u32,
        mint_recipient: Pubkey,
        amount: u64,
    ) -> Result<u64> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_deposit_usdc::handle(ctx, partner_id, dst_domain, mint_recipient, amount)
    }

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// Setter
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn set_gateway(ctx: Context<Setter>, gateway: Pubkey) -> Result<()> {
        setter::set_gateway(ctx, gateway)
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
