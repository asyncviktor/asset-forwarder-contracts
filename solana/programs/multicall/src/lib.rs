use anchor_lang::{
    prelude::*,
    solana_program::{instruction::Instruction, program::invoke},
};

declare_id!("MuLLdTqUdKztWJ1isGMV92W2QvmEmzs9WTJjhZe4QdK");

#[program]
pub mod multicall {
    use super::*;

    pub fn multicall(
        ctx: Context<Multicall>,
        instructions: Vec<MulticallInstruction>,
    ) -> Result<()> {
        let mut current_account_index = 0;
        for instruction in instructions.iter() {
            let account_infos =
                &ctx.remaining_accounts[current_account_index..instruction.to as usize];

            _invoke(
                account_infos,
                instruction.program_id,
                instruction.data.clone(),
            )?;
            current_account_index = instruction.to as usize;
        }
        Ok(())
    }

    pub fn multicall_with_packet_account(
        ctx: Context<MulticallWithPacket>,
        offset: Option<u32>,
    ) -> Result<()> {
        let packet_account_info = &ctx.accounts.packet_account.to_account_info();
        let mut offset = if offset.is_some() {
            offset.unwrap() as usize
        } else {
            33
        };
        let start_offset = offset;
        let ninstructions = u32::from_le_bytes(
            _get_packet_slice(packet_account_info, start_offset, offset, offset + 4)?
                .try_into()
                .unwrap(),
        ) as usize;
        offset += 4;

        let mut current_account_index = 0;
        for _ in 0..ninstructions {
            let program_id = Pubkey::new_from_array(
                _get_packet_slice(packet_account_info, start_offset, offset, offset + 32)?
                    .try_into()
                    .unwrap(),
            );
            offset += 32;
            let to = u32::from_le_bytes(
                _get_packet_slice(packet_account_info, start_offset, offset, offset + 4)?
                    .try_into()
                    .unwrap(),
            ) as usize;
            offset += 4;
            let data_len = u32::from_le_bytes(
                _get_packet_slice(packet_account_info, start_offset, offset, offset + 4)?
                    .try_into()
                    .unwrap(),
            ) as usize;
            offset += 4;

            _invoke(
                &ctx.remaining_accounts[current_account_index..to],
                program_id,
                _get_packet_slice(packet_account_info, start_offset, offset, offset + data_len)?
                    .try_into()
                    .unwrap(),
            )?;
            current_account_index = to;
        }
        Ok(())
    }
}

#[derive(Accounts)]
pub struct Multicall {}

#[derive(Accounts)]
pub struct MulticallWithPacket<'info> {
    ///CHECK: loading not required
    #[account()]
    pub packet_account: UncheckedAccount<'info>,
}

#[derive(AnchorSerialize, AnchorDeserialize)]
pub struct MulticallInstruction {
    pub program_id: Pubkey,
    pub to: u32,
    pub data: Vec<u8>,
}

fn _invoke<'info>(
    account_infos: &[AccountInfo<'info>],
    program_id: Pubkey,
    data: Vec<u8>,
) -> Result<()> {
    let mut accounts: Vec<AccountMeta> = Vec::with_capacity(4 + account_infos.len());
    for account_info in account_infos.iter() {
        if account_info.is_writable {
            accounts.push(AccountMeta::new(*account_info.key, account_info.is_signer));
        } else {
            accounts.push(AccountMeta::new_readonly(
                *account_info.key,
                account_info.is_signer,
            ));
        }
    }
    invoke(
        &Instruction {
            program_id,
            accounts,
            data,
        },
        account_infos,
    )?;
    Ok(())
}

fn _get_packet_slice<'info>(
    acc: &AccountInfo<'info>,
    start_offset: usize,
    from: usize,
    to: usize,
) -> Result<Vec<u8>> {
    Ok(acc.try_borrow_data()?[start_offset + 4 + from..start_offset + 4 + to].to_vec())
}
