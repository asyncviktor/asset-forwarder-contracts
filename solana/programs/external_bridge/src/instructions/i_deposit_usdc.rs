use crate::{
    DstDetails, ExternalBridgeAccount, FundsDepositedUSDC, _transfer_native_from, EXTERNAL_BRIDGE,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};
use usdc_messenger::DepositForBurnParams;

#[event_cpi]
#[derive(Accounts)]
#[instruction(partner_id: u64, dst_chain_id_bytes: Pubkey)]
pub struct IDepositUSDC<'info> {
    #[account(mut, seeds = [EXTERNAL_BRIDGE], bump = external_bridge_account.self_bump)]
    pub external_bridge_account: Box<Account<'info, ExternalBridgeAccount>>,
    #[account(seeds=[dst_chain_id_bytes.as_ref()], bump = dst_details.self_bump)]
    pub dst_details: Box<Account<'info, DstDetails>>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(
        init_if_needed,
        associated_token::mint = mint,
        associated_token::authority = depositor,
        payer = depositor,
    )]
    pub depositor_ata: Box<InterfaceAccount<'info, TokenAccount>>,
    #[account(
        mut,
        constraint = external_bridge_account.usdc_token == mint.key()
    )]
    pub mint: Box<InterfaceAccount<'info, Mint>>,
    #[account(mut)]
    pub cctp_message_sent_event_data: Signer<'info>,

    /// CHECK: CCTP Program Will Validate This Account
    #[account(mut)]
    pub cctp_local_token: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    #[account(mut)]
    pub cctp_message_transmitter: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub cctp_token_messenger: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub cctp_remote_token_messenger: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub cctp_token_minter: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub cctp_sender_authority_pda: UncheckedAccount<'info>,
    /// CHECK: CCTP Program Will Validate This Account
    pub cctp_event_authority: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type,  cctp prgram will do check
    pub cctp_message_transmitter_program: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type,  cctp prgram will do check
    pub cctp_token_messenger_minter_program: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type, cctp prgram will do check
    #[account(
        constraint = external_bridge_account.cctp_program == cctp_program.key()
    )]
    pub cctp_program: UncheckedAccount<'info>,

    pub token_program: Interface<'info, TokenInterface>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn handle(
    ctx: Context<IDepositUSDC>,
    partner_id: u64,
    dst_chain_id_bytes: Pubkey,
    mint_recipient: Pubkey,
    amount: u64,
) -> Result<u64> {
    _transfer_native_from(
        ctx.accounts.system_program.to_account_info(),
        ctx.accounts.depositor.to_account_info(),
        ctx.accounts.external_bridge_account.to_account_info(),
        ctx.accounts.dst_details.forwarding_fee, // include custom fee
        false,
    )?;

    let deposit_for_burn_ctx = CpiContext::new(
        ctx.accounts.cctp_program.to_account_info(),
        usdc_messenger::cpi::accounts::DepositForBurn {
            owner: ctx.accounts.depositor.to_account_info(), // owner of usdc token, here authority as pulled fund from depositor
            event_rent_payer: ctx.accounts.depositor.to_account_info(), // event rent payer payer will also be authority
            sender_authority_pda: ctx.accounts.cctp_sender_authority_pda.to_account_info(),
            burn_token_account: ctx.accounts.depositor_ata.to_account_info(), // token account of authority account
            message_transmitter: ctx.accounts.cctp_message_transmitter.to_account_info(),
            token_messenger: ctx.accounts.cctp_token_messenger.to_account_info(),
            remote_token_messenger: ctx.accounts.cctp_remote_token_messenger.to_account_info(),
            token_minter: ctx.accounts.cctp_token_minter.to_account_info(),
            local_token: ctx.accounts.cctp_local_token.to_account_info(),
            burn_token_mint: ctx.accounts.mint.to_account_info(),
            message_sent_event_data: ctx.accounts.cctp_message_sent_event_data.to_account_info(),
            message_transmitter_program: ctx
                .accounts
                .cctp_message_transmitter_program
                .to_account_info(),
            token_messenger_minter_program: ctx
                .accounts
                .cctp_token_messenger_minter_program
                .to_account_info(),
            token_program: ctx.accounts.token_program.to_account_info(),
            system_program: ctx.accounts.system_program.to_account_info(),
            event_authority: ctx.accounts.cctp_event_authority.to_account_info(),
            program: ctx.accounts.cctp_program.to_account_info(),
        },
    );
    let usdc_nonce = usdc_messenger::cpi::deposit_for_burn(
        deposit_for_burn_ctx,
        DepositForBurnParams {
            amount,
            destination_domain: ctx.accounts.dst_details.domain,
            mint_recipient,
        },
    )?
    .get();
    emit_cpi!(FundsDepositedUSDC {
        partner_id,
        amount,
        recipient: mint_recipient,
        usdc_nonce,
        dst_chain_id_bytes
    });
    Ok(usdc_nonce)
}
