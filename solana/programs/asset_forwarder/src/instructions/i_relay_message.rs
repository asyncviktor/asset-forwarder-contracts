use crate::{
    AssetForwarderAccount, AssetForwarderError, EmptyAccount, FundsPaidWithMessage,
    IRelayMessageExecution, PacketAccount, RelayDataMessage, _is_in_limit, _keccak256,
    _transfer_native_from, ASSET_FORWARDER, AUTHORITY, CHUNK_LIMIT, CLAIM_MSG_HASH_SEED_PREFIX,
    I_RELAY_EXECUTION_SEED_PREFIX, PACKET_SEED_PREFIX,
};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_2022::transfer_checked;
use anchor_spl::token_interface::TransferChecked;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

//NOTE: While iDepositMessage From Other Chain [[HandlerProgram, HandlerAccount, Recipient, ...RemainingAccounts]]
#[derive(Accounts)]
#[instruction(i_relay_message_execution_seed: Vec<u8>, packet_seed: Vec<u8>)]
pub struct IRelayMessage<'info> {
    #[account(seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(init, seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &i_relay_message_execution_seed], bump, payer = depositor, space = IRelayMessageExecution::SIZE)]
    pub i_relay_message_execution: Box<Account<'info, IRelayMessageExecution>>,
    #[account(seeds = [PACKET_SEED_PREFIX, &packet_seed], bump)]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn i_relay_message<'info>(
    ctx: Context<IRelayMessage>,
    _i_relay_message_execution_seed: Vec<u8>,
    _packet_seed: Vec<u8>,
    relay_data: RelayDataMessage,
    forwarder_router_address: String,
) -> Result<()> {
    _is_in_limit(relay_data.amount)?;
    let i_relay_message_execution = &mut ctx.accounts.i_relay_message_execution;
    i_relay_message_execution.packet_pub_key = ctx.accounts.packet_account.key();
    i_relay_message_execution.handler_account_pub_key = relay_data.handler_account;
    i_relay_message_execution.handler_program_pub_key = relay_data.handler_program;
    i_relay_message_execution.amount = relay_data.amount;
    i_relay_message_execution.src_chain_id = relay_data.src_chain_id;
    i_relay_message_execution.dst_token = relay_data.dst_token;
    i_relay_message_execution.remaining_accounts_pub_keys =
        ctx.remaining_accounts.iter().map(|acc| acc.key()).collect();
    i_relay_message_execution.recipient = relay_data.recipient;
    i_relay_message_execution.decimals = relay_data.decimals;
    i_relay_message_execution.deposit_id = relay_data.deposit_id;
    i_relay_message_execution.creator = ctx.accounts.depositor.key();
    i_relay_message_execution.copied_till = 0;
    i_relay_message_execution.msg_hash = relay_data.get_msg_hash(
        ctx.program_id,
        &ctx.accounts.asset_forwarder_account.key(),
        ctx.remaining_accounts,
    )?;
    i_relay_message_execution.forwarder_router_address = forwarder_router_address;
    Ok(())
}

#[derive(Accounts)]
#[instruction(i_relay_message_execution_seed: Vec<u8>, packet_seed: Vec<u8>)]
pub struct IRelayMessageAttachPacket<'info> {
    #[account(seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(mut, seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &i_relay_message_execution_seed], bump)]
    pub i_relay_message_execution: Box<Account<'info, IRelayMessageExecution>>,
    #[account(seeds = [PACKET_SEED_PREFIX, &packet_seed], bump)]
    pub packet_account: AccountLoader<'info, PacketAccount>,
}

pub(crate) fn attach_i_relay_message(
    ctx: Context<IRelayMessageAttachPacket>,
    _i_relay_message_execution_seed: Vec<u8>,
    _packet_seed: Vec<u8>,
) -> Result<()> {
    let i_relay_message_execution = &mut ctx.accounts.i_relay_message_execution;
    if i_relay_message_execution.packet_pub_key != ctx.accounts.packet_account.key() {
        return Err(AssetForwarderError::WrongAccountInfo.into());
    }
    let packet_account = &ctx.accounts.packet_account.load()?;
    if i_relay_message_execution.copied_till as usize == packet_account.packet_len() {
        return Err(AssetForwarderError::AlreadyCopied.into());
    }
    let mut to = CHUNK_LIMIT + i_relay_message_execution.copied_till as usize;
    if to >= packet_account.packet_len() {
        to = packet_account.packet_len();
    }
    let chunk_size = to - i_relay_message_execution.copied_till as usize;
    let mut output = vec![0u8; 32 + chunk_size];
    output[0..32].copy_from_slice(&i_relay_message_execution.msg_hash);
    output[32..].copy_from_slice(
        &packet_account.get_packet_slice(i_relay_message_execution.copied_till as usize, to),
    );
    i_relay_message_execution.msg_hash = _keccak256(&output);
    i_relay_message_execution.copied_till = to as u64;
    Ok(())
}

