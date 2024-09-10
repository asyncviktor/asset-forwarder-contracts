use anchor_lang::prelude::*;
use anchor_spl::token_interface::{Mint, TokenInterface};
use asset_forwarder::PacketAccount;

declare_id!("FwCtRyYgPD8XHGNpJRBXUKbWfSMz1X8NbHXram1Q6Sxt");

// NOTE: Dummy Message Handler
const MESSAGE_HANDLER_ACCOUNT: &[u8] = b"message_handler";
pub const AUTHORIZED_DEPLOYER: &str = "AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N";

#[program]
pub mod message_handler {
    use std::str::FromStr;

    use super::*;

    pub fn initialize(ctx: Context<Initialize>) -> Result<()> {
        if Pubkey::from_str(AUTHORIZED_DEPLOYER).unwrap_or_default() != ctx.accounts.signer.key() {
            return Err(MessageHandlerError::UnAuthorized.into());
        }
        let message_handler_account = &mut ctx.accounts.message_handler_account;
        message_handler_account.owner = ctx.accounts.signer.key();
        Ok(())
    }

    pub fn handle_message(
        _ctx: Context<HandleMessage>,
        _amount: u64,
        _packet_idx: u64,
    ) -> Result<Vec<u8>> {
        Ok(vec![])
    }
}

#[derive(Accounts)]
pub struct HandleMessage<'info> {
    //CHECK: message_handler can have different storage structure, message_handler have to validate account
    #[account(mut, seeds = [MESSAGE_HANDLER_ACCOUNT], bump)]
    pub message_handler_account: Box<Account<'info, MessageHandlerAccount>>,
    #[account()]
    pub packet_account: AccountLoader<'info, PacketAccount>,
    // it is passed so that message_handler contract can validate if it is signed by authorised program id, asset forwarder
    #[account()]
    pub af_authority: Signer<'info>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub system_program: Program<'info, System>,
    //NOTE: all remaining account will be passed as well
}

#[derive(Accounts)]
pub struct Initialize<'info> {
    #[account(init, seeds = [MESSAGE_HANDLER_ACCOUNT], bump, payer = signer, space = MessageHandlerAccount::SIZE)]
    // Adjust space as needed
    pub message_handler_account: Account<'info, MessageHandlerAccount>,
    #[account(mut)]
    pub signer: Signer<'info>,
    pub system_program: Program<'info, System>,
}

#[account]
#[derive(Default)]
pub struct MessageHandlerAccount {
    /// contract owner
    pub owner: Pubkey, // size:32
}

impl MessageHandlerAccount {
    // refer for space: https://www.anchor-lang.com/docs/space
    pub const SIZE: usize = 8 + 32;
}

#[error_code]
pub enum MessageHandlerError {
    #[msg("UnAuthorized")]
    UnAuthorized,
}
