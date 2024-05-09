pub mod _impl;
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
declare_id!("G7jXcrNe4R8ohJoZQwNRWYvWrfEJkR1r8M4f9yfxmdtU");

pub use _impl::*;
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

    pub fn i_deposit_info(
        ctx: Context<IDepositInfo>,
        src_token: Pubkey,
        fee_amount: u64,
        deposit_id: u128,
        initiate_withdrawal: bool,
        src_token_decimals: Option<u8>,
    ) -> Result<u128> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_deposit_info::handle(
            ctx,
            src_token,
            fee_amount,
            deposit_id,
            initiate_withdrawal,
            src_token_decimals,
        )
    }

    pub fn i_deposit_message(
        ctx: Context<IDepositMessage>,
        packet_seed: Vec<u8>,
        deposit_data: DepositData,
        dst_token: Vec<u8>,
        recipient: Vec<u8>,
    ) -> Result<u128> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_deposit_message::handle(ctx, packet_seed, deposit_data, dst_token, recipient)
    }

    pub fn i_relay(ctx: Context<IRelay>, relay_data: RelayData) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay::handle(ctx, relay_data)
    }

    pub fn i_relay_message<'info>(
        ctx: Context<'_, '_, '_, 'info, IRelayMessage<'info>>,
        packet_seed: Vec<u8>,
        relay_data: RelayDataMessage,
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay_message::handle(ctx, packet_seed, relay_data)
    }

    pub fn i_receive(
        ctx: Context<IReceive>,
        request_sender: String,
        src_chain_id: String,
    ) -> Result<Vec<u8>> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_receive::handle(ctx, request_sender, src_chain_id)
    }

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// Setter
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn set_gateway(ctx: Context<Setter>, gateway: Pubkey) -> Result<()> {
        setter::set_gateway(ctx, gateway)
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

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// CRUD: ARGS ACCOUNT
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn initialize_packet_account(
        ctx: Context<InitializePacketAccount>,
        seed: Vec<u8>,
    ) -> Result<()> {
        args_account::initialize_packet_account(ctx, seed)
    }

    pub fn update_packet_account(
        ctx: Context<UpdatePacketAccount>,
        seed: Vec<u8>,
        packet: Vec<u8>,
    ) -> Result<()> {
        args_account::update_packet_account(ctx, seed, packet)
    }

    pub fn delete_packet_account(ctx: Context<DeletePacketAccount>, seed: Vec<u8>) -> Result<()> {
        args_account::delete_packet_account(ctx, seed)
    }
}
