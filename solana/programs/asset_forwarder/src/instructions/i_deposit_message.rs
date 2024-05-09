use crate::{
    AssetForwarderAccount, Balance, DepositData, FundsDepositedWithMessage, PacketAccount,
    _is_in_limit, _is_native, _transfer_native_from, _transfer_token_from, ASSET_FORWARDER, VAULT,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[event_cpi]
#[derive(Accounts)]
#[instruction(packet_seed: Vec<u8>)]
pub struct IDepositMessage<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.asset_forwarder_bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(
        mut,
        // associated_token::mint = mint,
        // associated_token::authority = depositor,
        // token::token_program = token_program
    )]
    pub depositor_associate_token: Option<InterfaceAccount<'info, TokenAccount>>,
    /// CHECK: will have to move it to sysyem account, authority key
    #[account(mut, seeds= [VAULT], bump = asset_forwarder_account.vault_bump)]
    pub vault: Account<'info, Balance>,
    #[account(
        mut,
        // associated_token::mint = mint,
        // associated_token::authority = vault,
        // token::token_program = token_program
    )]
    pub vault_associate_token: Option<InterfaceAccount<'info, TokenAccount>>,
    #[account(mut, seeds = [&packet_seed], bump)]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    pub system_program: Program<'info, System>,
}

pub fn handle(
    ctx: Context<IDepositMessage>,
    _packet_seed: Vec<u8>,
    deposit_data: DepositData,
    dst_token: Vec<u8>,
    recipient: Vec<u8>,
) -> Result<u128> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    _is_in_limit(deposit_data.amount)?;
    if _is_native(deposit_data.src_token) {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.vault.to_account_info(),
            deposit_data.amount,
            false,
        )?;
    } else {
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let vault_associate_token = ctx.accounts.vault_associate_token.clone().unwrap();
        let depositor_associate_token = ctx.accounts.depositor_associate_token.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        _transfer_token_from(
            token_program.to_account_info(),
            depositor_associate_token.to_account_info(),
            vault_associate_token.to_account_info(),
            ctx.accounts.vault.to_account_info(),
            mint.to_account_info(),
            af_account.vault_bump,
            deposit_data.amount,
            deposit_data.decimals.unwrap(),
        )?;
    }
    af_account.deposit_nonce = af_account.deposit_nonce + 1;
    emit_cpi!(FundsDepositedWithMessage {
        partner_id: deposit_data.partner_id,
        amount: deposit_data.amount,
        dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
        dest_amount: deposit_data.dest_amount,
        deposit_id: af_account.deposit_nonce,
        src_token: deposit_data.src_token,
        recipient,
        depositor: deposit_data.refund_recipient,
        dest_token: dst_token,
        packet: ctx.accounts.packet_account.key()
    });
    Ok(af_account.deposit_nonce)
}
