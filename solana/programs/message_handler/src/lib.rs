use anchor_lang::prelude::*;

declare_id!("Fg6PaFpoGXkYsidMpWTK6W2BeZ7FEfcYkg476zPFsLnS");

#[program]
pub mod message_handler {
    use super::*;

    pub fn initialize(ctx: Context<Initialize>) -> Result<()> {
        let message_handler_account = &mut ctx.accounts.message_handler_account;
        message_handler_account.owner = ctx.accounts.signer.key();
        Ok(())
    }

    pub fn handle_message(
        _ctx: Context<HandleMessage>,
        _token_sent: Pubkey,
        _amount: u128,
        _message: Vec<u8>,
    ) -> Result<Vec<u8>> {
        Ok(vec![])
    }
}

#[derive(Accounts)]
pub struct HandleMessage<'info> {
    #[account(mut)]
    /// CHECK: message_handler can have different storage structure, message_handler have to validate account
    pub message_handler_account: UncheckedAccount<'info>,
    pub system_program: Program<'info, System>,

    // it is passed so that message_handler contract can validate if it is signed by authorised program id, asset forwarder
    #[account()]
    pub af_authority: Signer<'info>,
    //NOTE: all remaining account will be passed as well
}

#[derive(Accounts)]
pub struct Initialize<'info> {
    #[account(init, payer = signer, space = MessageHandlerAccount::SIZE)] // Adjust space as needed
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
    pub const SIZE: usize = 8 + 32 + 16 + 44 + 16 + 16 + 8 + 32 + 1 + 32 + 32;
}
