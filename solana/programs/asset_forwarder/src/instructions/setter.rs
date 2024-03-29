use crate::constants::{RESOURCE_SETTER,ASSET_FORWARDER};
use crate::{AssetForwarderAccount, DstDetails, RoleAccount};
use anchor_lang::prelude::*;

#[derive(Accounts)]
pub struct Setter<'info> {
    #[account(mut,seeds=[ASSET_FORWARDER],bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,


    #[account(mut)]
    pub signer: Signer<'info>,

    // this will vaildate if signer have resource setter role or not
    #[account(
        seeds = [
            RESOURCE_SETTER,
            signer.key.to_bytes().as_ref()
        ],
        bump
    )]
    resource_setter_account: Account<'info, RoleAccount>,
}

pub fn set_gateway(ctx: Context<Setter>, gateway: Pubkey) -> Result<()> {
    ctx.accounts.asset_forwarder_account.gateway = gateway;
    Ok(())
}

#[derive(Accounts)]
#[instruction(dst_chain_id_bytes:Pubkey)]
pub struct SetDstDetails<'info> {
    #[account(mut)]
    pub signer: Signer<'info>,

    // this will vaildate if signer have resource setter role or not
    #[account(
        seeds = [
            RESOURCE_SETTER,
            signer.key.to_bytes().as_ref()
        ],
        bump
    )]
    resource_setter_account: Account<'info, RoleAccount>,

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
    _dst_chain_id_bytes: Pubkey,
    dst_domain: u32,
    forwarding_fee: u64,
) -> Result<()> {
    ctx.accounts.dst_details.forwarding_fee = forwarding_fee;
    ctx.accounts.dst_details.domain = dst_domain;
    Ok(())
}

#[derive(Accounts)]
#[instruction(dst_chain_id_bytes:Pubkey)]
pub struct UnsetDstDetails<'info> {
    #[account(mut)]
    pub signer: Signer<'info>,

    // this will vaildate if signer have resource setter role or not
    #[account(
        seeds = [
            RESOURCE_SETTER,
            signer.key.to_bytes().as_ref()
        ],
        bump 
    )]
    resource_setter_account: Account<'info, RoleAccount>,

    #[account(
        mut,
        seeds = [dst_chain_id_bytes.as_ref()],
        bump,
        close = signer
    )]
    dst_details: Account<'info, DstDetails>,
}