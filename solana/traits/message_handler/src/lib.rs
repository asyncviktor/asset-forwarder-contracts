use anchor_lang::prelude::*;

declare_id!("Fg6PaFpoGXkYsidMpWTK6W2BeZ7FEfcYkg476zPFsLnS");

#[program]
pub mod message_handler {
    use super::*;

    pub fn handle_message(
        _ctx: Context<HandleMessage>,
        _token_sent: Pubkey,
        _amount: u128,
        _message: Vec<u8>,
    ) -> Result<bool> {
        Ok(true)
    }
}

#[derive(Accounts)]
pub struct HandleMessage<'info> {
    //CHECK: message_handler can have different storage structure, message_handler have to validate account
    #[account(mut)]
    pub message_handler_account: UncheckedAccount<'info>,
    pub system_program: Program<'info, System>,

    // it is passed so that message_handler contract can validate if it is signed by authorised program id, asset forwarder
    #[account()]
    pub af_authority: Signer<'info>,
    //NOTE: all remaining account will be passed as well
}
