use anchor_lang::{
    prelude::*,
    solana_program::{instruction::Instruction, program::invoke},
};
use asset_forwarder::PacketAccount;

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
        let mut offset = if offset.is_some() {
            offset.unwrap() as usize
        } else {
            33
        };
        let packet_account = &ctx.accounts.packet_account.load()?;
        let _ = packet_account.packet_len();
        offset += 4;
        let ninstructions = u32::from_le_bytes(
            packet_account
                .get_packet_slice(offset, offset + 4)
                .try_into()
                .unwrap(),
        ) as usize;
        offset += 4;

        let mut current_account_index = 0;
        for _ in 0..ninstructions {
            let program_id = Pubkey::new_from_array(
                packet_account
                    .get_packet_slice(offset, offset + 32)
                    .try_into()
                    .unwrap(),
            );
            offset += 32;
            let to = u32::from_le_bytes(
                packet_account
                    .get_packet_slice(offset, offset + 4)
                    .try_into()
                    .unwrap(),
            ) as usize;
            offset += 4;
            let data_len = u32::from_le_bytes(
                packet_account
                    .get_packet_slice(offset, offset + 4)
                    .try_into()
                    .unwrap(),
            ) as usize;
            offset += 4;

            _invoke(
                &ctx.remaining_accounts[current_account_index..to],
                program_id,
                packet_account
                    .get_packet_slice(offset, offset + data_len)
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
    #[account()]
    pub packet_account: AccountLoader<'info, PacketAccount>,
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
