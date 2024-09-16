use crate::state::AssetForwarderAccount;
use crate::{AssetForwarderError, Bytes32, PausableError, ASSET_FORWARDER, MAX_TRANSFER_SIZE};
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
use anchor_spl;
use anchor_spl::token_2022::transfer_checked;
use anchor_spl::token_interface::TransferChecked;
use sha3::{Digest, Keccak256};

pub(crate) fn _keccak256(input: &Vec<u8>) -> Bytes32 {
    let mut hasher = Keccak256::new();
    hasher.update(input);
    let result = hasher.finalize();
    result.into()
}

pub(crate) fn _transfer_token_from<'info>(
    token_program: AccountInfo<'info>,
    from: AccountInfo<'info>,
    to: AccountInfo<'info>,
    authority: AccountInfo<'info>,
    mint: AccountInfo<'info>,
    amount: u64,
    decimals: u8,
) -> Result<(), Error> {
    let ctx = CpiContext::new(
        token_program.to_account_info(),
        TransferChecked {
            from,
            to,
            authority,
            mint,
        },
    );
    transfer_checked(ctx, amount, decimals)
}

pub(crate) fn _transfer_token_from_pda<'info>(
    token_program: AccountInfo<'info>,
    from: AccountInfo<'info>,
    to: AccountInfo<'info>,
    authority: AccountInfo<'info>,
    authority_bump: u8,
    mint: AccountInfo<'info>,
    amount: u64,
    decimals: u8,
) -> Result<(), Error> {
    let binding = [ASSET_FORWARDER, &[authority_bump]];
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

pub(crate) fn _when_not_pause(dapp_acc: &Account<'_, AssetForwarderAccount>) -> Result<(), Error> {
    if dapp_acc.paused {
        return Err(PausableError::Paused.into());
    }
    Ok(())
}

pub(crate) fn _when_pause(dapp_acc: &Account<'_, AssetForwarderAccount>) -> Result<(), Error> {
    if !dapp_acc.paused {
        return Err(PausableError::Paused.into());
    }
    Ok(())
}

pub(crate) fn _is_in_limit(amount: u64) -> Result<(), Error> {
    if amount > MAX_TRANSFER_SIZE {
        return Err(AssetForwarderError::AmountToLarge.into());
    }
    Ok(())
}
