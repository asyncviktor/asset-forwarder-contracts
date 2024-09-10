use crate::{
    AssetForwarderAccount, AssetForwarderError, EmptyAccount, FundsPaidWithMessage,
    IRelayMessageExecution, PacketAccount, RelayDataMessage, 
    ASSET_FORWARDER, AUTHORITY, CLAIM_MSG_HASH_SEED_PREFIX,
    I_RELAY_EXECUTION_SEED_PREFIX, PACKET_SEED_PREFIX,
};
use crate::_internal::{_is_in_limit, _keccak256, _transfer_native_from};
use anchor_lang::prelude::*;
use anchor_spl::associated_token::AssociatedToken;
use anchor_spl::token_2022::transfer_checked;
use anchor_spl::token_interface::TransferChecked;
use anchor_spl::token_interface::{Mint, TokenAccount, TokenInterface};

//NOTE: While iDepositMessage From Other Chain [[HandlerProgram, HandlerAccount, Recipient, ...RemainingAccounts]]
#[derive(Accounts)]
#[instruction(i_relay_message_execution_seed: Vec<u8>)]
pub struct IRelayMessage<'info> {
    #[account(seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    #[account(init, seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &i_relay_message_execution_seed], bump, payer = depositor, space = 8 + IRelayMessageExecution::INIT_SPACE)]
    pub i_relay_message_execution: Box<Account<'info, IRelayMessageExecution>>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn i_relay_message<'info>(
    ctx: Context<IRelayMessage>,
    _i_relay_message_execution_seed: Vec<u8>,
    relay_data: RelayDataMessage,
    forwarder_router_address: String,
) -> Result<()> {
    _is_in_limit(relay_data.amount)?;
    let i_relay_message_execution = &mut ctx.accounts.i_relay_message_execution;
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
    i_relay_message_execution.msg_hash = relay_data.get_msg_hash(
        ctx.program_id,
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
    #[account(
        mut, 
        seeds=[I_RELAY_EXECUTION_SEED_PREFIX, &i_relay_message_execution_seed], 
        bump,
        constraint = i_relay_message_execution.creator == signer.key() @AssetForwarderError::OnlyCreator,
    )]
    pub i_relay_message_execution: Box<Account<'info, IRelayMessageExecution>>,
    #[account(
        init_if_needed, 
        payer = signer, 
        seeds = [
            PACKET_SEED_PREFIX,
            &packet_seed
        ], 
        bump, 
        space = PacketAccount::SIZE
    )]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn attach_i_relay_message(
    ctx: Context<IRelayMessageAttachPacket>,
    _i_relay_message_execution_seed: Vec<u8>,
    _packet_seed: Vec<u8>,
    packet: Vec<u8> 
) -> Result<()> {
    let i_relay_message_execution = &mut ctx.accounts.i_relay_message_execution;
    let packet_account_loader = &mut ctx.accounts.packet_account;
    let sinit = if i_relay_message_execution.packet_pub_key == Pubkey::from([0;32])  { true } else { false };
    let mut packet_account = if sinit {
        i_relay_message_execution.packet_pub_key = packet_account_loader.key();
        packet_account_loader.load_init()?
    } else {
        if i_relay_message_execution.packet_pub_key != packet_account_loader.key() {
                return Err(AssetForwarderError::WrongAccountInfo.into());
        }
        packet_account_loader.load_mut()?
    }; 
    if sinit {
        // once blocked here can't modify the packet details from public update and append fn 
        packet_account.block();
        packet_account.set_creator(ctx.accounts.signer.key());
    }
    let mut output = vec![0u8; 32 + packet.len()];
    output[0..32].copy_from_slice(&i_relay_message_execution.msg_hash);
    output[32..].copy_from_slice(
        &packet,
    );
    packet_account.append_packet(packet);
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
        constraint = i_relay_message_execution.creator == depositor.key() @AssetForwarderError::OnlyCreator,
        close = depositor
    )]
    pub i_relay_message_execution: Box<Account<'info, IRelayMessageExecution>>,
    #[account(
        mut, 
        seeds = [PACKET_SEED_PREFIX, &packet_seed], 
        bump, 
        close = depositor
    )]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    #[account(seeds=[AUTHORITY], bump)]
    pub authority: Box<Account<'info, EmptyAccount>>,
    #[account(mut)]
    pub depositor: Signer<'info>,
    #[account(init, seeds=[CLAIM_MSG_HASH_SEED_PREFIX, &claim_msg_hash], bump, payer = depositor, space = EmptyAccount::SIZE)]
    pub msg_hash_account: Box<Account<'info, EmptyAccount>>,
    #[account(
        mut,
        token::token_program = token_program
    )]
    pub depositor_associate_token: Option<Box<InterfaceAccount<'info, TokenAccount>>>,
    #[account(mut)]
    pub recipient: SystemAccount<'info>,
    #[account(
        init_if_needed, 
        associated_token::mint = mint,
        associated_token::authority = recipient,
        token::token_program = token_program,
        payer = depositor
    )]
    pub recipient_associate_token: Option<Box<InterfaceAccount<'info, TokenAccount>>>,
    /// CHECK: Can have different program id
    pub handler_program: UncheckedAccount<'info>,
    /// CHECK: Each dapp account can be different storage structure
    #[account(mut)]
    pub handler_account: UncheckedAccount<'info>,
    #[account(mut)]
    pub mint: Option<Box<InterfaceAccount<'info, Mint>>>,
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
        || i_relay_message_execution.remaining_accounts_pub_keys.len() != ctx.remaining_accounts.len()
    {
        return Err(AssetForwarderError::WrongAccountInfo.into());
    }
    if claim_msg_hash != i_relay_message_execution.msg_hash {
        return Err(AssetForwarderError::WrongPdaGenerated.into());
    }
    let asset_forwarder_account = &mut ctx.accounts.asset_forwarder_account;
    let mut token_program_info = None;
    let mut token_mint_info=None; 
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
        let recipient_associate_token = ctx.accounts.recipient_associate_token.clone().unwrap();
        token_mint_info = Some(mint.to_account_info());
        token_program_info = Some(token_program.to_account_info());
        if i_relay_message_execution.dst_token != mint.key() {
            return Err(AssetForwarderError::WrongAccountInfo.into());
        }
        if depositor_associate_token.mint != mint.key()
            || depositor_associate_token.owner != ctx.accounts.depositor.key()
        {
            return Err(AssetForwarderError::MismatchOwnerOrMint.into());
        }
        let ctx: CpiContext<TransferChecked> = CpiContext::new(
            token_program.to_account_info(),
            TransferChecked {
                from: depositor_associate_token.to_account_info(),
                to: recipient_associate_token.to_account_info(),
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
                mint: token_mint_info, 
                token_program: token_program_info, 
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
        i_relay_message_execution.amount,
        33 // creator[32] + block[1] = 33, [33..37] == packet_length, [37..37+packet_length] == packet_data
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
        exec_data,
        exec_flag,
        forwarder_router_address: i_relay_message_execution.forwarder_router_address.clone()
    });
    Ok(())
}
