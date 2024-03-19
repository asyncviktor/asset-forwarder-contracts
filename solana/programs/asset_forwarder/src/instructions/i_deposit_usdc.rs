use std::any::Any;

use crate::{
    AssetForwarderAccount, Balance, Bytes32, DepositData, FundsDepositedUSDC, MessageSentEventData,
    _is_in_limit, _transfer_native_from, _transfer_token_from, AUTHORITY, MESSAGE_SEND_EVENT_DATA,
};
use anchor_lang::prelude::*;
use anchor_lang::system_program::{transfer, Transfer};
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};
use anchor_spl::*;
use ethabi_solana::Bytes;
use usdc_messenger::cpi::deposit_for_burn;
use usdc_messenger::{
    DepositForBurnParams, LocalToken, RemoteTokenMessenger, TokenMessenger, TokenMinter,
};
use usdc_transmitter::MessageTransmitter;

#[derive(Accounts)]
pub struct IDepositUSDC<'info> {
    #[account(mut)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,

    #[account(mut)]
    pub depositor: Signer<'info>,

    #[account(mut)]
    pub from: InterfaceAccount<'info, TokenAccount>,
    /// CHECK: will have to move it to sysyem account, authority key
    #[account(mut,seeds=[AUTHORITY],bump)]
    pub to: Account<'info, Balance>,
    #[account(
        init_if_needed,
        associated_token::mint = mint,
        associated_token::authority = to,
        payer = depositor,
        constraint = asset_forwarder_account.authority == to.key()
    )]
    pub to_ata: InterfaceAccount<'info, TokenAccount>,
    #[account(mut)]
    pub mint: InterfaceAccount<'info, Mint>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub token_program: Interface<'info, TokenInterface>,

    #[account(mut)]
    pub local_token: Box<Account<'info, LocalToken>>,
    #[account(mut)]
    pub message_transmitter: Box<Account<'info, MessageTransmitter>>,
    pub token_messenger: Box<Account<'info, TokenMessenger>>,
    pub remote_token_messenger: Box<Account<'info, RemoteTokenMessenger>>,
    pub token_minter: Box<Account<'info, TokenMinter>>,

    /// CHECK: Na
    pub sender_authority_pda: UncheckedAccount<'info>,
    /// CHECK: Na
    pub event_authority: UncheckedAccount<'info>,

    #[account(init_if_needed,payer=depositor,seeds=[MESSAGE_SEND_EVENT_DATA],bump,space=MessageSentEventData::SIZE)]
    pub message_sent_event_data: Account<'info, MessageSentEventData>,

    /// CHECK:  program but don't no program type, cctp prgram will do check
    pub ccctp_prgram: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type,  cctp prgram will do check
    pub message_transmitter_program: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type,  cctp prgram will do check
    pub token_messenger_minter_program: UncheckedAccount<'info>,
    /// CHECK:  program but don't no program type,  cctp prgram will do check
    pub program: UncheckedAccount<'info>,

    pub system_program: Program<'info, System>,
}

pub fn handle(
    ctx: Context<IDepositUSDC>,
    partner_id: u64,
    dst_domain: u32,
    mint_recipient: Pubkey,
    amount: u64,
) -> Result<u64> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    _is_in_limit(amount)?;

    // _transfer_native_from(
    //     ctx.accounts.system_program.to_account_info(),
    //     ctx.accounts.depositor.to_account_info(),
    //     ctx.accounts.to.to_account_info(),
    //     fee, // include custom fee + sol to create event account
    // )?;

    //TODO: authority should pull fund from depositor for paying event rent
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

    // return Ok(0);
    let binding1 = [AUTHORITY, &[ctx.bumps.to]];
    let binding2 = [
        MESSAGE_SEND_EVENT_DATA,
        &[ctx.bumps.message_sent_event_data],
    ];
    let binding = [binding1.as_slice(), binding2.as_slice()];
    let signer_seeds = binding.as_slice();

    let deposit_for_burn_ctx = CpiContext::new_with_signer(
        ctx.accounts.ccctp_prgram.to_account_info(),
        usdc_messenger::cpi::accounts::DepositForBurn {
            owner: ctx.accounts.to.to_account_info(), // owner of usdc token, here authority as pulled fund from depositor
            event_rent_payer: ctx.accounts.to.to_account_info(), // event rent payer payer will also be authority
            sender_authority_pda: ctx.accounts.sender_authority_pda.to_account_info(),
            burn_token_account: ctx.accounts.to_ata.to_account_info(), // token account of authority account
            message_transmitter: ctx.accounts.message_transmitter.to_account_info(),
            token_messenger: ctx.accounts.token_messenger.to_account_info(),
            remote_token_messenger: ctx.accounts.remote_token_messenger.to_account_info(),
            token_minter: ctx.accounts.token_minter.to_account_info(),
            local_token: ctx.accounts.local_token.to_account_info(),
            burn_token_mint: ctx.accounts.mint.to_account_info(),
            message_sent_event_data: ctx.accounts.message_sent_event_data.to_account_info(),
            message_transmitter_program: ctx.accounts.message_transmitter_program.to_account_info(),
            token_messenger_minter_program: ctx
                .accounts
                .token_messenger_minter_program
                .to_account_info(),
            token_program: ctx.accounts.token_program.to_account_info(),
            system_program: ctx.accounts.system_program.to_account_info(),
            event_authority: ctx.accounts.event_authority.to_account_info(),
            program: ctx.accounts.program.to_account_info(),
        },
        signer_seeds,
    );

    let usdc_nonce = usdc_messenger::cpi::deposit_for_burn(
        deposit_for_burn_ctx,
        DepositForBurnParams {
            amount,
            destination_domain: dst_domain,
            mint_recipient,
        },
    )?
    .get();

    // emit!(FundsDepositedUSDC {
    //     partner_id,
    //     amount,
    //     recipient,
    //     usdc_nonce,
    //     dst_domain
    // });
    // Ok(usdc_nonce)

    Ok(0)
}
