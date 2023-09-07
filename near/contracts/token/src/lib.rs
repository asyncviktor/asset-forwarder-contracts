/*!
Fungible Token implementation with JSON serialization.
NOTES:
  - The maximum balance value is limited by U128 (2**128 - 1).
  - JSON calls should pass U128 as a base-10 string. E.g. "100".
  - The contract optimizes the inner trie structure by hashing account IDs. It will prevent some
    abuse of deep tries. Shouldn't be an issue, once NEAR clients implement full hashing of keys.
  - The contract tracks the change in storage before and after the call. If the storage increases,
    the contract requires the caller of the contract to attach enough deposit to the function call
    to cover the storage cost.
    This is done to prevent a denial of service attack on the contract by taking all available storage.
    If the storage decreases, the contract will issue a refund for the cost of the released storage.
    The unused tokens from the attached deposit are also refunded, so it's safe to
    attach more deposit than required.
  - To prevent the deployed contract from being modified or deleted, it should not have any access
    keys on its account.
*/
use near_contract_standards::fungible_token::metadata::{
    FungibleTokenMetadata, FungibleTokenMetadataProvider,
};
use near_contract_standards::fungible_token::FungibleToken;
use near_sdk::borsh::{self, BorshDeserialize, BorshSerialize};
use near_sdk::collections::LazyOption;
use near_sdk::json_types::U128;
use near_sdk::{
    assert_one_yocto, env, log, near_bindgen, AccountId, Balance, PanicOnDefault, Promise,
    PromiseOrValue,
};

pub const CONTRACT_VERSION: &str = "1.0.0";
pub const CONTRACT_NAME: &str = "lp_token";

#[near_bindgen]
#[derive(BorshDeserialize, BorshSerialize, PanicOnDefault)]
pub struct Token {
    owner: AccountId,
    token: FungibleToken,
    metadata: LazyOption<FungibleTokenMetadata>,
}

#[near_bindgen]
impl Token {
    /// Initializes the contract with the given total supply owned by the given `owner_id` with
    /// the given fungible token metadata.
    #[init]
    pub fn new(name: String, symbol: String, decimals: u8) -> Self {
        assert!(!env::state_exists(), "Already initialized");

        let ft_metadata = FungibleTokenMetadata {
            spec: "ft-1.0.0".to_string(),
            name,
            symbol,
            icon: None,
            reference: None,
            reference_hash: None,
            decimals,
        };

        ft_metadata.assert_valid();
        let mut this: Token = Self {
            owner: env::predecessor_account_id(),
            token: FungibleToken::new(b"a".to_vec()),
            metadata: LazyOption::new(b"m".to_vec(), Some(&ft_metadata)),
        };

        this.token
            .internal_register_account(&env::predecessor_account_id());

        this
    }

    fn on_account_closed(&mut self, account_id: AccountId, balance: Balance) {
        log!("Closed @{} with {}", account_id, balance);
    }

    fn on_tokens_burned(&mut self, account_id: AccountId, amount: Balance) {
        log!("Account @{} burned {}", account_id, amount);
    }

    pub fn set_owner(&mut self, owner: String) {
        if env::predecessor_account_id() != self.owner.clone() {
            env::panic_str("Only owner");
        }

        self.owner = owner.parse().unwrap();
    }

    pub fn get_owner(&self) -> AccountId {
        self.owner.clone()
    }

    // TODO: remove this in production
    pub fn owner_mint(&mut self, account: AccountId, amount: U128) -> bool {
        if env::predecessor_account_id() != self.owner.clone() {
            env::panic_str("only owner");
        }
        self.token.internal_deposit(&account, amount.into());
        (near_contract_standards::fungible_token::events::FtMint {
            owner_id: &account,
            amount: &amount,
            memo: Some("Initial tokens supply is minted"),
        })
        .emit();

        true
    }

    #[payable]
    pub fn register(&mut self, account: AccountId) -> bool {
        assert_one_yocto();
        self.token.internal_register_account(&account);
        true
    }

    pub fn is_registered(&self, account: AccountId) -> bool {
        self.token.accounts.contains_key(&account)
    }

    //TODO: this function should be needed or not?
    pub fn withdraw_native(&mut self, recipient: AccountId) -> Promise {
        if env::predecessor_account_id() != self.owner {
            env::panic_str("Only owner");
        }

        let balance: u128 = env::account_balance() - Self::total_storage_cost();
        Promise::new(recipient).transfer(balance)
    }

    pub fn total_storage_cost() -> u128 {
        u128::from(env::storage_usage()) * env::storage_byte_cost()
    }
}

near_contract_standards::impl_fungible_token_core!(Token, token, on_tokens_burned);
near_contract_standards::impl_fungible_token_storage!(Token, token, on_account_closed);

#[near_bindgen]
impl FungibleTokenMetadataProvider for Token {
    fn ft_metadata(&self) -> FungibleTokenMetadata {
        self.metadata.get().unwrap()
    }
}