#[event_cpi]
#[derive(Accounts)]
#[instruction(i_relay_message_execution_seed: Vec<u8>, packet_seed: Vec<u8>, claim_msg_hash: [u8; 32])]
pub struct CompleteIRelayMessage<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Account<'info, AssetForwarderAccount>,
    #[account(mut, seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &i_relay_message_execution_seed], bump)]
    pub i_relay_message_execution: Box<Account<'info, IRelayMessageExecution>>,
    #[account(mut, seeds = [PACKET_SEED_PREFIX, &packet_seed], bump)]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account(seeds=[AUTHORITY], bump)]
    pub authority: Account<'info, EmptyAccount>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(init, seeds=[CLAIM_MSG_HASH_SEED_PREFIX, &claim_msg_hash], bump, payer = depositor, space = EmptyAccount::SIZE)]
    pub msg_hash_account: Account<'info, EmptyAccount>,
    #[account(
        mut,
        // associated_token::mint = mint,
        // associated_token::authority = depositor,
        token::token_program = token_program
    )]
    pub depositor_associate_token: Option<InterfaceAccount<'info, TokenAccount>>,
    ///CHECK: can be pda, or associate account
    #[account(mut)]
    pub recipient: UncheckedAccount<'info>,
    /// CHECK: Can have different program id
    pub handler_program: UncheckedAccount<'info>,
    /// CHECK: Each dapp account can be different storage structure
    #[account(mut)]
    pub handler_account: UncheckedAccount<'info>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub associated_token_program: Option<Program<'info, AssociatedToken>>,
    pub system_program: Program<'info, System>,
}

/// Set Fee Payer Dapp
pub(crate) fn complete_i_relay_message<'info>(
    ctx: Context<'_, '_, '_, 'info, CompleteIRelayMessage<'info>>,
    _i_relay_message_execution_seed: Vec<u8>,
    _packet_seed: Vec<u8>,
    claim_msg_hash: [u8; 32],
) -> Result<()> {
    let i_relay_message_execution = &mut ctx.accounts.i_relay_message_execution;
    if i_relay_message_execution.recipient != ctx.accounts.recipient.key()
        || i_relay_message_execution.handler_account_pub_key != ctx.accounts.handler_account.key()
        || i_relay_message_execution.handler_program_pub_key != ctx.accounts.handler_program.key()
        || i_relay_message_execution.packet_pub_key != ctx.accounts.packet_account.key()
        || i_relay_message_execution.copied_till
            != ctx.accounts.packet_account.load()?.packet_len() as u64
    {
        return Err(AssetForwarderError::WrongAccountInfo.into());
    }
    if claim_msg_hash != i_relay_message_execution.msg_hash {
        return Err(AssetForwarderError::WrongPdaGenerated.into());
    }
    let asset_forwarder_account = &mut ctx.accounts.asset_forwarder_account;
    if i_relay_message_execution.dst_token == Pubkey::from([0; 32]) {
        _transfer_native_from(
            ctx.accounts.system_program.to_account_info(),
            ctx.accounts.depositor.to_account_info(),
            ctx.accounts.recipient.to_account_info(),
            i_relay_message_execution.amount,
            false,
        )?;
    } else {
        let token_program = ctx.accounts.token_program.clone().unwrap();
        let depositor_associate_token = ctx.accounts.depositor_associate_token.clone().unwrap();
        let mint = ctx.accounts.mint.clone().unwrap();
        if i_relay_message_execution.dst_token != mint.key() {
            return Err(AssetForwarderError::WrongAccountInfo.into());
        }
        let ctx: CpiContext<TransferChecked> = CpiContext::new(
            token_program.to_account_info(),
            TransferChecked {
                from: depositor_associate_token.to_account_info(),
                to: ctx.accounts.recipient.to_account_info(),
                authority: ctx.accounts.depositor.to_account_info(),
                mint: mint.to_account_info(),
            },
        );
        transfer_checked(
            ctx,
            i_relay_message_execution.amount,
            i_relay_message_execution.decimals.unwrap(),
        )?;
    }
    asset_forwarder_account.deposit_nonce = asset_forwarder_account.deposit_nonce + 1;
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
    // By Default All Remaining Acoounts Should Be Writable and Not Signer
    for idx in 0..handle_message_ctx.remaining_accounts.len() {
        if handle_message_ctx.remaining_accounts[idx].is_signer {
            handle_message_ctx.remaining_accounts[idx].is_signer = false;
        }
        if !handle_message_ctx.remaining_accounts[idx].is_writable
            || ctx.remaining_accounts[idx].key()
                != i_relay_message_execution.remaining_accounts_pub_keys[idx]
        {
            return Err(AssetForwarderError::WrongAccountInfo.into());
        }
    }
    let res = message_handler_interface::cpi::handle_message(
        handle_message_ctx,
        i_relay_message_execution.dst_token,
        i_relay_message_execution.amount,
    );
    let mut exec_flag = true;
    let mut exec_data = vec![];
    if res.is_err() {
        exec_flag = false;
    } else {
        exec_data = res.unwrap().get();
    }
    emit_cpi!(FundsPaidWithMessage {
        message_hash: i_relay_message_execution.msg_hash,
        forwarder: ctx.accounts.depositor.key(),
        nonce: asset_forwarder_account.deposit_nonce,
        deposit_id: i_relay_message_execution.deposit_id,
        src_chain_id: asset_forwarder_account.chain_id.clone(),
        dest_token: i_relay_message_execution.dst_token,
        dest_amount: i_relay_message_execution.amount,
        exec_data,
        exec_flag,
        forwarder_router_address: i_relay_message_execution.forwarder_router_address.clone()
    });
    Ok(())
}
