use crate::{
    AssetForwarderAccount, AssetForwarderError, Balance, FundsPaidWithMessage, PacketAccount,
    RelayDataMessage, _is_in_limit, _transfer_native_from, ASSET_FORWARDER, AUTHORITY,
    NATIVE_TOKEN,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_2022::transfer_checked;
use anchor_spl::token_interface::TransferChecked;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

//NOTE: While iDepositMessage From Other Chain [[index 0: 0/1, if recipient is pda or not] ,Recipient, HandlerProgram, HandlerAccount]
#[event_cpi]
#[derive(Accounts)]
#[instruction(packet_seed: Vec<u8>)]
pub struct IRelayMessage<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.asset_forwarder_bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(seeds=[AUTHORITY], bump)]
    pub authority: Account<'info, Balance>,
    #[account(mut)]
    ///CHECK: can be pda, or associate account
    pub recipient: UncheckedAccount<'info>,
    #[account(mut, seeds = [&packet_seed], bump)]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    /// CHECK: Each dapp account can be different storage structure
    #[account(mut)]
    pub handler_account: UncheckedAccount<'info>,
    /// CHECK: Can have different program id
    pub handler_program: UncheckedAccount<'info>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(
        mut,
        // associated_token::mint = mint,
        // associated_token::authority = depositor,
        // token::token_program = token_program
    )]
    pub depositor_associate_token: Option<InterfaceAccount<'info, TokenAccount>>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    pub system_program: Program<'info, System>,
}

/// Set Fee Payer Dapp
pub(crate) fn handle<'info>(
    ctx: Context<'_, '_, '_, 'info, IRelayMessage<'info>>,
    _packet_seed: Vec<u8>,
    relay_data: RelayDataMessage,
) -> Result<()> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    _is_in_limit(relay_data.amount)?;

    let mint = ctx.accounts.mint.clone();
    let dst_token = if mint.is_none() {
        NATIVE_TOKEN.into()
    } else {
        mint.clone().unwrap().key()
    };
    let msg_hash = relay_data.get_msg_hash(
        ctx.program_id,
        &af_account.key(),
        ctx.accounts.recipient.key,
        &dst_token,
        ctx.accounts.handler_program.key,
        ctx.accounts.handler_account.key,
    )?;
    // try to create pda, if exist it means i relay already handled
    let (expected_pda, bump_seed) =
        Pubkey::find_program_address(&[msg_hash.as_slice()], &ctx.program_id);
    let res = Pubkey::create_program_address(&[msg_hash.as_slice(), &[bump_seed]], &ctx.program_id);
    if res.is_err() {
        return Err(AssetForwarderError::IRelayAlreadyHandled.into());
    }
    if res.unwrap() != expected_pda {
        return Err(AssetForwarderError::WrongPdaGenerated.into());
    }

    if mint.is_none() {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.recipient.to_account_info(),
            relay_data.amount,
            relay_data.is_recipient_pda,
        )?;
    } else {
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let depositor_associate_token = ctx.accounts.depositor_associate_token.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        let ctx: CpiContext<TransferChecked> = CpiContext::new(
            token_program.to_account_info(),
            TransferChecked {
                from: depositor_associate_token.to_account_info(),
                to: ctx.accounts.recipient.to_account_info(),
                authority: ctx.accounts.depositor.to_account_info(),
                mint: mint.to_account_info(),
            },
        );
        transfer_checked(ctx, relay_data.amount, relay_data.decimals.unwrap())?;
    }
    af_account.deposit_nonce = af_account.deposit_nonce + 1;

    let binding = [AUTHORITY, &[ctx.bumps.authority]];
    let binding = [binding.as_slice()];
    let signer_seeds = binding.as_slice();
    let mut handle_message_ctx =
        CpiContext::<message_handler_interface::cpi::accounts::HandleMessage>::new_with_signer(
            ctx.accounts.handler_program.to_account_info(),
            message_handler_interface::cpi::accounts::HandleMessage {
                message_handler_account: ctx.accounts.handler_account.to_account_info(),
                packet_account: ctx.accounts.packet_account.to_account_info(),
                af_authority: ctx.accounts.authority.to_account_info(),
                system_program: ctx.accounts.system_program.to_account_info(),
            },
            signer_seeds,
        );
    handle_message_ctx.remaining_accounts = ctx.remaining_accounts.into();
    let res = message_handler_interface::cpi::handle_message(
        handle_message_ctx,
        dst_token,
        relay_data.amount,
    );
    let mut exec_flag = true;
    let mut exec_data = vec![];
    if res.is_err() {
        exec_flag = false;
    } else {
        exec_data = res.unwrap().get();
    }
    emit_cpi!(FundsPaidWithMessage {
        message_hash: msg_hash,
        forwarder: ctx.accounts.depositor.key(),
        nonce: af_account.deposit_nonce,
        deposit_id: relay_data.deposit_id,
        src_chain_id: af_account.chain_id.clone(),
        dest_token: dst_token,
        dest_amount: relay_data.amount,
        exec_data,
        exec_flag
    });
    Ok(())
}
