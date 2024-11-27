use anchor_lang::prelude::*;
use crate::{constants::USER_ACCOUNT, state::UserAccount};
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};
use anchor_spl::token_2022::{transfer_checked, close_account};
use anchor_spl::token_interface::{TransferChecked, CloseAccount};

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
/// Create User Token Account
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

#[derive(Accounts)]
pub struct CreateUserTokenAccount<'info> {
    #[account(mut)]
    pub user: Signer<'info>,
    #[account(
        mut, 
        seeds=[
            USER_ACCOUNT, 
            &user.key.as_ref()
        ], 
        bump = user_account.bump, 
    )]
    pub user_account: Account<'info, UserAccount>,
    #[account(
        init, 
        associated_token::mint = mint,
        associated_token::authority = user_account,
        token::token_program = token_program,
        payer = user
    )]
    pub user_token_account: InterfaceAccount<'info, TokenAccount>,
    #[account(mut)]
    pub mint: InterfaceAccount<'info, Mint>,
    pub token_program: Interface<'info, TokenInterface>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub system_program: Program<'info, System>,
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
/// Withdraw Tokens
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

#[derive(Accounts)]
pub struct WithdrawSplToken<'info> {
    #[account(mut)]
    pub user: Signer<'info>,
    #[account(
        mut, 
        seeds=[
            USER_ACCOUNT, 
            &user.key.as_ref()
        ], 
        bump = user_account.bump, 
    )]
    pub user_account: Account<'info, UserAccount>,
    #[account(
        mut, 
        token::token_program = token_program,
        constraint = user_token_account.mint.key() == mint.key(),
        constraint = user_token_account.owner.key() == user_account.key(),
    )]
    pub user_token_account: InterfaceAccount<'info, TokenAccount>,
    #[account(
        mut, 
        token::token_program = token_program,
    )]
    pub recipient_token_account: InterfaceAccount<'info, TokenAccount>,
    #[account(mut)]
    pub mint: InterfaceAccount<'info, Mint>,
    pub token_program: Interface<'info, TokenInterface>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn withdraw_spl_token(
    ctx: Context<WithdrawSplToken>,
    amount: u64
) -> Result<()> {
    let mint =&mut ctx.accounts.mint;
    let signer_seeds: &[&[&[u8]]] = &[&[USER_ACCOUNT, &ctx.accounts.user.key.as_ref(), &[ctx.accounts.user_account.bump]]];
    let ctx = CpiContext::new_with_signer(
        ctx.accounts.token_program.to_account_info(),
        TransferChecked {
            from: ctx.accounts.user_token_account.to_account_info(),
            to: ctx.accounts.recipient_token_account.to_account_info(),
            authority: ctx.accounts.user_account.to_account_info(),
            mint: mint.to_account_info(),
        },
        signer_seeds,
    );
    transfer_checked(ctx, amount, mint.decimals)
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
/// Close User Token Account
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

#[derive(Accounts)]
pub struct CloseUserTokenAccount<'info> {
    #[account(mut)]
    pub user: Signer<'info>,
    #[account(
        mut, 
        seeds=[
            USER_ACCOUNT, 
            &user.key.as_ref()
        ], 
        bump = user_account.bump, 
    )]
    pub user_account: Account<'info, UserAccount>,
    #[account(
        mut, 
        token::token_program = token_program,
        constraint = user_token_account.mint.key() == mint.key(),
        constraint = user_token_account.owner.key() == user_account.key(),
    )]
    pub user_token_account: InterfaceAccount<'info, TokenAccount>,
    #[account(
        mut, 
        token::token_program = token_program,
    )]
    pub recipient_token_account: InterfaceAccount<'info, TokenAccount>,
    #[account(mut)]
    pub mint: InterfaceAccount<'info, Mint>,
    pub token_program: Interface<'info, TokenInterface>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn close_user_token_account(
    ctx: Context<CloseUserTokenAccount>,
) -> Result<()> {
    let mint =&mut ctx.accounts.mint;
    let user_token_account =&mut ctx.accounts.user_token_account;
    let recipient_token_account =&mut ctx.accounts.recipient_token_account;
    let user_account =&mut ctx.accounts.user_account;
    let token_program = &ctx.accounts.token_program;

    let signer_seeds: &[&[&[u8]]] = &[&[USER_ACCOUNT, &ctx.accounts.user.key.as_ref(), &[user_account.bump]]];
    if user_token_account.amount > 0 {
        let ctx = CpiContext::new_with_signer(
            token_program.to_account_info(),
            TransferChecked {
                from: user_token_account.to_account_info(),
                to: recipient_token_account.to_account_info(),
                authority: user_account.to_account_info(),
                mint: mint.to_account_info(),
            },
            signer_seeds,
        );
        transfer_checked(ctx, user_token_account.amount, mint.decimals)?;
    }
    let ctx = CpiContext::new_with_signer(
        token_program.to_account_info(),
        CloseAccount {
            account: user_token_account.to_account_info(),
            destination: recipient_token_account.to_account_info(),
            authority: user_account.to_account_info(),
        },
        signer_seeds,
    );
    close_account(ctx)
}
