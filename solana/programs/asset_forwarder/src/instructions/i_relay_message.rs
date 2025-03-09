use crate::_internal::{_is_in_limit, _keccak256, _should_wsol, _transfer_native_from, _transfer_token_from};
use crate::{
    AssetForwarderAccount, AssetForwarderError, EmptyAccount, FundsPaidWithMessage,
    IRelayMessageExecution, PacketAccount, RelayDataMessage, ASSET_FORWARDER, AUTHORITY,
    CLAIM_MSG_HASH_SEED_PREFIX, I_RELAY_EXECUTION_SEED_PREFIX, PACKET_SEED_PREFIX,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

//NOTE: While iDepositMessage From Other Chain [[HandlerProgram, HandlerAccount, Recipient, ...RemainingAccounts]]
#[derive(Accounts)]
#[instruction(i_relay_message_execution_seed: Vec<u8>)]
pub struct IRelayMessage<'info> {
    #[account(seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(init, seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &i_relay_message_execution_seed], bump, payer = depositor, space = 8 + IRelayMessageExecution::INIT_SPACE)]
    pub i_relay_message_execution: AccountLoader<'info, IRelayMessageExecution>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn i_relay_message<'info>(
    ctx: Context<IRelayMessage>,
    _i_relay_message_execution_seed: Vec<u8>,
    relay_data: RelayDataMessage,
    forwarder_evm_address: [u8; 20],
) -> Result<()> {
    _is_in_limit(relay_data.amount)?;
    let i_relay_message_execution = &mut ctx.accounts.i_relay_message_execution.load_init()?;
    i_relay_message_execution.creator = ctx.accounts.depositor.key();
    i_relay_message_execution.handler_account_pub_key = relay_data.handler_account;
    i_relay_message_execution.handler_program_pub_key = relay_data.handler_program;
    i_relay_message_execution.dst_token = relay_data.dst_token;
    i_relay_message_execution.recipient = relay_data.recipient;
    i_relay_message_execution.unwrap = if relay_data.unwrap {
        1
    } else {
        0
    };
    i_relay_message_execution.set_args(
        relay_data.src_chain_id,
        relay_data.amount,
        relay_data.deposit_id,
    );
    i_relay_message_execution.set_remaining_accounts(ctx.remaining_accounts);
    i_relay_message_execution.msg_hash =
        relay_data.get_msg_hash(ctx.program_id, ctx.remaining_accounts)?;
    i_relay_message_execution.forwarder_router_address = forwarder_evm_address;
    Ok(())
}

#[derive(Accounts)]
#[instruction(i_relay_message_execution_seed: Vec<u8>, packet_seed: Vec<u8>)]
pub struct IRelayMessageAttachPacket<'info> {
    #[account(seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(
        mut, 
        seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &i_relay_message_execution_seed], 
        bump,
    )]
    pub i_relay_message_execution: AccountLoader<'info, IRelayMessageExecution>,
    /// CHECK: loading not required
    #[account(
        mut, 
        seeds = [
            PACKET_SEED_PREFIX,
            &packet_seed
        ], 
        bump, 
    )]
    pub packet_account: UncheckedAccount<'info>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn attach_i_relay_message(
    ctx: Context<IRelayMessageAttachPacket>,
    _i_relay_message_execution_seed: Vec<u8>,
    packet_seed: Vec<u8>,
    packet: Vec<u8>,
) -> Result<()> {
    let i_relay_message_execution = &mut ctx.accounts.i_relay_message_execution.load_mut()?;
    let packet_account = &mut ctx.accounts.packet_account;
    let mut packet_data = PacketAccount {
        data: &mut packet_account.to_account_info()
    };
    if i_relay_message_execution.packet_pub_key == Pubkey::from([0; 32]) {
        if i_relay_message_execution.creator != ctx.accounts.signer.key() {
            return Err(AssetForwarderError::OnlyCreator.into());
        }
        i_relay_message_execution.packet_pub_key = packet_account.key();
        // once blocked here can't modify the packet details from public update and append fn
        packet_data.init(
            ctx.bumps.packet_account,
            &packet_seed,
            ctx.accounts.signer.to_account_info(),
            ctx.accounts.system_program.to_account_info()
        )?;
        packet_data.set_creator(ctx.accounts.signer.key())?;
        packet_data.block(2)?;
    } else if i_relay_message_execution.packet_pub_key != packet_account.key() {
        return Err(AssetForwarderError::WrongAccountInfo.into());
    }
    let mut output = vec![0u8; 32 + packet.len()];
    output[0..32].copy_from_slice(&i_relay_message_execution.msg_hash);
    output[32..].copy_from_slice(&packet);
    packet_data.append_packet(
        packet,
        ctx.accounts.signer.to_account_info(),
        ctx.accounts.system_program.to_account_info(),
    )?;
    i_relay_message_execution.msg_hash = _keccak256(&output);
    Ok(())
}

