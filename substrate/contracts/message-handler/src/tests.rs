/// Unit tests in Rust are normally defined within such a `#[cfg(test)]`
/// module and test functions are marked with a `#[test]` attribute.
/// The below code is technically just normal Rust code.
#[cfg(test)]
mod tests {
    use crate::message_handler::MessageHandler;

    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    use scale::Encode;

    /// We test if the default constructor does its job.
    #[ink::test]
    fn default_works() {}
}
