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
    prelude::Context,
    solana_program::{rent::Rent, sysvar::Sysvar},
    Key, Result, ToAccountInfo,
};
// RouterAssetForwarderAFEqxhqXtJWUMfLWybctdsq
// 3VGd2bi7Z5tT8aCbEmFoaTV9FQt71fiUXvwVsN4PbBXr
declare_id!("76jog9u7JDioEThuwbRubro5hkWerr7ccxwJpSzjSbFL");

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

    pub fn i_relay(
        ctx: Context<IRelay>,
        claim_msg_hash: [u8; 32],
        relay_data: RelayData,
        forwarder_router_address: String,
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay::handle(ctx, claim_msg_hash, relay_data, forwarder_router_address)
    }

    pub fn i_relay_message<'info>(
        ctx: Context<IRelayMessage>,
        i_relay_message_execution_seed: Vec<u8>,
        packet_seed: Vec<u8>,
        relay_data: RelayDataMessage,
        forwarder_router_address: String,
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay_message::i_relay_message(
            ctx,
            i_relay_message_execution_seed,
            packet_seed,
            relay_data,
            forwarder_router_address,
        )
    }

    pub fn attach_i_relay_message(
        ctx: Context<IRelayMessageAttachPacket>,
        i_relay_message_execution_seed: Vec<u8>,
        packet_seed: Vec<u8>,
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay_message::attach_i_relay_message(ctx, i_relay_message_execution_seed, packet_seed)
    }

    pub fn complete_i_relay_message<'info>(
        ctx: Context<'_, '_, '_, 'info, CompleteIRelayMessage<'info>>,
        i_relay_message_execution_seed: Vec<u8>,
        packet_seed: Vec<u8>,
        claim_msg_hash: [u8; 32],
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay_message::complete_i_relay_message(
            ctx,
            i_relay_message_execution_seed,
            packet_seed,
            claim_msg_hash,
        )
    }

    pub fn i_receive<'info>(
        ctx: Context<'_, '_, '_, 'info, IReceive<'info>>,
        request_sender: String,
        src_chain_id: String,
    ) -> Result<Vec<u8>> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_receive::handle(ctx, request_sender, src_chain_id)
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
    /// Setter
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn set_gateway(ctx: Context<Setter>, gateway: Pubkey) -> Result<()> {
        setter::set_gateway(ctx, gateway)
    }

    pub fn set_router_middleware_base(
        ctx: Context<Setter>,
        router_middleware_base: String,
    ) -> Result<()> {
        setter::set_router_middleware_base(ctx, router_middleware_base)
    }

    pub fn set_chain_id(ctx: Context<Setter>, chain_id: String) -> Result<()> {
        setter::set_chain_id(ctx, chain_id)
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
    /// Getter
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn get_router_middleware_base(ctx: Context<Getter>) -> Result<Bytes32> {
        Ok(ctx.accounts.asset_forwarder_account.router_middleware_base)
    }

    pub fn get_chain_id(ctx: Context<Getter>) -> Result<String> {
        Ok(ctx.accounts.asset_forwarder_account.chain_id.clone())
    }

    pub fn get_gateway_authority(ctx: Context<Getter>) -> Result<Pubkey> {
        Ok(ctx.accounts.asset_forwarder_account.gateway_authority)
    }

    pub fn get_deposit_nonce(ctx: Context<Getter>) -> Result<u128> {
        Ok(ctx.accounts.asset_forwarder_account.deposit_nonce)
    }
    // get_execute_record, has_role [get_info_on_client_side]

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// CRUD: ARGS ACCOUNT
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn initialize_packet_account(
        ctx: Context<InitializePacketAccount>,
        seed: Vec<u8>,
    ) -> Result<()> {
        args_account::initialize_packet_account(ctx, seed)
    }

    pub fn append_packet_account(
        ctx: Context<UpdatePacketAccount>,
        seed: Vec<u8>,
        packet: Vec<u8>,
    ) -> Result<()> {
        args_account::append_packet_account(ctx, seed, packet)
    }

    pub fn update_packet_account(
        ctx: Context<UpdatePacketAccount>,
        seed: Vec<u8>,
        slice: Vec<u8>,
        from: u64,
        to: u64,
    ) -> Result<()> {
        args_account::update_packet_account(ctx, seed, slice, from, to)
    }

    pub fn update_packet_creator(
        ctx: Context<UpdatePacketAccount>,
        seed: Vec<u8>,
        new_owner: Pubkey,
    ) -> Result<()> {
        args_account::update_packet_creator(ctx, seed, new_owner)
    }

    pub fn delete_packet_account(ctx: Context<DeletePacketAccount>, seed: Vec<u8>) -> Result<()> {
        args_account::delete_packet_account(ctx, seed)
    }

    pub fn delete_i_relay_message_execution(
        _ctx: Context<DeleteIRelayMessageExecution>,
        _seed: Vec<u8>,
    ) -> Result<()> {
        Ok(())
    }
}
