use near_sdk::borsh::{self, BorshDeserialize, BorshSerialize};
use near_sdk::json_types::U128;
use near_sdk::{env, near_bindgen, AccountId, PanicOnDefault};

pub const CONTRACT_VERSION: &str = "1.0.0";
pub const CONTRACT_NAME: &str = "interactor";

#[near_bindgen]
#[derive(BorshDeserialize, BorshSerialize, PanicOnDefault)]
pub struct Interactor {
    pub owner: AccountId,
}

#[near_bindgen]
impl Interactor {
    /// Initializes the contract with the given total supply owned by the given `owner_id` with
    /// the given fungible token metadata.
    #[init]
    pub fn new() -> Self {
        assert!(!env::state_exists(), "Already initialized");
        let this: Interactor = Self {
            owner: env::predecessor_account_id(),
        };
        this
    }

    pub fn get_owner(self) -> AccountId {
        return self.owner;
    }

    pub fn handle_voyager_message(
        &mut self,
        token_sent: AccountId,
        amount: U128,
        message: Vec<u8>,
    ) -> Vec<u8> {
        env::log_str(&format!("{:?} : {:?} : {:?}", token_sent, amount, message));
        return vec![];
    }
}
