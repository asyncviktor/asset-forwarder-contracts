use crate::{
    AssetForwarderAccount, AssetForwarderError, Balance, FundsPaidWithMessage, RelayDataMessage,
    _is_in_limit, _transfer_native_from, _transfer_token_from, ASSET_FORWARDER, AUTHORITY,
    NATIVE_TOKEN,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[derive(Accounts)]
pub struct IRelayMessage<'info> {
    #[account(mut,seeds=[ASSET_FORWARDER],bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,

    #[account(mut)]
    pub relayer: Signer<'info>,

    #[account(mut)]
    pub from: Box<InterfaceAccount<'info, TokenAccount>>,
    /// CHECK: will have to move it to sysyem account, authority key
    #[account(seeds=[AUTHORITY],bump)]
    pub to: Account<'info, Balance>,
    #[account(
        init_if_needed,
        associated_token::mint = mint,
        associated_token::authority = recipient,
        payer = relayer,
    )]
    pub recipient_ata: Option<Box<InterfaceAccount<'info, TokenAccount>>>,
    pub recipient: SystemAccount<'info>,
    ///CHECK: handler account can have different data struct
    pub handler_account: UncheckedAccount<'info>,
    pub handler_program:
        Program<'info, message_handler_interface::program::MessageHandlerInterface>,

    #[account(mut)]
    pub mint: Option<Box<InterfaceAccount<'info, Mint>>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    pub system_program: Program<'info, System>,
}

/// Set Fee Payer Dapp
pub fn handle(ctx: Context<IRelayMessage>, relay_data: RelayDataMessage) -> Result<()> {
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    _is_in_limit(relay_data.amount)?;

    let mint = ctx.accounts.mint.clone();
    let (dst_token_program, dst_token, recipient_acc) = if mint.is_none() {
        (
            ctx.accounts.system_program.key(),
            NATIVE_TOKEN.into(),
            ctx.accounts.recipient.key(),
        )
    } else {
        (
            ctx.accounts.system_program.key(),
            mint.clone().unwrap().key(),
            ctx.accounts.recipient_ata.clone().unwrap().key(),
        )
    };

    let msg_hash = relay_data.get_msg_hash(
        ctx.program_id,
        &af_account.key(),
        &recipient_acc,
        &dst_token_program,
        &dst_token,
        &ctx.accounts.handler_program.key(),
        &ctx.accounts.handler_account.key(),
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
            ctx.accounts.from.to_account_info(),
            ctx.accounts.recipient.to_account_info(),
            relay_data.amount,
            false,
        )?;
    } else {
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let recipient_ata = &ctx.accounts.recipient_ata.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        _transfer_token_from(
            token_program.to_account_info(),
            ctx.accounts.from.to_account_info(),
            recipient_ata.to_account_info(),
            ctx.accounts.to.to_account_info(),
            mint.to_account_info(),
            ctx.bumps.to,
            relay_data.amount,
            relay_data.decimals.unwrap(),
        )?;
    }
    af_account.deposit_nonce = af_account.deposit_nonce + 1;

    let binding = [AUTHORITY, &[ctx.bumps.to]];
    let binding = [binding.as_slice()];
    let signer_seeds = binding.as_slice();

    let mut handle_message_ctx =
        CpiContext::<message_handler_interface::cpi::accounts::HandleMessage>::new_with_signer(
            ctx.accounts.handler_program.to_account_info(),
            message_handler_interface::cpi::accounts::HandleMessage {
                message_handler_account: ctx.accounts.handler_account.to_account_info(),
                system_program: ctx.accounts.system_program.to_account_info(),
                af_authority: ctx.accounts.to.to_account_info(),
            },
            signer_seeds,
        );
    // handle_message_ctx.remaining_accounts = ctx.remaining_accounts.into();
    let res = message_handler_interface::cpi::handle_message(
        handle_message_ctx,
        dst_token,
        relay_data.amount,
        relay_data.message,
    );

    let mut exec_flag = true;
    let mut exec_data = vec![];
    if res.is_err() {
        exec_flag = false;
    } else {
        exec_data = res.unwrap().get();
    }

    emit!(FundsPaidWithMessage {
        message_hash: msg_hash,
        forwarder: ctx.accounts.relayer.key(),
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
