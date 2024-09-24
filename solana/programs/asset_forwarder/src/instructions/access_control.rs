use crate::constants::{ADMIN, PAUSER, RESOURCE_SETTER, ACCOUNT_MANAGER};
use crate::state::EmptyAccount;
use crate::{ AssetForwarderError, DEFAULT_ROLE_ADMIN};
use anchor_lang::prelude::*;

#[derive(Accounts)]
#[instruction(role: String, grantee_pub_key: Pubkey)]
pub struct GrantRole<'info> {
    #[account(mut)]
    pub signer: Signer<'info>,
    // Only Role Admin Account Can Grant Role
    #[account(
        seeds = [
            role.as_bytes(),
            ADMIN,
            signer.key.as_ref()
        ],
        bump
    )]
    pub role_admin_acc: Account<'info, EmptyAccount>,
    // If Already Exist Then It Will Through Error While Initializing
    #[account(
        init,
        payer = signer,
        space= 8 + EmptyAccount::INIT_SPACE,
        seeds = [
            role.as_bytes(),
            grantee_pub_key.as_ref()
        ],
        bump,
    )]
    pub grantee_role_account: Account<'info, EmptyAccount>,
    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
#[instruction(role: String, revokee_pub_key: Pubkey)]
pub struct RevokeRole<'info> {
    #[account(mut)]
    pub signer: Signer<'info>,
    // Only Role Admin Account Can Revoke Role
    #[account(
        seeds = [
            role.as_bytes(),
            ADMIN,
            signer.key.as_ref()
        ],
        bump
    )]
    pub role_admin_acc: Account<'info, EmptyAccount>,
    // If Already Exist Then It Will Throw Error While Initializing
    #[account(
        mut,
        seeds = [
            role.as_bytes(),
            revokee_pub_key.as_ref()
        ],
        bump,
        close = signer,
    )]
    pub revokee_role_account: Account<'info, EmptyAccount>,
    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
#[instruction(role: String, grantee_pub_key: Pubkey)]
pub struct GrantAdminRole<'info> {
    #[account(mut)]
    pub signer: Signer<'info>,
    // Only DEFAULT_ADMIN_ROLE Can Grant Role Admin Role
    #[account(
        seeds = [
            DEFAULT_ROLE_ADMIN,
            signer.key.as_ref()
        ],
        bump
    )]
    pub default_admin_role: Account<'info, EmptyAccount>,
    // If Already Exist Then It Will Through Error While Initializing
    #[account(
        init,
        payer = signer,
        space= 8 + EmptyAccount::INIT_SPACE,
        seeds = [
            role.as_bytes(),
            ADMIN,
            grantee_pub_key.as_ref()
        ],
        bump,
        constraint = role.as_bytes() == RESOURCE_SETTER || role.as_bytes() == PAUSER || role.as_bytes() == ACCOUNT_MANAGER @AssetForwarderError::WrongRole
    )]
    pub grantee_role_account: Account<'info, EmptyAccount>,
    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
#[instruction(role: String, revokee_pub_key: Pubkey)]
pub struct RevokeAdminRole<'info> {
    #[account(mut)]
    pub signer: Signer<'info>,
    // Only DEFAULT_ADMIN_ROLE Can Grant Role Admin Role
    #[account(
        seeds = [
            DEFAULT_ROLE_ADMIN,
            signer.key.as_ref()
        ],
        bump
    )]
    pub default_admin_role: Account<'info, EmptyAccount>,
    // If Already Exist Then It Will Throw Error While Initializing
    #[account(
        mut,
        seeds = [
            role.as_bytes(),
            ADMIN,
            revokee_pub_key.as_ref()
        ],
        bump,
        close = signer,
    )]
    pub revokee_role_account: Account<'info, EmptyAccount>,
    pub system_program: Program<'info, System>,
}

//  It's Still Possible For Deafult Admin Owner To Renounce Ownership (transfering to system account) [Not Adding Constrain (keeping it as feature)]
#[derive(Accounts)]
#[instruction(grantee_pub_key: Pubkey)]
pub struct TransferDefaultAdminRole<'info> {
    #[account(mut)]
    pub signer: Signer<'info>,
    // Transfer To New Grantee
    #[account(
        init,
        payer = signer,
        seeds = [
            DEFAULT_ROLE_ADMIN,
            grantee_pub_key.as_ref()
        ],
        space= 8 + EmptyAccount::INIT_SPACE,
        bump,
        constraint = signer.key() != grantee_pub_key 
    )]
    pub new_admin_role: Account<'info, EmptyAccount>,
    // Delete Previous Default Admin
    #[account(
        mut,
        seeds = [
            DEFAULT_ROLE_ADMIN,
            signer.key.as_ref()
        ],
        bump,
        close = signer
    )]
    pub prev_admin_role: Account<'info, EmptyAccount>,
    pub system_program: Program<'info, System>,
}
