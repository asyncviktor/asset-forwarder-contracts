use crate::constants::ADMIN;
use crate::state::RoleAccount;
use anchor_lang::prelude::*;

#[derive(Accounts)]
#[instruction(role:String,grantee_pub_key:Pubkey)]
pub struct GrantRole<'info> {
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
    pub admin_pda_account: Account<'info, RoleAccount>,

    // If Already Exist Then It Will Through Error While Initializing
    #[account(
        init,
        payer = signer,
        space=RoleAccount::SIZE,
        seeds = [
            role.as_bytes(),
            grantee_pub_key.to_bytes().as_ref()
        ],
        bump
    )]
    pub grantee_role_account: Account<'info, RoleAccount>,
    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
#[instruction(role:String,revokee_pub_key:Pubkey)]
pub struct RevokeRole<'info> {
    /// CHECK: Recipient Can Be Anyone
    #[account()]
    pub recipient: UncheckedAccount<'info>,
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
    pub admin_pda_account: Account<'info, RoleAccount>,
    // If Already Exist Then It Will Through Error While Initializing
    #[account(
        mut,
        seeds = [
            role.as_bytes(),
            revokee_pub_key.to_bytes().as_ref()
        ],
        bump,
        close = recipient
    )]
    pub revokee_role_account: Account<'info, RoleAccount>,
    pub system_program: Program<'info, System>,
}

pub fn grant_role(_ctx: Context<GrantRole>, _role: String, _grantee_pub_key: Pubkey) -> Result<()> {
    Ok(())
}

pub fn revoke_role(
    _ctx: Context<RevokeRole>,
    _role: String,
    _revokee_pub_key: Pubkey,
) -> Result<()> {
    Ok(())
}
