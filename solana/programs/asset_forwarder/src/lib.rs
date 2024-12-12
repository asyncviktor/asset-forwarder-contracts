pub mod _impl;
pub mod _internal;
pub mod constants;
pub mod error;
pub mod events;
pub mod instructions;
pub mod local_account;
pub mod state;
pub mod types;

use anchor_lang::prelude::*;
use anchor_lang::{
    prelude::Context,
    solana_program::{rent::Rent, sysvar::Sysvar},
    Key, Result, ToAccountInfo,
};

pub const AUTHORIZED_DEPLOYER: &str = "5joV91erMJiWcNNVErXQXauddTpDF5EvDCY3LKrduTZj";
declare_id!("8UusJQn5C2yZ7Ft2dHfDnXqeSQdUzhiEe3gvLw35gQ8F");

#[cfg(not(feature = "no-entrypoint"))]
solana_security_txt::security_txt! {
    name: "Asset Forwarder Contracts",
    project_url: "https://github.com/router-protocol/asset-forwarder-contracts",
    contacts: "",
    policy: "",
    preferred_languages: "en",
    auditors: "Oak Security"
}

pub use constants::*;
pub use error::*;
pub use events::*;
pub use state::*;
pub use types::*;

#[program]
pub mod asset_forwarder {
    use super::*;
    use _internal::_when_not_pause;
    pub use instructions::*;
    pub use local_account::*;

    // pub use _internal::*;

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

    pub fn i_deposit_info(
        ctx: Context<IDepositInfo>,
        fee_amount: u64,
        deposit_id: u128,
        initiate_withdrawal: bool,
    ) -> Result<u128> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_deposit_info::handle(ctx, fee_amount, deposit_id, initiate_withdrawal)
    }

    pub fn i_deposit(
        ctx: Context<IDeposit>,
        deposit_data: DepositData,
        dst_token: Vec<u8>,
        recipient: Vec<u8>,
    ) -> Result<u128> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_deposit::handle(ctx, deposit_data, dst_token, recipient)
    }

    pub fn swap_and_i_deposit(
        ctx: Context<SwapAndIDeposit>,
        deposit_data: DepositData,
        max_amount: u64,
        dst_token: Vec<u8>,
        recipient: Vec<u8>,
    ) -> Result<u128> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        swap_and_i_deposit::handle(ctx, deposit_data, max_amount, dst_token, recipient)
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

    pub fn swap_and_i_deposit_message(
        ctx: Context<SwapAndIDepositMessage>,
        packet_seed: Vec<u8>,
        deposit_data: DepositData,
        max_amount: u64,
        dst_token: Vec<u8>,
        recipient: Vec<u8>,
    ) -> Result<u128> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        swap_and_i_deposit_message::handle(
            ctx,
            packet_seed,
            deposit_data,
            max_amount,
            dst_token,
            recipient,
        )
    }

    pub fn i_relay(
        ctx: Context<IRelay>,
        claim_msg_hash: [u8; 32],
        relay_data: RelayData,
        forwarder_evm_address: [u8; 20],
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay::handle(ctx, claim_msg_hash, relay_data, forwarder_evm_address)
    }

    pub fn swap_and_i_relay(
        ctx: Context<SwapAndIRelay>,
        claim_msg_hash: [u8; 32],
        relay_data: RelayData,
        max_amount: u64,
        forwarder_evm_address: [u8; 20],
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        swap_and_i_relay::handle(
            ctx,
            claim_msg_hash,
            relay_data,
            max_amount,
            forwarder_evm_address,
        )
    }

    pub fn i_relay_message<'info>(
        ctx: Context<IRelayMessage>,
        i_relay_message_execution_seed: Vec<u8>,
        relay_data: RelayDataMessage,
        forwarder_evm_address: [u8; 20],
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay_message::i_relay_message(
            ctx,
            i_relay_message_execution_seed,
            relay_data,
            forwarder_evm_address,
        )
    }

    pub fn attach_i_relay_message(
        ctx: Context<IRelayMessageAttachPacket>,
        i_relay_message_execution_seed: Vec<u8>,
        packet_seed: Vec<u8>,
        packet: Vec<u8>,
    ) -> Result<()> {
        _when_not_pause(&ctx.accounts.asset_forwarder_account)?;
        i_relay_message::attach_i_relay_message(
            ctx,
            i_relay_message_execution_seed,
            packet_seed,
            packet,
        )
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

    pub fn rescue(ctx: Context<Rescue>, amount: u64, decimals: Option<u8>) -> Result<()> {
        rescue::handle(ctx, amount, decimals)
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
        _ctx: Context<GrantRole>,
        _role: String,
        _grantee_pub_key: Pubkey,
    ) -> Result<()> {
        Ok(())
    }

    pub fn revoke_role(
        _ctx: Context<RevokeRole>,
        _role: String,
        _revokee_pub_key: Pubkey,
    ) -> Result<()> {
        Ok(())
    }

    pub fn grant_admin_role(
        _ctx: Context<GrantAdminRole>,
        _role: String,
        _grantee_pub_key: Pubkey,
    ) -> Result<()> {
        Ok(())
    }

    pub fn revoke_admin_role(
        _ctx: Context<RevokeAdminRole>,
        _role: String,
        _revokee_pub_key: Pubkey,
    ) -> Result<()> {
        Ok(())
    }

    pub fn transfer_default_admin_role(
        _ctx: Context<TransferDefaultAdminRole>,
        _revokee_pub_key: Pubkey,
    ) -> Result<()> {
        Ok(())
    }

    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
    /// CRUD: ARGS ACCOUNT
    /////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

    pub fn initialize_packet_account(
        ctx: Context<InitializePacketAccount>,
        seed: Vec<u8>,
        packet: Option<Vec<u8>>,
    ) -> Result<()> {
        args_account::initialize_packet_account(ctx, seed, packet)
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

    ////////////////////////////////////////////////////////////////////////////////////
    /// User ACCOUNTS
    ////////////////////////////////////////////////////////////////////////////////////

    pub fn create_user_account(ctx: Context<CreateUserAccount>) -> Result<()> {
        local_account::user::create_user_account(ctx)
    }

    pub fn withdraw_lamport(ctx: Context<WithdrawLamport>, amount: u64) -> Result<()> {
        local_account::user::withdraw_lamport(ctx, amount)
    }

    pub fn close_user_account(_ctx: Context<CloseUserAccount>) -> Result<()> {
        Ok(())
    }

    ////////////////////////////////////////////////////////////////////////////////////
    /// User Token ACCOUNTS
    ////////////////////////////////////////////////////////////////////////////////////

    pub fn create_user_token_account(_ctx: Context<CreateUserTokenAccount>) -> Result<()> {
        Ok(())
    }

    pub fn withdraw_spl_token(ctx: Context<WithdrawSplToken>, amount: u64) -> Result<()> {
        local_account::user_token_account::withdraw_spl_token(ctx, amount)
    }

    pub fn close_user_token_account(ctx: Context<CloseUserTokenAccount>) -> Result<()> {
        local_account::user_token_account::close_user_token_account(ctx)
    }
}
