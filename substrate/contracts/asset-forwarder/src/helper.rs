pub mod helper {
    use ink::prelude::vec;
    use ink::prelude::vec::Vec;
    use ink::{
        env::{
            call::{build_call, ExecutionInput, Selector},
            DefaultEnvironment,
        },
        primitives::AccountId,
    };

    const HANDLE_MESSAGE_SELECTOR: [u8; 4] = [211, 177, 220, 236]; // 0xd3b1dcec;

    #[allow(dead_code)]
    pub(crate) fn call_handle_message(
        callee: AccountId,
        dest_token: AccountId,
        amount: u128,
        message: Vec<u8>,
    ) -> (bool, Vec<u8>) {
        let res = build_call::<DefaultEnvironment>()
            .call_v1(callee)
            .exec_input(
                ExecutionInput::new(Selector::from(HANDLE_MESSAGE_SELECTOR))
                    .push_arg::<&AccountId>(&dest_token)
                    .push_arg::<u128>(amount)
                    .push_arg::<&Vec<u8>>(&message),
            )
            .returns::<Vec<u8>>()
            .try_invoke();
        let mut exec_flag = false;
        let mut exec_data: Vec<u8> = vec![];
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
