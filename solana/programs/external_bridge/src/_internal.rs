use crate::state::ExternalBridgeAccount;
use crate::{PausableError, EXTERNAL_BRIDGE};
use anchor_lang::accounts::account::Account;
use anchor_lang::solana_program::program_error::ProgramError;
use anchor_lang::solana_program::rent::Rent;
use anchor_lang::solana_program::sysvar::Sysvar;
use anchor_lang::{
    context::CpiContext,
    error::Error,
    solana_program::account_info::AccountInfo,
    system_program::{transfer, Transfer},
    ToAccountInfo,
};
use anchor_spl::token_2022::transfer_checked;
use anchor_spl::token_interface::TransferChecked;

pub fn _transfer_token_from<'info>(
    token_program: AccountInfo<'info>,
    from: AccountInfo<'info>,
    to: AccountInfo<'info>,
    authority: AccountInfo<'info>,
    mint: AccountInfo<'info>,
    authority_bump: u8,
    amount: u64,
    decimals: u8,
) -> Result<(), Error> {
    let binding = [EXTERNAL_BRIDGE, &[authority_bump]];
    let binding = [binding.as_slice()];
    let signer_seeds = binding.as_slice();
    let ctx = CpiContext::new_with_signer(
        token_program.to_account_info(),
        TransferChecked {
            from,
            to,
            authority,
            mint,
        },
        signer_seeds,
    );
    transfer_checked(ctx, amount, decimals)
}

pub(crate) fn _transfer_native_from<'info>(
    system_program: AccountInfo<'info>,
    from: AccountInfo<'info>,
    to: AccountInfo<'info>,
    amount: u64,
    is_from_pda: bool,
) -> Result<(), Error> {
    if amount == 0 {
        return Ok(());
    }
    if is_from_pda {
        let current_balance = from.lamports();
        // required minimum balance for rent-exemption
        let rent = Rent::get()?;
        let rent_exempt_minimum = rent.minimum_balance(from.data_len());
        if current_balance < amount + rent_exempt_minimum {
            return Err(ProgramError::InsufficientFunds.into());
        }
        // deduct amount
        **from.try_borrow_mut_lamports()? -= amount;
        **to.try_borrow_mut_lamports()? += amount;
        return Ok(());
    } else {
        if from.lamports() < amount {
            return Err(ProgramError::InsufficientFunds.into());
        }
        let cpi_context = CpiContext::new(system_program, Transfer { from, to });
        return transfer(cpi_context, amount);
    }
}

////////////////////////////////////////////////////////////////////////////////////////
/// Pausable
////////////////////////////////////////////////////////////////////////////////////////

pub fn _when_not_pause(contract_account: &Account<'_, ExternalBridgeAccount>) -> Result<(), Error> {
    if contract_account.paused {
        return Err(PausableError::Paused.into());
    }
    Ok(())
}

pub fn _when_pause(contract_account: &Account<'_, ExternalBridgeAccount>) -> Result<(), Error> {
    if !contract_account.paused {
        return Err(PausableError::Paused.into());
    }
    Ok(())
}
