use anchor_lang::prelude::*;

declare_id!("CCTPiPYPc6AsJuwueEnWgSgucamXDZwBd53dQ11YiKX3");

#[program]
pub mod usdc_messenger {
    use super::*;

    pub fn deposit_for_burn(
        _ctx: Context<DepositForBurn>,
        _deposit_for_burn_params: DepositForBurnParams,
    ) -> Result<u64> {
        Ok(0)
    }
}

#[derive(AnchorSerialize, AnchorDeserialize)]
pub struct DepositForBurnParams {
    pub amount: u64,
    pub destination_domain: u32,
    pub mint_recipient: Pubkey,
}

#[derive(Accounts)]
pub struct DepositForBurn<'info> {
    pub owner: Signer<'info>,
    #[account(mut)]
    pub event_rent_payer: Signer<'info>,

    /// CHECK: Na
    pub sender_authority_pda: UncheckedAccount<'info>,

    /// CHECK: Na
    #[account(mut)]
    pub burn_token_account: UncheckedAccount<'info>,

    /// CHECK: Na
    #[account(mut)]
    pub message_transmitter: UncheckedAccount<'info>,

    /// CHECK: Na
    pub token_messenger: UncheckedAccount<'info>,

    /// CHECK: Na
    pub remote_token_messenger: UncheckedAccount<'info>,

    /// CHECK: Na
    pub token_minter: UncheckedAccount<'info>,

    /// CHECK: Na
    #[account(mut)]
    pub local_token: UncheckedAccount<'info>,

    /// CHECK: Na
    #[account(mut)]
    pub burn_token_mint: UncheckedAccount<'info>,

    /// CHECK: Na
    #[account(mut)]
    pub message_sent_event_data: Signer<'info>,

    /// CHECK: Na
    pub message_transmitter_program: UncheckedAccount<'info>,

    /// CHECK: Na
    pub token_messenger_minter_program: UncheckedAccount<'info>,

    /// CHECK: Na
    pub token_program: UncheckedAccount<'info>,

    /// CHECK: Na
    pub system_program: Program<'info, System>,

    /// CHECK: Na
    pub event_authority: UncheckedAccount<'info>,

    /// CHECK: Na
    pub program: UncheckedAccount<'info>,
}

#[account]
pub struct LocalToken {
    pub custody: Pubkey,
    pub mint: Pubkey,
    pub burn_limit_per_message: u64,
    pub messages_sent: u64,
    pub messages_received: u64,
    pub amount_sent: u128,
    pub amount_received: u128,
    pub bump: u8,
    pub custody_bump: u8,
}

#[account]
pub struct TokenMessenger {
    pub owner: Pubkey,
    pub pending_owner: Pubkey,
    pub local_message_transmitter: Pubkey,
    pub message_body_version: u32,
    pub authority_bump: u8,
}

#[account]
pub struct RemoteTokenMessenger {
    pub domain: u32,
    pub token_messenger: Pubkey,
}

#[account]
pub struct TokenMinter {
    pub token_controller: Pubkey,
    pub pauser: Pubkey,
    pub paused: bool,
    pub bump: u8,
}
