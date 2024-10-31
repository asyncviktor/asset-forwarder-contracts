use crate::_internal::{_is_in_limit, _transfer_native_from};
use crate::{
    AssetForwarderAccount, AssetForwarderError, EmptyAccount, FundsPaid, RelayData,
    ASSET_FORWARDER, CLAIM_MSG_HASH_SEED_PREFIX, NATIVE_TOKEN,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_2022::transfer_checked;
use anchor_spl::token_interface::TransferChecked;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[event_cpi]
#[derive(Accounts)]
#[instruction(claim_msg_hash: [u8; 32])]
pub struct IRelay<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(init, seeds=[CLAIM_MSG_HASH_SEED_PREFIX, &claim_msg_hash.as_ref()], bump, payer = depositor, space = 8 + EmptyAccount::INIT_SPACE)]
    pub msg_hash_account: Box<Account<'info, EmptyAccount>>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    #[account(mut, token::token_program = token_program)]
    pub depositor_associate_token: Option<Box<InterfaceAccount<'info, TokenAccount>>>,
    #[account(
        init_if_needed, 
        associated_token::mint = mint,
        associated_token::authority = recipient,
        token::token_program = token_program,
        payer = depositor
    )]
    pub recipient_associate_token: Option<Box<InterfaceAccount<'info, TokenAccount>>>,
    #[account(mut)]
    pub mint: Option<Box<InterfaceAccount<'info, Mint>>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    pub system_program: Program<'info, System>,
}

/// Set Fee Payer Dapp
pub(crate) fn handle(
    ctx: Context<IRelay>,
    claim_msg_hash: [u8; 32],
    relay_data: RelayData,
    forwarder_evm_address: [u8; 20],
) -> Result<()> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    _is_in_limit(relay_data.amount)?;
    let mint = ctx.accounts.mint.clone();
    let dst_token = if mint.is_none() {
        NATIVE_TOKEN.into()
    } else {
        mint.clone().unwrap().key()
    };
    if claim_msg_hash
        != relay_data.get_msg_hash(ctx.program_id, ctx.accounts.recipient.key, &dst_token)?
    {
        return Err(AssetForwarderError::WrongPdaGenerated.into());
    }
    if mint.is_none() {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.recipient.to_account_info(),
            relay_data.amount,
            false,
        )?;
    } else {
        let token_program: Interface<TokenInterface> = ctx.accounts.token_program.clone().unwrap();
        let depositor_associate_token = ctx.accounts.depositor_associate_token.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        let recipient_associate_token = ctx.accounts.recipient_associate_token.clone().unwrap();
        if depositor_associate_token.mint != mint.key()
            || depositor_associate_token.owner != ctx.accounts.depositor.key()
        {
            return Err(AssetForwarderError::MismatchOwnerOrMint.into());
        }
        let ctx = CpiContext::new(
            token_program.to_account_info(),
            TransferChecked {
                from: depositor_associate_token.to_account_info(),
                to: recipient_associate_token.to_account_info(),
                authority: ctx.accounts.depositor.to_account_info(),
                mint: mint.to_account_info(),
            },
        );
        transfer_checked(ctx, relay_data.amount, relay_data.decimals.unwrap())?;
    }
    af_account.deposit_nonce = af_account.deposit_nonce + 1;
    emit_cpi!(FundsPaid {
        message_hash: claim_msg_hash,
        forwarder: ctx.accounts.depositor.key(),
        nonce: af_account.deposit_nonce,
        forwarder_evm_address
    });
    Ok(())
}
