use crate::constants::{ADMIN, PAUSER, RESOURCE_SETTER};
use crate::state::EmptyAccount;
use crate::AssetForwarderError;
use anchor_lang::prelude::*;

#[derive(Accounts)]
#[instruction(role:String, grantee_pub_key: Pubkey)]
pub struct GrantRole<'info> {
    // Role Based Account
    #[account(
        seeds = [
            ADMIN,
            signer.key.to_bytes().as_ref()
        ],
        bump
    )]
    pub admin_pda_account: Account<'info, EmptyAccount>,
    // If Already Exist Then It Will Through Error While Initializing
    #[account(
        init,
        payer = signer,
        space= EmptyAccount::SIZE,
        seeds = [
            role.as_bytes(),
            grantee_pub_key.to_bytes().as_ref()
        ],
        bump,
        constraint = role.as_bytes() == ADMIN || role.as_bytes() == RESOURCE_SETTER || role.as_bytes() == PAUSER @ AssetForwarderError::WrongRole
    )]
    pub grantee_role_account: Account<'info, EmptyAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
#[instruction(role:String,revokee_pub_key:Pubkey)]
pub struct RevokeRole<'info> {
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    #[account(mut)]
    pub signer: Signer<'info>,
    // Role Based Account
    #[account(
        seeds = [
            ADMIN,
            signer.key.to_bytes().as_ref()
        ],
        bump
    )]
    pub admin_pda_account: Account<'info, EmptyAccount>,
    // If Already Exist Then It Will Through Error While Initializing
    #[account(
        mut,
        seeds = [
            role.as_bytes(),
            revokee_pub_key.to_bytes().as_ref()
        ],
        bump,
        close = recipient,
        constraint = role.as_bytes() == ADMIN || role.as_bytes() == RESOURCE_SETTER || role.as_bytes() == PAUSER @ AssetForwarderError::WrongRole
    )]
    pub revokee_role_account: Account<'info, EmptyAccount>,
    pub system_program: Program<'info, System>,
}
