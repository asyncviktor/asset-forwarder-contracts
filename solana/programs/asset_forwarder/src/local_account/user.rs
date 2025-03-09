use anchor_lang::prelude::*;
use crate::{constants::{DISCRIMINATOR_SIZE, USER_ACCOUNT}, _internal::_transfer_native_from, state::UserAccount};

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
/// Create User Account
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

#[derive(Accounts)]
pub struct CreateUserAccount<'info> {
    #[account(mut)]
    pub user: Signer<'info>,
    #[account(
        init, 
        payer=user, 
        seeds=[
            USER_ACCOUNT, 
            &user.key.as_ref()
        ], 
        bump, 
        space= DISCRIMINATOR_SIZE + UserAccount::INIT_SPACE
    )]
    pub user_account: Account<'info, UserAccount>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn create_user_account(
    ctx: Context<CreateUserAccount>
) -> Result<()> {
    let user_account = &mut ctx.accounts.user_account;
    user_account.bump = ctx.bumps.user_account;
    Ok(())
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
/// Withdraw Lamports
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

#[derive(Accounts)]
pub struct WithdrawLamport<'info> {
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
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn withdraw_lamport(
    ctx: Context<WithdrawLamport>,
    amount: u64,
) -> Result<()>{
    _transfer_native_from(
        ctx.accounts.system_program.to_account_info(),
        ctx.accounts.user_account.to_account_info(),
        ctx.accounts.recipient.to_account_info(),
        amount,
        true,
    )
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
/// Close User Account
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

#[derive(Accounts)]
pub struct CloseUserAccount<'info> {
    #[account(mut)]
    pub user: Signer<'info>,
    #[account(
        mut, 
        seeds=[
            USER_ACCOUNT, 
            &user.key.as_ref()
        ], 
        bump = user_account.bump, 
        close=recipient
    )]
    pub user_account: Account<'info, UserAccount>,
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    pub system_program: Program<'info, System>,
}