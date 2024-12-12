use crate::{
    AssetForwarderError, EmptyAccount, IRelayMessageExecution, PacketAccount,  ACCOUNT_MANAGER, I_RELAY_EXECUTION_SEED_PREFIX, PACKET_SEED_PREFIX
};
use anchor_lang::prelude::*;

#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct InitializePacketAccount<'info> {
    ///CHECK: don't load complete data
    #[account(
        mut, 
        seeds=[
            PACKET_SEED_PREFIX,
            &seed
        ], 
        bump, 
    )]
    pub packet_account: UncheckedAccount<'info>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn initialize_packet_account(
    ctx: Context<InitializePacketAccount>,
    seed: Vec<u8>,
    packet: Option<Vec<u8>>,
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account;
    let mut packet_data = PacketAccount {
        data: &mut packet_account.to_account_info()
    };
    packet_data.init(
        ctx.bumps.packet_account,
        &seed,
        ctx.accounts.signer.to_account_info(),
        ctx.accounts.system_program.to_account_info()
    )?;
    packet_data.set_creator(ctx.accounts.signer.key())?;
    if packet.is_some() {
        packet_data.append_packet(
            packet.unwrap(),
            ctx.accounts.signer.to_account_info(),
            ctx.accounts.system_program.to_account_info(),
        )?;
    }
    Ok(())
}

#[derive(Accounts)]
#[instruction(seed: Vec<u8>)]
pub struct UpdatePacketAccount<'info> {
    ///CHECK: don't load complete data
    #[account(
        mut,
        seeds=[
            PACKET_SEED_PREFIX,
            &seed
        ], 
        bump, 
    )]
    pub packet_account: UncheckedAccount<'info>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn append_packet_account(
    ctx: Context<UpdatePacketAccount>,
    _seed: Vec<u8>,
    packet: Vec<u8>,
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account;
    let mut packet_data = PacketAccount {
        data: &mut packet_account.to_account_info()
    };
    if packet_data.get_creator()? != ctx.accounts.signer.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    if packet_data.is_block()? {
        return Err(AssetForwarderError::NotWritable.into());
    }
    packet_data.append_packet(
        packet,
        ctx.accounts.signer.to_account_info(),
        ctx.accounts.system_program.to_account_info(),
    )?;
    Ok(())
}

pub(crate) fn update_packet_account(
    ctx: Context<UpdatePacketAccount>,
    _seed: Vec<u8>,
    slice: Vec<u8>,
    from: u64,
    to: u64,
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account;
    let mut packet_data = PacketAccount {
        data: &mut packet_account.to_account_info()
    };
    if packet_data.get_creator()? != ctx.accounts.signer.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    if packet_data.is_block()? {
        return Err(AssetForwarderError::NotWritable.into());
    }
    packet_data.update_packet(
        slice,
        from,
        to,
        ctx.accounts.signer.to_account_info(),
        ctx.accounts.system_program.to_account_info(),
    )?;
    Ok(())
}

pub(crate) fn update_packet_creator(
    ctx: Context<UpdatePacketAccount>,
    _seed: Vec<u8>,
    new_owner: Pubkey,
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account;
    let mut packet_data = PacketAccount {
        data: &mut packet_account.to_account_info()
    };
    if packet_data.get_creator()? != ctx.accounts.signer.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    packet_data.set_creator(new_owner.key())?;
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
    ///CHECK: don't load complete data
    #[account(
        mut, 
        seeds=[PACKET_SEED_PREFIX, &seed], 
        bump,
    )]
    pub packet_account: UncheckedAccount<'info>,
    #[account(mut)]
    pub creator: SystemAccount<'info>,
    #[account(mut)]
    pub signer: Signer<'info>,
}

pub(crate) fn delete_packet_account(
    ctx: Context<DeletePacketAccount>,
    _seed: Vec<u8>,
) -> Result<()> {
    let packet_account = &mut ctx.accounts.packet_account;
    let mut packet_data = PacketAccount {
        data: &mut packet_account.to_account_info()
    };
    if ctx.accounts.creator.key() != packet_data.get_creator()? {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    if packet_data.block_type()? == 1  {
        if ctx.accounts.account_manager.is_none() {
            return Err(AssetForwarderError::OnlyAccountManager.into());
        }
        packet_data.close(ctx.accounts.creator.to_account_info())?;
       return Ok(());
    }
    if ctx.accounts.creator.key() != ctx.accounts.signer.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    packet_data.close(ctx.accounts.creator.to_account_info())?;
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