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

    #[allow(dead_code)]
    pub(crate) fn balance_of(token: AccountId, address: AccountId) -> u128 {
        build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("balance_of")))
                    .push_arg(address),
            )
            .returns::<u128>()
            .invoke()
    }

    #[allow(dead_code)]
    pub(crate) fn transfer_from(
        token: AccountId,
        from: AccountId,
        to: AccountId,
        amount: u128,
    ) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("transfer_from")))
                    .push_arg(from)
                    .push_arg(to)
                    .push_arg(amount),
            )
            .returns::<()>()
            .invoke())
    }

    #[allow(dead_code)]
    pub(crate) fn approve(token: AccountId, to: AccountId, amount: u128) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("approve")))
                    .push_arg(to)
                    .push_arg(amount),
            )
            .returns::<()>()
            .invoke())
    }

    #[allow(dead_code)]
    pub(crate) fn transfer(token: AccountId, to: AccountId, amount: u128) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("transfer")))
                    .push_arg(to)
                    .push_arg(amount),
            )
            .returns::<()>()
            .invoke())
    }

    #[allow(dead_code)]
    pub(crate) fn mint(token: AccountId, to: AccountId, amount: u128) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("mint")))
                    .push_arg(to)
                    .push_arg(amount),
            )
            .returns::<()>()
            .invoke())
    }

    #[allow(dead_code)]
    pub(crate) fn burn(token: AccountId, amount: u128) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("burn"))).push_arg(amount),
            )
            .returns::<()>()
            .invoke())
    }

    #[allow(dead_code)]
    pub(crate) fn burn_from(token: AccountId, from: AccountId, amount: u128) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("burn_from")))
                    .push_arg(from)
                    .push_arg(amount),
            )
            .returns::<()>()
            .invoke())
    }

    #[allow(dead_code)]
    pub(crate) fn call_handle_message(
        callee: AccountId,
        dest_token: AccountId,
        amount: u128,
        message: InkVec<u8>,
    ) -> (bool, InkVec<u8>) {
        let res = build_call::<DefaultEnvironment>()
            .call(callee)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("handle_message")))
                    .push_arg(dest_token)
                    .push_arg(amount)
                    .push_arg(message),
            )
            .returns::<InkVec<u8>>()
            .try_invoke();
        let mut exec_flag = false;
        let mut exec_data: InkVec<u8> = vec![];
        if res.is_ok() {
            exec_flag = true;
            let res = res.unwrap();
            if res.is_ok() {
                exec_data = res.unwrap();
            }
        }
        (exec_flag, exec_data)
    }

    #[allow(dead_code)]
    pub(crate) fn call_i_receive(
        handler_acc_id: AccountId,
        request_sender: InkString,
        packet: InkVec<u8>,
        src_chain_id: InkString,
    ) -> (bool, InkVec<u8>) {
        let res = build_call::<DefaultEnvironment>()
            .call(handler_acc_id)
            .exec_input(
                ExecutionInput::new(Selector::new(ink::selector_bytes!("i_receive")))
                    .push_arg(request_sender)
                    .push_arg(packet)
                    .push_arg(src_chain_id),
            )
            .returns::<InkVec<u8>>()
            .try_invoke();
        let mut exec_flag = false;
        let mut exec_data: InkVec<u8> = vec![];
        if res.is_ok() {
            exec_flag = true;
            let res = res.unwrap();
            if res.is_ok() {
                exec_data = res.unwrap();
            }
        }
        (exec_flag, exec_data)
    }

    #[allow(dead_code)]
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
                ExecutionInput::new(Selector::new(ink::selector_bytes!("i_deposit")))
                    .push_arg(deposit_data)
                    .push_arg(dst_token)
                    .push_arg(recipient),
            )
            .returns::<u128>()
            .invoke())
    }

    #[allow(dead_code)]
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
                ExecutionInput::new(Selector::new(ink::selector_bytes!("i_deposit_message")))
                    .push_arg(deposit_data)
                    .push_arg(dst_token)
                    .push_arg(recipient)
                    .push_arg(message),
            )
            .returns::<u128>()
            .invoke())
    }
}
