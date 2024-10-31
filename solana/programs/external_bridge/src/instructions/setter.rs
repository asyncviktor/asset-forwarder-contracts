use crate::constants::EXTERNAL_BRIDGE;
use crate::{
    DstDetails, DstDetailsUpdated, ExternalBridgeAccount, ExternalBridgeError, OwnerUpdated,
};
use anchor_lang::prelude::*;

#[event_cpi]
#[derive(Accounts)]
pub struct Setter<'info> {
    #[account(mut, seeds = [EXTERNAL_BRIDGE], bump = external_bridge_account.self_bump)]
    pub external_bridge_account: Account<'info, ExternalBridgeAccount>,
    #[account(
        mut,
        constraint = external_bridge_account.owner == signer.key() @ExternalBridgeError::OnlyOwner
    )]
    pub signer: Signer<'info>,
}

pub fn set_usdc_token(ctx: Context<Setter>, usdc_token: Pubkey) -> Result<()> {
    ctx.accounts.external_bridge_account.usdc_token = usdc_token;
    Ok(())
}

pub fn set_cctp_program(ctx: Context<Setter>, cctp_program: Pubkey) -> Result<()> {
    ctx.accounts.external_bridge_account.cctp_program = cctp_program;
    Ok(())
}

pub fn set_owner(ctx: Context<Setter>, new_owner: Pubkey) -> Result<()> {
    ctx.accounts.external_bridge_account.owner = new_owner;
    emit_cpi!(OwnerUpdated { new_owner });
    Ok(())
}

#[event_cpi]
#[derive(Accounts)]
#[instruction(dst_chain_id_bytes: Pubkey)]
pub struct SetDstDetails<'info> {
    #[account(mut, seeds = [EXTERNAL_BRIDGE], bump = external_bridge_account.self_bump)]
    pub external_bridge_account: Account<'info, ExternalBridgeAccount>,
    #[account(
        mut,
        constraint = external_bridge_account.owner == signer.key() @ExternalBridgeError::OnlyOwner
    )]
    pub signer: Signer<'info>,
    #[account(
        init_if_needed,
        payer = signer,
        space = DstDetails::SIZE,
        seeds = [dst_chain_id_bytes.as_ref()],
        bump,
    )]
    dst_details: Account<'info, DstDetails>,
    pub system_program: Program<'info, System>,
}

pub fn set_dst_details(
    ctx: Context<SetDstDetails>,
    dst_chain_id_bytes: Pubkey,
    dst_domain: u32,
    forwarding_fee: u64,
) -> Result<()> {
    ctx.accounts.dst_details.forwarding_fee = forwarding_fee;
    ctx.accounts.dst_details.domain = dst_domain;
    ctx.accounts.dst_details.self_bump = ctx.bumps.dst_details;
    emit_cpi!(DstDetailsUpdated {
        dst_chain_id_bytes,
        forwarding_fee
    });
    Ok(())
}

#[event_cpi]
#[derive(Accounts)]
#[instruction(dst_chain_id_bytes: Pubkey)]
pub struct UnsetDstDetails<'info> {
    #[account(mut, seeds = [EXTERNAL_BRIDGE], bump = external_bridge_account.self_bump)]
    pub external_bridge_account: Account<'info, ExternalBridgeAccount>,
    #[account(
        mut,
        constraint = external_bridge_account.owner == signer.key() @ExternalBridgeError::OnlyOwner
    )]
    pub signer: Signer<'info>,
    #[account(
        mut,
        seeds = [dst_chain_id_bytes.as_ref()],
        bump,
        close = signer
    )]
    dst_details: Account<'info, DstDetails>,
}
