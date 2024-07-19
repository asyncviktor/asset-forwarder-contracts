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
    /// CHECK: CCTP Program Will Validate This Account
    pub sender_authority_pda: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    #[account(mut)]
    pub burn_token_account: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    #[account(mut)]
    pub message_transmitter: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub token_messenger: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub remote_token_messenger: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub token_minter: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    #[account(mut)]
    pub local_token: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    #[account(mut)]
    pub burn_token_mint: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    #[account(mut)]
    pub message_sent_event_data: Signer<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub message_transmitter_program: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub token_messenger_minter_program: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub token_program: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub system_program: Program<'info, System>,
    /// CHECK: CCTP Program Will Validate This Account
    pub event_authority: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub program: UncheckedAccount<'info>,
}