#[event_cpi]
#[derive(Accounts)]
#[instruction(i_relay_message_execution_seed: Vec<u8>, packet_seed: Vec<u8>, claim_msg_hash: [u8; 32])]
pub struct CompleteIRelayMessage<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(
        mut, 
        seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &i_relay_message_execution_seed], 
        bump, 
        close = depositor
    )]
    pub i_relay_message_execution: AccountLoader<'info, IRelayMessageExecution>,
    /// CHECK: _
    #[account(
        mut, 
        seeds = [PACKET_SEED_PREFIX, &packet_seed], 
        bump, 
        // close = depositor
    )]
    pub packet_account: UncheckedAccount<'info>,
    #[account(seeds=[AUTHORITY], bump)]
    pub authority: Box<Account<'info, EmptyAccount>>,
    #[account(init, seeds=[CLAIM_MSG_HASH_SEED_PREFIX, &claim_msg_hash], bump, payer = depositor, space = 8 + EmptyAccount::INIT_SPACE)]
    pub msg_hash_account: Box<Account<'info, EmptyAccount>>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    /// CHECK: can be system owened or program owned
    #[account(mut)]
    pub recipient: UncheckedAccount<'info>,
    /// CHECK: Each dapp account can be different storage structure
    #[account(mut)]
    pub handler_account: UncheckedAccount<'info>,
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
    /// CHECK: Can have different program id
    pub handler_program: UncheckedAccount<'info>,
    pub system_program: Program<'info, System>,
}

/// Set Fee Payer Dapp
pub(crate) fn complete_i_relay_message<'info>(
    ctx: Context<'_, '_, '_, 'info, CompleteIRelayMessage<'info>>,
    _i_relay_message_execution_seed: Vec<u8>,
    _packet_seed: Vec<u8>,
    claim_msg_hash: [u8; 32],
) -> Result<()> {
    let i_relay_message_execution = &mut ctx.accounts.i_relay_message_execution.load_mut()?;
    let packet_account = &mut ctx.accounts.packet_account;
    let mut packet_data = PacketAccount {
        data: &mut packet_account.to_account_info()
    };

    if i_relay_message_execution.recipient != ctx.accounts.recipient.key()
        || i_relay_message_execution.handler_account_pub_key != ctx.accounts.handler_account.key()
        || i_relay_message_execution.handler_program_pub_key != ctx.accounts.handler_program.key()
        || i_relay_message_execution.packet_pub_key != packet_account.key()
        || i_relay_message_execution.get_remaining_accounts_len() != ctx.remaining_accounts.len()
    {
        return Err(AssetForwarderError::WrongAccountInfo.into());
    }
    if i_relay_message_execution.creator != ctx.accounts.depositor.key() {
        return Err(AssetForwarderError::OnlyCreator.into());
    }
    if claim_msg_hash != i_relay_message_execution.msg_hash {
        return Err(AssetForwarderError::WrongPdaGenerated.into());
    }

    let asset_forwarder_account = &mut ctx.accounts.asset_forwarder_account;
    let signer_seeds: &[&[&[u8]]] = &[&[AUTHORITY, &[ctx.bumps.authority]]];
    let mut handle_message_ctx =
        CpiContext::<message_handler_interface::cpi::accounts::HandleMessage>::new_with_signer(
            ctx.accounts.handler_program.to_account_info(),
            message_handler_interface::cpi::accounts::HandleMessage {
                message_handler_account: ctx.accounts.handler_account.to_account_info(),
                packet_account: packet_account.to_account_info(),
                af_authority: ctx.accounts.authority.to_account_info(),
                system_program: ctx.accounts.system_program.to_account_info(),
            },
            signer_seeds,
        );

    let mut reference = 0usize;
    if i_relay_message_execution.dst_token == Pubkey::from([0; 32]) {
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
            i_relay_message_execution.amount(),
false
        )?;
    } else {
        if i_relay_message_execution.dst_token != ctx.accounts.mint.key() {
            return Err(AssetForwarderError::WrongAccountInfo.into());
        }
        let recipient_associate_token = ctx.accounts.recipient_associate_token.clone().unwrap();
        _transfer_token_from(
            ctx.accounts.token_program.to_account_info(),
            ctx.accounts.depositor_associate_token .to_account_info(),
            recipient_associate_token.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.mint.to_account_info(),
            i_relay_message_execution.amount(),
            ctx.accounts.mint.decimals,
            &[]
        )?;
        reference = 2;
        handle_message_ctx
            .remaining_accounts
            .extend_from_slice(&[ctx.accounts.mint.to_account_info(), ctx.accounts.token_program.to_account_info()]);
    }
    asset_forwarder_account.deposit_nonce = asset_forwarder_account.deposit_nonce + 1;
    handle_message_ctx
        .remaining_accounts
        .extend_from_slice(ctx.remaining_accounts);
    // By Default All Remaining Acoounts Should Be Writable and Not Signer
    for idx in 0..ctx.remaining_accounts.len() {
        if ctx.remaining_accounts[idx].is_signer {
            handle_message_ctx.remaining_accounts[idx + reference].is_signer = false;
        }
        if !ctx.remaining_accounts[idx].is_writable
            || ctx.remaining_accounts[idx].key()
                != i_relay_message_execution.get_remaining_accounts_at(idx, false)?
        {
            return Err(AssetForwarderError::WrongAccountInfo.into());
        }
    }
    let res = message_handler_interface::cpi::handle_message(
        handle_message_ctx,
        i_relay_message_execution.amount(),
        33, // creator[32] + block[1] = 33, [33..37] == packet_length, [37..37+packet_length] == packet_data
    );
    let mut exec_flag = true;
    let mut exec_data = vec![];
    if res.is_err() {
        exec_flag = false;
    } else {
        exec_data = res.unwrap().get();
    }
    packet_data.close(ctx.accounts.depositor.to_account_info())?;
    emit_cpi!(FundsPaidWithMessage {
        message_hash: i_relay_message_execution.msg_hash,
        forwarder: ctx.accounts.depositor.key(),
        nonce: asset_forwarder_account.deposit_nonce,
        exec_data,
        exec_flag,
        forwarder_evm_address: i_relay_message_execution.forwarder_router_address
    });
    Ok(())
}
