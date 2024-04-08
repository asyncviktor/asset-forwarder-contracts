use crate::{
    ExternalBridgeAccount, Balance, DstDetails, FundsDepositedUSDC,
    _transfer_native_from, _transfer_token_from, EXTERNAL_BRIDGE, AUTHORITY,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};
use usdc_messenger::{
    DepositForBurnParams, LocalToken, RemoteTokenMessenger, TokenMessenger, TokenMinter,
};
use usdc_transmitter::MessageTransmitter;

#[derive(Accounts)]
#[instruction(partner_id: u64,dst_chain_id_bytes: Pubkey)]
pub struct IDepositUSDC<'info> {
    #[account(mut,seeds=[EXTERNAL_BRIDGE], bump)]
    pub external_bridge_account: Box<Account<'info, ExternalBridgeAccount>>,

    #[account(seeds=[dst_chain_id_bytes.as_ref()],bump)]
    pub dst_details: Box<Account<'info, DstDetails>>,

    #[account(mut)]
    pub depositor: Signer<'info>,

    #[account(mut)]
    pub from: Box<InterfaceAccount<'info, TokenAccount>>,
    /// CHECK: will have to move it to sysyem account, authority key
    #[account(mut,seeds=[AUTHORITY],bump)]
    pub to: Box<Account<'info, Balance>>,
    #[account(
        init_if_needed,
        associated_token::mint = mint,
        associated_token::authority = to,
        payer = depositor,
        constraint = external_bridge_account.authority == to.key()
    )]
    pub to_ata: Box<InterfaceAccount<'info, TokenAccount>>,
    #[account(
        mut,
        constraint = external_bridge_account.usdc_token == mint.key()
    )]
    pub mint: Box<InterfaceAccount<'info, Mint>>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub token_program: Interface<'info, TokenInterface>,

    #[account(mut)]
    pub cctp_local_token: Box<Account<'info, LocalToken>>,
    #[account(mut)]
    pub cctp_message_transmitter: Box<Account<'info, MessageTransmitter>>,
    pub cctp_token_messenger: Box<Account<'info, TokenMessenger>>,
    pub cctp_remote_token_messenger: Box<Account<'info, RemoteTokenMessenger>>,
    pub cctp_token_minter: Box<Account<'info, TokenMinter>>,

    /// CHECK: Na
    pub cctp_sender_authority_pda: UncheckedAccount<'info>,
    /// CHECK: Na
    pub cctp_event_authority: UncheckedAccount<'info>,

    #[account(mut)]
    pub cctp_message_sent_event_data: Signer<'info>,

    /// CHECK:  program but don't no program type, cctp prgram will do check
    #[account(
        constraint = external_bridge_account.cctp_program == ccctp_prgram.key()
    )]
    pub ccctp_prgram: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type,  cctp prgram will do check
    pub cctp_message_transmitter_program: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type,  cctp prgram will do check
    pub cctp_token_messenger_minter_program: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type,  cctp prgram will do check
    pub cctp_program: UncheckedAccount<'info>,
    pub system_program: Program<'info, System>,
}

pub fn handle(
    ctx: Context<IDepositUSDC>,
    partner_id: u64,
    dst_chain_id_bytes: Pubkey,
    mint_recipient: Pubkey,
    amount: u64,
) -> Result<u64> {
    _transfer_native_from(
        ctx.accounts.system_program.to_account_info(),
        ctx.accounts.depositor.to_account_info(),
        ctx.accounts.to.to_account_info(),
        ctx.accounts.dst_details.forwarding_fee, // include custom fee
        false,
    )?;

    _transfer_token_from(
        ctx.accounts.token_program.to_account_info(),
        ctx.accounts.from.to_account_info(),
        ctx.accounts.to_ata.to_account_info(),
        ctx.accounts.to.to_account_info(),
        ctx.accounts.mint.to_account_info(),
        ctx.bumps.to,
        amount,
        6,
    )?;

    let binding1 = [AUTHORITY, &[ctx.bumps.to]];
    let binding = [binding1.as_slice()];
    let signer_seeds = binding.as_slice();
    let deposit_for_burn_ctx = CpiContext::new_with_signer(
        ctx.accounts.ccctp_prgram.to_account_info(),
        usdc_messenger::cpi::accounts::DepositForBurn {
            owner: ctx.accounts.to.to_account_info(), // owner of usdc token, here authority as pulled fund from depositor
            event_rent_payer: ctx.accounts.depositor.to_account_info(), // event rent payer payer will also be authority
            sender_authority_pda: ctx.accounts.cctp_sender_authority_pda.to_account_info(),
            burn_token_account: ctx.accounts.to_ata.to_account_info(), // token account of authority account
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
        signer_seeds,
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
    emit!(FundsDepositedUSDC {
        partner_id,
        amount,
        recipient: mint_recipient,
        usdc_nonce,
        dst_chain_id_bytes
    });
    Ok(usdc_nonce)
}
