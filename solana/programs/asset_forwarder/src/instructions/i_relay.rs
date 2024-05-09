use crate::{
    AssetForwarderAccount, AssetForwarderError, FundsPaid, RelayData, _is_in_limit,
    _transfer_native_from, ASSET_FORWARDER, NATIVE_TOKEN,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_2022::transfer_checked;
use anchor_spl::token_interface::TransferChecked;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[event_cpi]
#[derive(Accounts)]
pub struct IRelay<'info> {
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
    #[account(mut)]
    ///CHECK: can be account of any type + can be system account
    pub recipient: UncheckedAccount<'info>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    pub system_program: Program<'info, System>,
}

/// Set Fee Payer Dapp
pub(crate) fn handle(ctx: Context<IRelay>, relay_data: RelayData) -> Result<()> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    _is_in_limit(relay_data.amount)?;
    let mint = ctx.accounts.mint.clone();
    let dst_token = if mint.is_none() {
        NATIVE_TOKEN.into()
    } else {
        mint.clone().unwrap().key()
    };
    let msg_hash: [u8; 32] = relay_data.get_msg_hash(
        ctx.program_id,
        &af_account.key(),
        ctx.accounts.recipient.key,
        &dst_token,
    )?;
    // try to create pda, if exist it means i relay already handled
    let (expected_pda, bump_seed) =
        Pubkey::find_program_address(&[msg_hash.as_slice()], &ctx.program_id);
    let res = Pubkey::create_program_address(&[msg_hash.as_slice(), &[bump_seed]], &ctx.program_id);
    if res.is_err() {
        return Err(AssetForwarderError::IRelayAlreadyHandled.into());
    }
    if res.unwrap() != expected_pda {
        return Err(AssetForwarderError::WrongPdaGenerated.into());
    }
    if mint.is_none() {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.recipient.to_account_info(),
            relay_data.amount,
            relay_data.is_recipient_pda,
        )?;
    } else {
        let token_program: Interface<TokenInterface> = ctx.accounts.token_program.clone().unwrap();
        let depositor_associate_token = ctx.accounts.depositor_associate_token.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        let ctx = CpiContext::new(
            token_program.to_account_info(),
            TransferChecked {
                from: depositor_associate_token.to_account_info(),
                to: ctx.accounts.recipient.to_account_info(),
                authority: ctx.accounts.depositor.to_account_info(),
                mint: mint.to_account_info(),
            },
        );
        transfer_checked(ctx, relay_data.amount, relay_data.decimals.unwrap())?;
    }
    af_account.deposit_nonce = af_account.deposit_nonce + 1;
    emit_cpi!(FundsPaid {
        message_hash: msg_hash,
        forwarder: ctx.accounts.depositor.key(),
        nonce: af_account.deposit_nonce,
        deposit_id: relay_data.deposit_id,
        src_chain_id: af_account.chain_id.clone(),
        dest_token: dst_token,
        dest_amount: relay_data.amount,
    });
    Ok(())
}
