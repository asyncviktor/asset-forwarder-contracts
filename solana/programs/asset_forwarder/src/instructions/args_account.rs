
use crate::{AssetForwarderError, IRelayMessageExecution, PacketAccount};
use anchor_lang::prelude::*;

#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct InitializePacketAccount<'info> {
    #[account(init, payer = signer, seeds=[&seed], bump, space = PacketAccount::SIZE)]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn initialize_packet_account(
    _ctx: Context<InitializePacketAccount>,
    _seed: Vec<u8>
) -> Result<()> {
    Ok(())
}

#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct UpdatePacketAccount<'info> {
    #[account(
        mut,
        seeds=[&seed], 
        bump, 
    )]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account()]
    pub signer: Signer<'info>,
}

pub(crate) fn update_packet_account(
    ctx: Context<UpdatePacketAccount>,
    _seed: Vec<u8>,
    packet: Vec<u8>,
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account.load_mut()?;
    packet_account.set_creator(ctx.accounts.signer.key());
    packet_account.update_packet(packet);
    Ok(())
}


#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct DeletePacketAccount<'info> {
    #[account(mut, seeds=[&seed], bump)]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account()]
    pub signer: Signer<'info>,
}

pub(crate) fn delete_packet_account(
    ctx: Context<DeletePacketAccount>,
    _seed: Vec<u8>,
) -> Result<()> {
    let signer  = &ctx.accounts.signer;
    if ctx.accounts.packet_account.load()?.get_creator() != signer.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    ctx.accounts.packet_account.close(signer.to_account_info())
}


#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct DeleteIRelayMessageExecution<'info> {
    #[account(mut, seeds=[&seed], bump, constraint = i_relay_message_execution.creator == signer.key(), close = signer)]
    pub i_relay_message_execution: Account<'info, IRelayMessageExecution>,
    #[account()]
    pub signer: Signer<'info>,
}
