pub mod helper {
    use crate::types::types::Result;
    use ink::prelude::vec;
    use ink::prelude::vec::Vec as InkVec;
    use ink::{
        env::{
            call::{build_call, ExecutionInput, Selector},
            DefaultEnvironment,
        },
        primitives::AccountId,
    };

    const HANDLE_MESSAGE_SELECTOR: [u8; 4] = [211, 177, 220, 236]; // 0xd3b1dcec;

    //    https://github.com/w3f/PSPs/blob/master/PSPs/psp-22.md
    const TRANSFER_FROM_SELECTOR: [u8; 4] = [84, 179, 199, 110]; // 0x54b3c76e;
    const BALANCE_OF_SELECTOR: [u8; 4] = [101, 104, 56, 47]; // 0x6568382f;
    const APPROVE_SELECTOR: [u8; 4] = [178, 15, 27, 189]; // 0xb20f1bbd
    const TRANSFER_SELECTOR: [u8; 4] = [219, 32, 249, 245]; //0xdb20f9f5

    #[allow(dead_code)]
    pub(crate) fn balance_of(token: AccountId, address: AccountId) -> u128 {
        build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::from(BALANCE_OF_SELECTOR))
                    .push_arg::<&AccountId>(&address),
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
        data: &[u8],
    ) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::from(TRANSFER_FROM_SELECTOR))
                    .push_arg::<&AccountId>(&from)
                    .push_arg::<&AccountId>(&to)
                    .push_arg::<u128>(amount)
                    .push_arg::<&[u8]>(data),
            )
            .returns::<()>()
            .invoke())
    }

    #[allow(dead_code)]
    pub(crate) fn approve(token: AccountId, to: AccountId, amount: u128) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::from(APPROVE_SELECTOR))
                    .push_arg::<&AccountId>(&to)
                    .push_arg::<u128>(amount),
            )
            .returns::<()>()
            .invoke())
    }

    #[allow(dead_code)]
    pub(crate) fn transfer(
        token: AccountId,
        to: AccountId,
        amount: u128,
        data: &[u8],
    ) -> Result<()> {
        Ok(build_call::<DefaultEnvironment>()
            .call(token)
            .exec_input(
                ExecutionInput::new(Selector::from(TRANSFER_SELECTOR))
                    .push_arg::<&AccountId>(&to)
                    .push_arg::<u128>(amount)
                    .push_arg::<&[u8]>(data),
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
                ExecutionInput::new(Selector::from(HANDLE_MESSAGE_SELECTOR))
                    .push_arg::<&AccountId>(&dest_token)
                    .push_arg::<u128>(amount)
                    .push_arg::<&InkVec<u8>>(&message),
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
}
