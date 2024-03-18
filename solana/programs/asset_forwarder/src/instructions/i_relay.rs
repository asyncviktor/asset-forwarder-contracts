use crate::{GatewayAccount, SetDappMetadataEvent, _transfer_from};
use anchor_lang::prelude::*;

#[derive(Accounts)]
pub struct SetDappMetadata<'info> {
    #[account(mut)]
    pub gateway_account: Account<'info, GatewayAccount>,
    /// CHECK: dapp account can be have any data
    #[account()]
    pub dapp_account: UncheckedAccount<'info>,
    #[account(mut)]
    pub fee_payer_account: Signer<'info>,
    pub system_program: Program<'info, System>,
}

/// Set Fee Payer Dapp
pub fn handle(ctx: Context<SetDappMetadata>, fee_payer_address: String) -> Result<()> {
    let gateway_account = &mut ctx.accounts.gateway_account;
    let system_program = &mut ctx.accounts.system_program;
    let fee_payer_acc = &mut ctx.accounts.fee_payer_account;

    let fee_amount = gateway_account.i_send_default_fee;
    if fee_amount > 0 {
        // _transfer_from(
        //     system_program.to_account_info(),
        //     fee_payer_acc,
        //     gateway_account.to_account_info(),
        //     fee_amount,
        // )?;
    }
    gateway_account.event_nonce += 1;
    emit!(SetDappMetadataEvent {
        event_nonce: gateway_account.event_nonce,
        dapp_address: ctx.accounts.dapp_account.key(),
        chain_id: gateway_account.chain_id.clone(),
        fee_payer_address
    });
    Ok(())
}
