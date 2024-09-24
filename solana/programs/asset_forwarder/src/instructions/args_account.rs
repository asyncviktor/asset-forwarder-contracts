
use crate::{AssetForwarderError, EmptyAccount, IRelayMessageExecution, PacketAccount, ACCOUNT_MANAGER, I_RELAY_EXECUTION_SEED_PREFIX, PACKET_SEED_PREFIX};
use anchor_lang::prelude::*;

#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct InitializePacketAccount<'info> {
    #[account(
        init, 
        payer=signer, 
        seeds=[
            PACKET_SEED_PREFIX,
            &seed
        ], 
        bump, 
        space=PacketAccount::SIZE
    )]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn initialize_packet_account(
    ctx: Context<InitializePacketAccount>,
    _seed: Vec<u8>,
    packet: Option<Vec<u8>>
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account.load_init()?;
    packet_account.set_creator(ctx.accounts.signer.key());
    if packet.is_some() {
        packet_account.append_packet(packet.unwrap());
    }
    Ok(())
}

#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct UpdatePacketAccount<'info> {
    #[account(
        mut,
        seeds=[
            PACKET_SEED_PREFIX,
            &seed
        ], 
        bump, 
    )]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account()]
    pub signer: Signer<'info>,
}

pub(crate) fn append_packet_account(
    ctx: Context<UpdatePacketAccount>,
    _seed: Vec<u8>,
    packet: Vec<u8>,
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account.load_mut()?;
    if packet_account.get_creator() != ctx.accounts.signer.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    if packet_account.is_block() {
        return Err(AssetForwarderError::NotWritable.into());
    } 
    packet_account.append_packet(packet);
    Ok(())
}

pub(crate) fn update_packet_account(
    ctx: Context<UpdatePacketAccount>,
    _seed: Vec<u8>,
    slice: Vec<u8>,
    from: u64,
    to: u64
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account.load_mut()?;
    if packet_account.get_creator() != ctx.accounts.signer.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    if packet_account.is_block() {
        return Err(AssetForwarderError::NotWritable.into());
    } 
    packet_account.update_packet(slice, from,to)?;
    Ok(())
}

pub(crate) fn update_packet_creator(
    ctx: Context<UpdatePacketAccount>,
    _seed: Vec<u8>,
    new_owner: Pubkey,
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account.load_mut()?;
    if packet_account.get_creator() != ctx.accounts.signer.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    packet_account.set_creator(new_owner.key());
    Ok(())
}

#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct DeletePacketAccount<'info> {
    #[account(
        seeds = [ACCOUNT_MANAGER, signer.key.as_ref()],
        bump
    )]
    pub account_manager: Option<Account<'info, EmptyAccount>>,
    #[account(
        mut, 
        seeds=[PACKET_SEED_PREFIX, &seed], 
        bump,
        close = creator
    )]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account(mut)]
    pub creator: SystemAccount<'info>,
    #[account(mut)]
    pub signer: Signer<'info>,
}

pub(crate) fn delete_packet_account(
    ctx: Context<DeletePacketAccount>,
    _seed: Vec<u8>,
) -> Result<()> {
    let packet_account = &ctx.accounts.packet_account.load()?;
    if packet_account.block_type() == 1  {
        if ctx.accounts.account_manager.is_none() {
            return Err(AssetForwarderError::OnlyAccountManager.into());
        }
       return Ok(());
    } 
    if ctx.accounts.creator.key() != packet_account.get_creator() {
        return Err(AssetForwarderError::OnlyCreator.into());
    } 
    Ok(())
}

#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct DeleteIRelayMessageExecution<'info> {
    #[account(
        mut, 
        seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &seed],
        bump, 
        constraint = i_relay_message_execution.load()?.creator == signer.key() @AssetForwarderError::OnlyCreator, 
        close = signer
    )]
    pub i_relay_message_execution: AccountLoader<'info, IRelayMessageExecution>,
    #[account(mut)]
    pub signer: Signer<'info>,
}