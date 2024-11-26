use anchor_lang::prelude::*;

#[account]
#[derive(Default, InitSpace)]
pub struct AssetForwarderAccount {
    // chain_id of this chain
    #[max_len(50)]
    pub chain_id: String, // size: 4 + 40 = 44 // max length 30
    // keccak256(bytes(router_middleware_address))
    pub router_middleware_base: [u8; 32],
    // address of gateway contract on this chain
    pub gateway_authority: Pubkey,
    // deposit nonce counter
    pub deposit_nonce: u128,
    // bool suggesting if the contract is paused
    pub paused: bool,
    pub authority_bump: u8,
    pub self_bump: u8,
}

#[account]
#[derive(InitSpace)]
pub struct EmptyAccount {}

pub struct PacketAccount<'a, 'info: 'a> {
    pub data: &'a mut AccountInfo<'info>, // RefMut<'a, &'info mut [u8]>,
}

#[account(zero_copy)]
#[derive(InitSpace)]
#[repr(C)]
pub struct IRelayMessageExecution {
    pub creator: Pubkey, // to avoid misue of account creator args
    pub packet_pub_key: Pubkey,
    pub handler_program_pub_key: Pubkey,
    pub handler_account_pub_key: Pubkey,
    pub recipient: Pubkey,
    pub dst_token: Pubkey,
    pub msg_hash: [u8; 32],
    pub forwarder_router_address: [u8; 20],
    pub decimals: u8, // 0 in case of

    // pub src_chain_id: [u8; 32],
    // pub amount: u64,
    // pub deposit_id: u128,
    pub args: [u8; 56],
    // len + accounts
    pub remaining_accounts_pub_keys: [u8; 2053], // 4: (length) + 64 * 32 accounts
}

#[account]
#[derive(InitSpace)]
pub struct UserAccount {
    pub bump: u8,
}

#[account]
#[derive(InitSpace)]
pub struct UserTokenAccount {
    pub bump: u8,
}
