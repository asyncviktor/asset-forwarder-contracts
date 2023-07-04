use near_sdk::{ext_contract, json_types::U128, AccountId};

#[ext_contract(token)]
trait Token {
    fn ft_transfer(&self, receiver_id: AccountId, amount: U128, memo: Option<String>);
}
