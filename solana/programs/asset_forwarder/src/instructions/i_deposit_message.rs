use crate::_internal::{_is_in_limit, _transfer_token_from};
use crate::{
    AssetForwarderAccount, AssetForwarderError, DepositData, FundsDepositedWithMessage,
    PacketAccount, ASSET_FORWARDER, PACKET_SEED_PREFIX,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[event_cpi]
#[derive(Accounts)]
#[instruction(packet_seed: Vec<u8>)]
pub struct IDepositMessage<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(
        mut, 
        token::token_program = token_program,
        constraint = depositor_associate_token.mint.key() == mint.key() @AssetForwarderError::MismatchOwnerOrMint,
        constraint = depositor_associate_token.owner.key() == depositor.key() @AssetForwarderError::MismatchOwnerOrMint,
    )]
    pub depositor_associate_token: InterfaceAccount<'info, TokenAccount>,
    #[account(
        init_if_needed, 
        associated_token::mint = mint,
        associated_token::authority = asset_forwarder_account,
        token::token_program = token_program,
        payer = depositor
    )]
    pub asset_forwarder_associate_token: InterfaceAccount<'info, TokenAccount>,
    ///CHECK: loading not required
    #[account(mut, seeds = [PACKET_SEED_PREFIX, &packet_seed], bump)]
    pub packet_account: UncheckedAccount<'info>,
    #[account(mut)]
    pub mint: InterfaceAccount<'info, Mint>,
    pub token_program: Interface<'info, TokenInterface>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn handle(
    ctx: Context<IDepositMessage>,
    _packet_seed: Vec<u8>,
    deposit_data: DepositData,
    dst_token: Vec<u8>,
    recipient: Vec<u8>,
) -> Result<u128> {
    _is_in_limit(deposit_data.amount)?;
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    let packet_account = &mut ctx.accounts.packet_account;
    let mut packet_data = PacketAccount {
        data: &mut packet_account.to_account_info()
    };
    if packet_data.get_creator()? != ctx.accounts.depositor.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    if packet_data.is_block()? {
        return Err(AssetForwarderError::AlreadyBlocked.into());
    }
    packet_data.block(1)?;

    let mut  src_token: [u8; 64] = [0;64];
    src_token[0..32].copy_from_slice(ctx.accounts.token_program.key.as_ref());
    src_token[32..64].copy_from_slice(ctx.accounts.mint.key().as_ref());

    _transfer_token_from(
        ctx.accounts.token_program.to_account_info(),
        ctx.accounts.depositor_associate_token.to_account_info(),
        ctx.accounts.asset_forwarder_associate_token.to_account_info(),
        ctx.accounts.depositor.to_account_info(),
        ctx.accounts.mint.to_account_info(),
        deposit_data.amount,
        ctx.accounts.mint.decimals,
        &[],
    )?;

    af_account.deposit_nonce = af_account.deposit_nonce + 1;
    emit_cpi!(FundsDepositedWithMessage {
        partner_id: deposit_data.partner_id,
        amount: deposit_data.amount,
        dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
        dest_amount: deposit_data.dest_amount,
        deposit_id: af_account.deposit_nonce,
        src_token,
        recipient,
        depositor: deposit_data.refund_recipient,
        dest_token: dst_token,
        packet: packet_account.key()
    });
    Ok(af_account.deposit_nonce)
}
