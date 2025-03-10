use std::str::FromStr;

use crate::state::AssetForwarderAccount;
use crate::{AssetForwarderError, Bytes32, PausableError, ASSET_FORWARDER, MAX_TRANSFER_SIZE};
use anchor_lang::accounts::account::Account;
use anchor_lang::prelude::Pubkey;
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
    signer_seeds: &[&[&[u8]]],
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
    transfer_checked(ctx.with_signer(signer_seeds), amount, decimals)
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
    if is_from_pda {
        let mut transfer_amount = amount;
        let current_balance = from.lamports();
        // required minimum balance for rent-exemption
        let rent = Rent::get()?;
        let rent_exempt_minimum = rent.minimum_balance(from.data_len());
        if current_balance < transfer_amount + rent_exempt_minimum {
            return Err(ProgramError::InsufficientFunds.into());
        }
        if transfer_amount == 0 {
            transfer_amount = current_balance - rent_exempt_minimum;
        }
        // deduct amount
        **from.try_borrow_mut_lamports()? -= transfer_amount;
        **to.try_borrow_mut_lamports()? += transfer_amount;
        return Ok(());
    } else {
        if amount == 0 {
            return Ok(());
        }
        if from.lamports() < amount {
            return Err(ProgramError::InsufficientFunds.into());
        }
        let cpi_context = CpiContext::new(system_program, Transfer { from, to });
        return transfer(cpi_context, amount);
    }
}

pub(crate) fn _realloc_packet_account<'info>(
    new_len: usize,
    packet_account: AccountInfo<'info>,
    payer: AccountInfo<'info>,
    system_program: AccountInfo<'info>,
) -> Result<(), Error> {
    // Calculate the minimum balance required for the new size
    let rent = Rent::get()?;
    let required_size = new_len as usize; // the size you want to allocate
    let minimum_balance = rent.minimum_balance(required_size);
    // Check if the account has enough balance for rent
    if packet_account.lamports() < minimum_balance {
        // transfer funds from the signer to the packet account
        let amount_to_transfer = minimum_balance - packet_account.lamports();
        _transfer_native_from(
            system_program,
            payer,
            packet_account.clone(),
            amount_to_transfer,
            false,
        )?;
    } else if packet_account.lamports() > minimum_balance {
        // transfer excess funs from the account to signer
        let amount_to_transfer = packet_account.lamports() - minimum_balance;
        **packet_account.try_borrow_mut_lamports()? -= amount_to_transfer;
        **payer.try_borrow_mut_lamports()? += amount_to_transfer;
    }
    packet_account.realloc(new_len, true)?;
    Ok(())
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
    if amount > MAX_TRANSFER_SIZE || amount == 0 {
        return Err(AssetForwarderError::AmountToLargeOrZero.into());
    }
    Ok(())
}

pub(crate) fn _should_wsol(mint: Pubkey) -> Result<(), Error> {
    if mint != Pubkey::from_str("So11111111111111111111111111111111111111112").unwrap() {
        return Err(AssetForwarderError::NotWrappedNative.into());
    }
    Ok(())
}
