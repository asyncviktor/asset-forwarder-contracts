use crate::{
    AssetForwarderAccount, Balance, DepositData, FundsDepositedWithMessage, _is_in_limit,
    _is_native, _transfer_native_from, _transfer_token_from, ASSET_FORWARDER, AUTHORITY,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[derive(Accounts)]
pub struct IDepositMessage<'info> {
    #[account(mut,seeds=[ASSET_FORWARDER],bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,

    #[account(mut)]
    pub depositor: Signer<'info>,

    #[account(mut)]
    pub from_ata: Option<InterfaceAccount<'info, TokenAccount>>,
    /// CHECK: will have to move it to sysyem account, authority key
    #[account(mut,seeds=[AUTHORITY],bump)]
    pub to: Account<'info, Balance>,
    #[account(
        init_if_needed,
        associated_token::mint = mint,
        associated_token::authority = to,
        payer = depositor,
        constraint = asset_forwarder_account.authority == to.key()
    )]
    pub to_ata: Option<InterfaceAccount<'info, TokenAccount>>,

    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    pub system_program: Program<'info, System>,
}

pub fn handle(
    ctx: Context<IDepositMessage>,
    deposit_data: DepositData,
    dst_token: Vec<u8>,
    recipient: Vec<u8>,
    message: Vec<u8>,
) -> Result<u128> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    _is_in_limit(deposit_data.amount)?;

    if _is_native(deposit_data.src_token) {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.to.to_account_info(),
            deposit_data.amount,
            false,
        )?;
    } else {
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let to_ata = ctx.accounts.to_ata.clone().unwrap();
        let from_ata = ctx.accounts.from_ata.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        _transfer_token_from(
            token_program.to_account_info(),
            from_ata.to_account_info(),
            to_ata.to_account_info(),
            ctx.accounts.to.to_account_info(),
            mint.to_account_info(),
            ctx.bumps.to,
            deposit_data.amount,
            deposit_data.decimals.unwrap(),
        )?;
    }
    af_account.deposit_nonce = af_account.deposit_nonce + 1;
    emit!(FundsDepositedWithMessage {
        partner_id: deposit_data.partner_id,
        amount: deposit_data.amount,
        dest_chain_id_bytes: deposit_data.dest_chain_id_bytes,
        dest_amount: deposit_data.dest_amount,
        deposit_id: af_account.deposit_nonce,
        src_token: deposit_data.src_token,
        recipient,
        depositor: deposit_data.refund_recipient,
        dest_token: dst_token,
        message
    });
    Ok(af_account.deposit_nonce)
}
