pub mod helper {
    use crate::types::types::{Bytes, Bytes32, Result};
    use ink::prelude::string::String as InkString;
    use ink::prelude::vec;
    use ink::prelude::vec::Vec as InkVec;
    use ink::{
        env::{
            call::{build_call, ExecutionInput, Selector},
            DefaultEnvironment,
        },
        primitives::AccountId,
    };

    const CALL_I_DEPOSIT_SELECTOR: [u8; 4] = [184, 46, 183, 117]; // 0xb82eb775
    const CALL_I_DEPOSIT_WITH_MESSAGE_SELECTOR: [u8; 4] = [141, 243, 193, 75]; // 0x8df3c14b

    #[derive(Debug, scale::Encode, scale::Decode)]
    #[cfg_attr(feature = "std", derive(scale_info::TypeInfo))]
    pub struct DepositData {
        pub partner_id: u128,
        pub amount: u128,
        pub dest_amount: u128,
        pub src_token: AccountId,
        pub refund_recipient: AccountId,
        pub dest_chain_id_bytes: Bytes32,
    }

    pub(crate) fn call_i_deposit(
        handler_acc_id: AccountId,
        deposit_data: DepositData,
        dst_token: Bytes,
        recipient: Bytes,
        transferred_value: u128,
    ) -> Result<u128> {
        Ok(build_call::<DefaultEnvironment>()
            .call(handler_acc_id)
            .transferred_value(transferred_value)
            .exec_input(
                ExecutionInput::new(Selector::from(CALL_I_DEPOSIT_SELECTOR))
                    .push_arg::<&DepositData>(&deposit_data)
                    .push_arg::<&Bytes>(&dst_token)
                    .push_arg::<&Bytes>(&recipient),
            )
            .returns::<u128>()
            .invoke())
    }

    pub(crate) fn call_i_deposit_message(
        handler_acc_id: AccountId,
        deposit_data: DepositData,
        dst_token: Bytes,
        recipient: Bytes,
        message: Bytes,
        transferred_value: u128,
    ) -> Result<u128> {
        Ok(build_call::<DefaultEnvironment>()
            .call(handler_acc_id)
            .transferred_value(transferred_value)
            .exec_input(
                ExecutionInput::new(Selector::from(CALL_I_DEPOSIT_WITH_MESSAGE_SELECTOR))
                    .push_arg::<&DepositData>(&deposit_data)
                    .push_arg::<&Bytes>(&dst_token)
                    .push_arg::<&Bytes>(&recipient)
                    .push_arg::<&Bytes>(&message),
            )
            .returns::<u128>()
            .invoke())
    }
}
