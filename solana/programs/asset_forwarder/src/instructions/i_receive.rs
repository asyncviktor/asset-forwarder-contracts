use crate::_internal::{_keccak256, _transfer_token_from_pda};
use crate::{AssetForwarderAccount, AssetForwarderError};
use crate::{PacketAccount, ASSET_FORWARDER};
use anchor_lang::prelude::*;

// While Passing List Of Accounts And Packet: Native Token Should At Last Else Exxecution Will Revert
// https://solana.stackexchange.com/questions/4481/error-processing-instruction-0-sum-of-account-balances-before-and-after-instruc
#[derive(Accounts)]
pub struct IReceive<'info> {
    #[account(mut, seeds=[ASSET_FORWARDER], bump = asset_forwarder_account.self_bump)]
    pub asset_forwarder_account: Box<Account<'info, AssetForwarderAccount>>,
    ///CHECK: loading not required
    #[account()]
    pub packet_account: UncheckedAccount<'info>,
    // it is passed so that asm contract can validate if it is signed by authorised program id
    #[account()]
    pub gateway_authority: Signer<'info>,
    pub system_program: Program<'info, System>,
}

pub(crate) fn handle<'info>(
    ctx: Context<'_, '_, '_, 'info, IReceive<'info>>,
    request_sender: String,
    _src_chain_id: String,
) -> Result<Vec<u8>> {
    // index 0: vault account
    let af_account = &ctx.accounts.asset_forwarder_account;
    if ctx.accounts.gateway_authority.key() != af_account.gateway_authority {
        return Err(AssetForwarderError::UnAuthorizedGateway.into());
    }
    if _keccak256(&request_sender.as_bytes().to_vec()) != af_account.router_middleware_base {
        return Err(AssetForwarderError::WrongRequestSender.into());
    }
    let packet_account = &mut ctx.accounts.packet_account;
    let packet_data = PacketAccount {
        data: &mut packet_account.to_account_info(),
    };
    let remaining_accounts = ctx.remaining_accounts;
    let mut idx = 0;
    let mut offset = 0;
    while idx < remaining_accounts.len() {
        let recipient_account = remaining_accounts[idx].to_account_info();
        let is_native = u8::from_le_bytes(
            packet_data
                .get_packet_slice(offset, offset + 1)?
                .try_into()
                .unwrap(),
        ) == 1;
        offset += 1;
        let amount = u64::from_le_bytes(
            packet_data
                .get_packet_slice(offset, offset + 8)?
                .try_into()
                .unwrap(),
        );
        offset += 8;
        if is_native {
            let asset_forwarder_info = af_account.to_account_info();
            if asset_forwarder_info.lamports() < amount {
                return Err(AssetForwarderError::InsufficientBalance.into());
            }
            **asset_forwarder_info.try_borrow_mut_lamports()? -= amount;
            **recipient_account
                .to_account_info()
                .try_borrow_mut_lamports()? += amount;
            idx += 1;
        } else {
            let token_program = remaining_accounts[idx + 1].to_account_info();
            let asset_forwarder_associate_token = remaining_accounts[idx + 2].to_account_info();
            let mint = remaining_accounts[idx + 3].to_account_info();
            let decimals = u8::from_le_bytes(
                packet_data
                    .get_packet_slice(offset, offset + 1)?
                    .try_into()
                    .unwrap(),
            );
            offset += 1;
            _transfer_token_from_pda(
                token_program.to_account_info(),
                asset_forwarder_associate_token.to_account_info(),
                recipient_account.to_account_info(),
                af_account.to_account_info(),
                af_account.self_bump,
                mint.to_account_info(),
                amount,
                decimals,
            )?;
            idx += 4;
        }
    }
    Ok(vec![])
}
