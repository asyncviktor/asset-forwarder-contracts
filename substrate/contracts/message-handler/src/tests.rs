/// Unit tests in Rust are normally defined within such a `#[cfg(test)]`
/// module and test functions are marked with a `#[test]` attribute.
/// The below code is technically just normal Rust code.
#[cfg(test)]
mod tests {
    /// Imports all the definitions from the outer scope so we can use them here.
    use crate::user::{TransferStruct, User};

    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    use scale::Encode;

    /// We test if the default constructor does its job.
    #[ink::test]
    fn default_works() {
        let router_bridge_address: InkString =
            InkString::from("router10emt4hxmeyr8mjxayyt8huelzd7fpntmly8vus5puelqde6kn8xqcqa30g");
        let mut user: User = User::new([0; 32].into(), router_bridge_address.clone());

        let transfer_info: TransferStruct = TransferStruct {
            amount: 12,
            owner: InkString::from("owner1"),
        };
        let mut paylaod: InkVec<u8> = InkVec::new();
        transfer_info.encode_to(&mut paylaod);
        println!("{:?}", hex::encode(paylaod.clone()));
        user.handle_request_from_router(router_bridge_address, paylaod);

        assert_eq!(user.get_balance(InkString::from("owner1")), 12);
        assert_eq!(user.get_balance(InkString::from(r#"owner2"#)), 0);
    }
}
