use crate::_internal::{_is_in_limit, _should_wsol, _transfer_native_from, _transfer_token_from};
use crate::{
    AssetForwarderAccount, AssetForwarderError, EmptyAccount, FundsPaid, RelayData,
    ASSET_FORWARDER, CLAIM_MSG_HASH_SEED_PREFIX, NATIVE_TOKEN,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

#[event_cpi]
#[derive(Accounts)]
#[instruction(claim_msg_hash: [u8; 32])]
pub struct IRelay<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(init, seeds=[CLAIM_MSG_HASH_SEED_PREFIX, &claim_msg_hash.as_ref()], bump, payer = depositor, space = 8 + EmptyAccount::INIT_SPACE)]
    pub msg_hash_account: Box<Account<'info, EmptyAccount>>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    #[account(
        mut,         
        token::token_program = token_program,
        constraint = depositor_associate_token.mint.key() == mint.key() @AssetForwarderError::MismatchOwnerOrMint,
        constraint = depositor_associate_token.owner.key() == depositor.key() @AssetForwarderError::MismatchOwnerOrMint,
    )]
    pub depositor_associate_token: Box<InterfaceAccount<'info, TokenAccount>>,
    #[account(
        init_if_needed, 
        associated_token::mint = mint,
        associated_token::authority = recipient,
        token::token_program = token_program,
        payer = depositor
    )]
    pub recipient_associate_token: Option<Box<InterfaceAccount<'info, TokenAccount>>>,
    #[account(mut)]
    pub mint: Box<InterfaceAccount<'info, Mint>>,
    pub token_program: Interface<'info, TokenInterface>,
    pub associated_token_program: Program<'info, AssociatedToken>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn handle(
    ctx: Context<IRelay>,
    claim_msg_hash: [u8; 32],
    relay_data: RelayData,
    forwarder_evm_address: [u8; 20],
) -> Result<()> {
    _is_in_limit(relay_data.amount)?;
    let af_account = &mut ctx.accounts.asset_forwarder_account;
    let dst_token = if relay_data.unwrap {
        NATIVE_TOKEN.into()
    } else {
        ctx.accounts.mint.key()
    };
    if claim_msg_hash
        != relay_data.get_msg_hash(ctx.program_id, ctx.accounts.recipient.key, &dst_token)?
    {
        return Err(AssetForwarderError::WrongPdaGenerated.into());
    }
    
    if relay_data.unwrap {
        _should_wsol(ctx.accounts.mint.key())?;
        anchor_spl::token_2022::close_account(
            CpiContext::<anchor_spl::token_2022::CloseAccount>::new(
                ctx.accounts.token_program.to_account_info(),
                anchor_spl::token_2022::CloseAccount {
                    account: ctx.accounts.depositor_associate_token.to_account_info() ,
                    destination: ctx.accounts.depositor.to_account_info(),
                    authority: ctx.accounts.depositor.to_account_info(),
                },
            )
        )?;
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.recipient.to_account_info(), 
            relay_data.amount,
false
        )?;
    } else {
        let recipient_associate_token = ctx.accounts.recipient_associate_token.clone().unwrap();
        _transfer_token_from(
            ctx.accounts.token_program.to_account_info(),
            ctx.accounts.depositor_associate_token .to_account_info(),
            recipient_associate_token.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.mint.to_account_info(),
            relay_data.amount,
            ctx.accounts.mint.decimals,
            &[]
        )?;
    }

    af_account.deposit_nonce = af_account.deposit_nonce + 1;
    emit_cpi!(FundsPaid {
        message_hash: claim_msg_hash,
        forwarder: ctx.accounts.depositor.key(),
        nonce: af_account.deposit_nonce,
        forwarder_evm_address
    });
    Ok(())
}
