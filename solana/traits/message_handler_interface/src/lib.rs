use anchor_lang::prelude::*;
use anchor_spl::token_interface::{Mint, TokenInterface};

declare_id!("Fg6PaFpoGXkYsidMpWTK6W2BeZ7FEfcYkg476zPFsLnS");

#[program]
pub mod message_handler_interface {
    use super::*;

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
    #[account(mut)]
    pub message_handler_account: UncheckedAccount<'info>,
    // CHECK: _
    #[account()]
    pub packet_account: UncheckedAccount<'info>,
    // it is passed so that message_handler contract can validate if it is signed by authorised program id, asset forwarder
    #[account()]
    pub af_authority: Signer<'info>,
    #[account(mut)]
    pub mint: Option<InterfaceAccount<'info, Mint>>,
    pub token_program: Option<Interface<'info, TokenInterface>>,
    pub system_program: Program<'info, System>,
    //NOTE: all remaining account will be passed as well
}
