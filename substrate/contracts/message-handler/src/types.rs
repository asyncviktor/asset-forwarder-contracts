pub mod types {
    use ink::prelude::string::String as InkString;
    use ink::prelude::vec::Vec as InkVec;
    pub type Bytes20 = [u8; 20];
    pub type Bytes32 = [u8; 32];
    pub type Bytes = InkVec<u8>;

    /// The Gateway result type.
    pub type Result<T> = core::result::Result<T, Error>;

    /// The Gateway error types.
    #[derive(Debug)]
    #[ink::scale_derive(Encode, Decode, TypeInfo)]
    pub enum Error {
        GenericError(InkString),
        OnlyAdmin(),
    }
}
