use std::collections::HashMap;

use near_sdk::borsh::{self, BorshDeserialize, BorshSerialize};
use near_sdk::json_types::U128;

use near_sdk::{env, ext_contract, near_bindgen, require, AccountId, Gas, PanicOnDefault};
use router_wasm_bindings::ethabi::{decode, ParamType, Token as RToken};

pub const CONTRACT_VERSION: &str = "1.0.0";
pub const CONTRACT_NAME: &str = "message-handler";

#[ext_contract(token)]
trait Token {
    fn ft_transfer(&self, receiver_id: AccountId, amount: U128, memo: Option<String>);
}

const GAS_FOR_HANDLE_MESSAGE: Gas = Gas(10_000_000_000_000);

#[near_bindgen]
#[derive(BorshDeserialize, BorshSerialize, PanicOnDefault)]
pub struct MessageHandler {
    pub owner: AccountId,
    pub recent_message: String,
    pub token_amount_mp: HashMap<AccountId, U128>,
    pub gateway: AccountId,
}

#[near_bindgen]
impl MessageHandler {
    /// Initializes the contract with the given total supply owned by the given `owner_id` with
    /// the given fungible token metadata.
    #[private]
    #[init]
    pub fn new(gateway: AccountId) -> Self {
        assert!(!env::state_exists(), "Already initialized");
        let this: MessageHandler = Self {
            owner: env::predecessor_account_id(),
            recent_message: String::from("Just Landed!!"),
            token_amount_mp: HashMap::new(),
            gateway,
        };
        this
    }

    pub fn update_gateway(&mut self, new_gateway: AccountId) -> bool {
        require!(self.owner == env::predecessor_account_id(), "only owner");
        self.gateway = new_gateway;
        return true;
    }

    pub fn get_owner(self) -> AccountId {
        return self.owner;
    }

    pub fn get_recent_message(self) -> String {
        return self.recent_message;
    }

    pub fn get_amount(self, token: AccountId) -> U128 {
        let res = self.token_amount_mp.get(&token);
        if res.is_none() {
            return U128::from(0u128);
        }
        return *res.unwrap();
    }

    pub fn handle_message(
        &mut self,
        token_sent: AccountId,
        amount: U128,
        message: Vec<u8>,
    ) -> Vec<u8> {
        require!(
            env::predecessor_account_id() == self.gateway,
            "only gateway"
        );
        require!(
            env::prepaid_gas() >= GAS_FOR_HANDLE_MESSAGE,
            format!(
                "handle_message: more gas is required, passed: {} || min required: {}",
                env::prepaid_gas().0,
                GAS_FOR_HANDLE_MESSAGE.0
            )
        );

        let decoded: Vec<RToken> = decode(&[ParamType::String], &message)
            .expect("message_handler: could not decode message");
        self.recent_message = decoded[0].to_string();
        env::log_str(&format!("{:?} : {:?} : {:?}", token_sent, amount, message));
        let mut added_amount = amount;
        let res = self.token_amount_mp.get(&token_sent);
        if res.is_some() {
            added_amount = U128::from(u128::from(added_amount) + u128::from(*res.unwrap()));
        }
        self.token_amount_mp
            .insert(token_sent.clone(), added_amount);

        vec![]
    }
}
