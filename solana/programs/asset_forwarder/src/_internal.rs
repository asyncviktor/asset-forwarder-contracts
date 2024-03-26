use crate::state::AssetForwarderAccount;
use crate::{
    AssetForwarderError, Bytes32, PausableError, AUTHORITY, MAX_TRANSFER_SIZE, NATIVE_TOKEN,
};
use anchor_lang::accounts::account::Account;
use anchor_lang::error;
use anchor_lang::require_eq;
use anchor_lang::{
    accounts::signer::Signer,
    context::CpiContext,
    error::Error,
    solana_program::{account_info::AccountInfo, pubkey::Pubkey},
    system_program::{transfer, Transfer},
    ToAccountInfo,
};
use anchor_spl::token_2022::transfer_checked;
use anchor_spl::token_interface::TransferChecked;
use sha3::{Digest, Keccak256};

pub fn _is_native(token: Pubkey) -> bool {
    return token == NATIVE_TOKEN.into();
}

pub fn _keccak256(input: &Vec<u8>) -> Bytes32 {
    let mut hasher = Keccak256::new();
    hasher.update(input);
    let result = hasher.finalize();
    result.into()
}

/// internal function which convert string address to AccountId
pub fn _get_pub_key_from_str(mut str_account: &str) -> Result<Pubkey, Error> {
    if str_account.starts_with("0x") {
        str_account = &str_account[2..];
    }
    let bytes = hex::decode(str_account).unwrap();
    let res = TryInto::<[u8; 32]>::try_into(bytes);
    if res.is_err() {
        return Err(AssetForwarderError::AddressFromStrError.into());
    }
    Ok(Pubkey::from(res.unwrap()))
}

/// internal function which converts account to string
pub fn _get_str_from_account_id(account_id: &Pubkey) -> String {
    hex::encode(account_id)
}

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
    let binding = [AUTHORITY, &[authority_bump]];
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

pub fn _transfer_native_from<'info>(
    system_program: AccountInfo<'info>,
    from: AccountInfo<'info>,
    to: AccountInfo<'info>,
    amount: u64,
    is_from_pda: bool,
) -> Result<(), Error> {
    if from.lamports() < amount {
        return Err(AssetForwarderError::InsufficientFee.into());
    }
    if is_from_pda {
        // from pda
        **from.try_borrow_mut_lamports()? -= amount;
        **to.try_borrow_mut_lamports()? += amount;
        return Ok(());
    } else {
        let cpi_context = CpiContext::new(system_program, Transfer { from, to });
        return transfer(cpi_context, amount);
    }
}

////////////////////////////////////////////////////////////////////////////////////////
/// Pausable
////////////////////////////////////////////////////////////////////////////////////////

pub fn _when_not_pause(dapp_acc: &Account<'_, AssetForwarderAccount>) -> Result<(), Error> {
    if dapp_acc.paused {
        return Err(PausableError::Paused.into());
    }
    Ok(())
}

pub fn _when_pause(dapp_acc: &Account<'_, AssetForwarderAccount>) -> Result<(), Error> {
    if !dapp_acc.paused {
        return Err(PausableError::Paused.into());
    }
    Ok(())
}

pub fn _is_in_limit(amount: u64) -> Result<(), Error> {
    if amount > MAX_TRANSFER_SIZE {
        return Err(AssetForwarderError::AmountToLarge.into());
    }
    Ok(())
}
