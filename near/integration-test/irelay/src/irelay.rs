use near_sdk::{
    borsh::{self, BorshDeserialize, BorshSerialize},
    env,
    json_types::U128,
    serde::{Deserialize, Serialize},
};
use near_workspaces::{network::Sandbox, sandbox, Account, AccountId, Contract, Worker};
use router_wasm_bindings::ethabi::{encode, ethereum_types::U256, Token};
use serde_json::json;
use std::str::FromStr;

const CHAIN_ID_VEC: [u8; 32] = [
    1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1,
    2,
];

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
struct RelayData {
    pub amount: U128,
    pub src_chain_id: Bytes32,
    pub deposit_id: U128,
    pub dest_token: AccountId,
    pub recipient: Vec<u8>,
    pub depositor: Vec<u8>,
}

#[derive(BorshSerialize, BorshDeserialize, Serialize, Deserialize, Clone, Debug, PartialEq)]
#[serde(rename_all = "snake_case")]
#[serde(crate = "near_sdk::serde")]
pub struct RelayDataMessage {
    pub amount: U128,
    pub src_chain_id: Bytes32,
    pub deposit_id: U128,
    pub dest_token: AccountId,
    pub recipient: Vec<u8>,
    pub depositor: Vec<u8>,
    pub message: Vec<u8>,
}

#[tokio::main]
pub async fn main() -> anyhow::Result<()> {
    let mut num_tests: u64 = 0;
    let worker: Worker<Sandbox> = sandbox().await?;

    let mut failed_tests: Vec<(String, anyhow::Error)> = vec![];

    println!("Started Integration Test For IRelay...");

    num_tests += 1;
    let t1 = test_i_relay(&worker).await;
    match t1 {
        Err(e) => {
            let name: String = String::from("test_i_relay");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t2 = cannot_relay_with_invalid_data(&worker).await;
    match t2 {
        Err(e) => {
            let name: String = String::from("cannot_relay_with_invalid_data");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t3 = cannot_relay_again(&worker).await;
    match t3 {
        Err(e) => {
            let name: String = String::from("cannot_relay_again");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t4 = cannot_relay_if_dest_token_is_not_relayed_token(&worker).await;
    match t4 {
        Err(e) => {
            let name: String = String::from("cannot_relay_if_dest_token_is_not_relayed_token");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t5 = test_i_relay_native(&worker).await;
    match t5 {
        Err(e) => {
            let name: String = String::from("test_i_relay_near");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t6 = cannot_relay_native_with_invalid_data(&worker).await;
    match t6 {
        Err(e) => {
            let name: String = String::from("cannot_relay_near_with_invalid_data");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t7 = cannot_relay_native_again(&worker).await;
    match t7 {
        Err(e) => {
            let name: String = String::from("cannot_relay_near_again");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t8 = cannot_relay_near_with_ft_address(&worker).await;
    match t8 {
        Err(e) => {
            let name: String = String::from("cannot_relay_near_with_ft_address");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t9 = test_irelay_message(&worker).await;
    match t9 {
        Err(e) => {
            let name: String = String::from("test_irelay_message");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t10 = test_irelay_message_native(&worker).await;
    match t10 {
        Err(e) => {
            let name: String = String::from("test_irelay_message_native");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    println!(
        "{} tests passed out of {}",
        num_tests - failed_tests.len() as u64,
        num_tests
    );

    for i in 0..failed_tests.len() {
        println!("");
        println!("Error in {}", failed_tests[i].0);
        println!("{:#?}", failed_tests[i].1);
        println!("");
    }

    Ok(())
}

async fn test_i_relay(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();
    let recipient_account: Account = worker.dev_create_account().await?;
    let initial_balance: u128 = 10_u128.pow(24);
    let token: Contract = deploy_token(
        worker,
        "USDC",
        "USDC",
        18,
        U128(initial_balance),
        root_account_id,
    )
    .await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;
    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![asset_forwarder.id(), recipient_account.id()],
    )
    .await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let amount = 1000000_u128;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let forwarder_address = "forwarder_address".to_string();
    let relay_data: RelayData = RelayData {
        amount: U128(amount),
        src_chain_id: Bytes32::from(CHAIN_ID_VEC),
        deposit_id: U128(12),
        dest_token: token.id().to_owned(),
        recipient,
        depositor,
    };
    let msg = get_irelay_payload(U128(4), relay_data.clone(), forwarder_address);
    let msg_hash: Bytes32 = get_msg_hash(relay_data, asset_forwarder.id().to_owned());

    let exec_record_before: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": asset_forwarder.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg)
        }))
        .gas(100000000000000)
        .deposit(1)
        .transact()
        .await?
        .unwrap();

    let exec_record_after: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    if exec_record_before.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_before is true"));
    }

    if !exec_record_after.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_after is false"));
    }

    println!("      Passed ✅ test_i_relay");

    Ok(())
}

async fn cannot_relay_with_invalid_data(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();

    let recipient_account: Account = worker.dev_create_account().await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;
    let initial_balance: u128 = 10_u128.pow(24);
    let token: Contract = deploy_token(
        worker,
        "USDC",
        "USDC",
        18,
        U128(initial_balance),
        root_account_id,
    )
    .await?;

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![asset_forwarder.id(), recipient_account.id()],
    )
    .await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;
    let amount: u128 = 1000000_u128;
    let tx_type: u64 = 2;
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let depositor_token: Token = Token::Bytes(depositor);

    let relay_data_token: Token = Token::Tuple(vec![depositor_token]);

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);
    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": asset_forwarder.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(1)
        .transact()
        .await?
        .unwrap();

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;

    if user_ft_balance_after != user_ft_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay successful but data was invalid"
        ));
    }

    println!("      Passed ✅ cannot_relay_with_invalid_data");

    Ok(())
}

async fn cannot_relay_again(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();
    let recipient_account: Account = worker.dev_create_account().await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;
    let initial_balance: u128 = 10_u128.pow(24);
    let token: Contract = deploy_token(
        worker,
        "USDC",
        "USDC",
        18,
        U128(initial_balance),
        root_account_id,
    )
    .await?;
    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![asset_forwarder.id(), recipient_account.id()],
    )
    .await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let amount = 1000000_u128;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let forwarder_address = "forwarder_address".to_string();
    let relay_data: RelayData = RelayData {
        amount: U128(amount),
        src_chain_id: Bytes32::from(CHAIN_ID_VEC),
        deposit_id: U128(12),
        dest_token: token.id().to_owned(),
        recipient,
        depositor,
    };
    let msg = get_irelay_payload(U128(4), relay_data.clone(), forwarder_address);
    let msg_hash: Bytes32 = get_msg_hash(relay_data, asset_forwarder.id().to_owned());

    let exec_record_before: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": asset_forwarder.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg.clone())
        }))
        .gas(100000000000000)
        .deposit(1)
        .transact()
        .await?
        .unwrap();

    let exec_record_after: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    if exec_record_before.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_before is true"));
    }

    if !exec_record_after.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_after is false"));
    }

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": asset_forwarder.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg)
        }))
        .gas(100000000000000)
        .deposit(1)
        .transact()
        .await?
        .unwrap();

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;

    if user_ft_balance_after != user_ft_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay successful but data was invalid"
        ));
    }

    println!("      Passed ✅ cannot_relay_again");

    Ok(())
}

async fn cannot_relay_if_dest_token_is_not_relayed_token(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();
    let recipient_account: Account = worker.dev_create_account().await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;
    let initial_balance: u128 = 10_u128.pow(24);
    let token: Contract = deploy_token(
        worker,
        "USDC",
        "USDC",
        18,
        U128(initial_balance),
        root_account_id,
    )
    .await?;
    let initial_balance: u128 = 10_u128.pow(24);
    let another_token: Contract = deploy_token(
        worker,
        "USDT",
        "USDT",
        18,
        U128(initial_balance),
        root_account_id,
    )
    .await?;

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![asset_forwarder.id(), recipient_account.id()],
    )
    .await?;
    register_all_involved_accounts_for_token(
        worker,
        &another_token,
        vec![asset_forwarder.id(), recipient_account.id()],
    )
    .await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;
    mint_token(
        worker,
        &another_token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let amount = 1000000_u128;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let forwarder_address = "forwarder_address".to_string();
    let relay_data: RelayData = RelayData {
        amount: U128(amount),
        src_chain_id: Bytes32::from(CHAIN_ID_VEC),
        deposit_id: U128(12),
        dest_token: token.id().to_owned(),
        recipient,
        depositor,
    };
    let msg = get_irelay_payload(U128(4), relay_data.clone(), forwarder_address);

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;

    root_account
        .call(another_token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": asset_forwarder.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg.clone())
        }))
        .gas(100000000000000)
        .deposit(1)
        .transact()
        .await?
        .unwrap();

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;

    if user_ft_balance_after != user_ft_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay successful but dest token was different than relayed token"
        ));
    }

    println!("      Passed ✅ cannot_relay_if_dest_token_is_not_relayed_token");

    Ok(())
}

async fn test_i_relay_native(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;

    let user_native_balance_before: u128 = get_near_balance(&root_account).await?;
    let asset_forwarder_native_balance_before: u128 =
        get_near_balance(&asset_forwarder.as_account()).await?;

    let amount = 1000000_u128;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let forwarder_address = "forwarder_address".to_string();
    let relay_data: RelayData = RelayData {
        amount: U128(amount),
        src_chain_id: Bytes32::from(CHAIN_ID_VEC),
        deposit_id: U128(12),
        dest_token: AccountId::from_str("native").unwrap(),
        recipient,
        depositor,
    };
    let msg = get_irelay_payload(U128(4), relay_data.clone(), forwarder_address);
    let msg_hash: Bytes32 = get_msg_hash(relay_data, asset_forwarder.id().to_owned());
    let exec_record_before: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg.clone())
        }))
        .gas(100000000000000)
        .deposit(amount)
        .transact()
        .await?
        .unwrap();

    let exec_record_after: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    let user_native_balance_after: u128 = get_near_balance(&root_account).await?;
    let asset_forwarder_native_balance_after: u128 =
        get_near_balance(&asset_forwarder.as_account()).await?;

    if exec_record_before.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_before is true"));
    }

    if !exec_record_after.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_after is false"));
    }

    if user_native_balance_after >= user_native_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near successful but user native balance increased"
        ));
    }

    if asset_forwarder_native_balance_before >= asset_forwarder_native_balance_after {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near successful but asset_forwarder native balance decreased"
        ));
    }

    println!("      Passed ✅ test_i_relay_near");
    Ok(())
}

async fn cannot_relay_native_with_invalid_data(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;

    let amount: u128 = 1000000_u128;
    let deposit_id: u64 = 1;
    let dest_token: String = "native".to_string();
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();

    let src_chain_id_bytes_token: Token = Token::FixedBytes(CHAIN_ID_VEC.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
    ]);
    let encoded_payload: Vec<u8> = encode(&[relay_data_token]);

    let res = root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload.clone())
        }))
        .gas(100000000000000)
        .deposit(amount)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near successful but data was invalid"
        ));
    }

    println!("      Passed ✅ cannot_relay_near_with_invalid_data");
    Ok(())
}

async fn cannot_relay_native_again(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;

    let amount = 1000000_u128;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let forwarder_address = "forwarder_address".to_string();
    let relay_data: RelayData = RelayData {
        amount: U128(amount),
        src_chain_id: Bytes32::from(CHAIN_ID_VEC),
        deposit_id: U128(12),
        dest_token: AccountId::from_str("native").unwrap(),
        recipient,
        depositor,
    };
    let msg = get_irelay_payload(U128(4), relay_data.clone(), forwarder_address);

    let res = root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg.clone())
        }))
        .gas(100000000000000)
        .deposit(amount)
        .transact()
        .await?;

    if res.is_failure() {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near failed for the first time"
        ));
    }

    let res = root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg.clone())
        }))
        .gas(100000000000000)
        .deposit(amount)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near successful but it was already relayed"
        ));
    }

    println!("      Passed ✅ cannot_relay_near_again");

    Ok(())
}

async fn cannot_relay_near_with_ft_address(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;

    let amount = 1000000_u128;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let forwarder_address = "forwarder_address".to_string();
    let relay_data: RelayData = RelayData {
        amount: U128(amount),
        src_chain_id: Bytes32::from(CHAIN_ID_VEC),
        deposit_id: U128(12),
        dest_token: AccountId::from_str("non-native").unwrap(),
        recipient,
        depositor,
    };
    let msg = get_irelay_payload(U128(4), relay_data.clone(), forwarder_address);
    let res = root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg.clone())
        }))
        .gas(100000000000000)
        .deposit(amount)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near successful but the token address was non-native"
        ));
    }

    println!("      Passed ✅ cannot_relay_near_with_ft_address");

    Ok(())
}

//utils
const ASSET_FORWARDER_WASM_FILEPATH: &str = "artifacts/asset_forwarder.wasm";
const TOKEN_WASM_FILEPATH: &str = "artifacts/token.wasm";
const MESSAGE_HANDLER_WASM_FILEPATH: &str = "artifacts/message_handler.wasm";

const CHAIN_ID: &str = "near-testnet";
const ROUTER_MIDDLEWARE_BASE: &str = "middleware";
const GATEWAY: &str = "gateway";

type Bytes32 = [u8; 32];

async fn get_near_balance(account: &Account) -> anyhow::Result<u128> {
    Ok(account.view_account().await?.balance)
}

async fn get_ft_balance(
    worker: &Worker<Sandbox>,
    token: &Contract,
    account_id: &AccountId,
) -> anyhow::Result<serde_json::Value> {
    let result: serde_json::Value = worker
        .view(token.id(), "ft_balance_of")
        .args_json(json!({ "account_id": account_id }))
        .await?
        .json()?;

    Ok(result)
}

async fn get_exec_record(
    worker: &Worker<Sandbox>,
    asset_forwarder: &Contract,
    msg_hash: [u8; 32],
) -> anyhow::Result<serde_json::Value> {
    let result: serde_json::Value = worker
        .view(asset_forwarder.id(), "get_execute_record")
        .args_json(json!({ "message_hash": msg_hash }))
        .await?
        .json()?;

    Ok(result)
}

async fn deploy_asset_forwarder(worker: &Worker<Sandbox>) -> anyhow::Result<Contract> {
    let root_account: Account = worker.root_account().unwrap();
    let asset_forwarder_wasm: Vec<u8> = std::fs::read(ASSET_FORWARDER_WASM_FILEPATH)?;

    let asset_forwarder_account: Account = worker.dev_create_account().await?;
    let asset_forwarder: Contract = asset_forwarder_account
        .deploy(&asset_forwarder_wasm)
        .await?
        .result;

    let asset_forwarder_initialization = root_account
        .call(asset_forwarder.id(), "new")
        .args_json(json!({
                "chain_id": CHAIN_ID,
                "router_middleware_base": ROUTER_MIDDLEWARE_BASE,
                "gateway": GATEWAY,
        }))
        .transact()
        .await?;

    if asset_forwarder_initialization.is_failure() {
        asset_forwarder_initialization.unwrap();
    }

    Ok(asset_forwarder)
}

async fn deploy_message_handler(
    worker: &Worker<Sandbox>,
    // gateway: &AccountId,
) -> anyhow::Result<Contract> {
    let root_account: Account = worker.root_account().unwrap();
    let message_handler_wasm: Vec<u8> = std::fs::read(MESSAGE_HANDLER_WASM_FILEPATH)?;

    let token_account: Account = worker.dev_create_account().await?;
    let message_handler: Contract = token_account.deploy(&message_handler_wasm).await?.result;

    let initialization = root_account
        .call(message_handler.id(), "new")
        .args_json(json!({ "gateway": "gateway" }))
        .transact()
        .await?;

    if initialization.is_failure() {
        initialization.unwrap();
    }

    Ok(message_handler)
}

async fn deploy_token(
    worker: &Worker<Sandbox>,
    token_name: &str,
    token_symbol: &str,
    token_decimals: u8,
    supply: U128,
    mint_to: &AccountId,
) -> anyhow::Result<Contract> {
    let root_account: Account = worker.root_account().unwrap();
    let token_wasm: Vec<u8> = std::fs::read(TOKEN_WASM_FILEPATH)?;

    let token_account: Account = worker.dev_create_account().await?;
    let token: Contract = token_account.deploy(&token_wasm).await?.result;

    let initialization = root_account
        .call(token.id(), "new")
        .args_json(json!({
                "name": token_name,
                "symbol": token_symbol,
                "decimals": token_decimals,
                "mint_to":mint_to,
                "supply":supply
        }))
        .transact()
        .await?;

    if initialization.is_failure() {
        initialization.unwrap();
    }

    Ok(token)
}

async fn mint_token(
    worker: &Worker<Sandbox>,
    token: &Contract,
    to: &AccountId,
    amount: String,
) -> anyhow::Result<()> {
    let root_account: Account = worker.root_account().unwrap();

    if root_account.id() != to {
        root_account
            .call(token.id(), "ft_transfer")
            .args_json(json!({
                "receiver_id": to,
                "amount": amount,
            }))
            .deposit(1)
            .transact()
            .await?
            .unwrap();
    }

    Ok(())
}

async fn register_all_involved_accounts_for_token(
    worker: &Worker<Sandbox>,
    token: &Contract,
    involved_accounts: Vec<&AccountId>,
) -> anyhow::Result<()> {
    let root_account: Account = worker.root_account().unwrap();

    for i in 0..involved_accounts.len() {
        let result: serde_json::Value = worker
            .view(token.id(), "storage_balance_of")
            .args_json(json!({ "account_id": involved_accounts[i] }))
            .await?
            .json()?;
        if result.is_null() {
            root_account
                .call(token.id(), "storage_deposit")
                .args_json(json!({
                    "account_id":involved_accounts[i]
                }))
                .deposit(1250000000000000000000)
                .transact()
                .await?
                .unwrap();
        }
    }

    Ok(())
}

fn get_msg_hash(relay_data: RelayData, contract_address: AccountId) -> Bytes32 {
    let amount_token: Token = Token::Uint(U256::from(u128::from(relay_data.amount.clone())));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
    let dest_token_token: Token = Token::String(relay_data.dest_token.to_string());
    let recipient_token: Token = Token::Bytes(relay_data.recipient);
    let depositor_token: Token = Token::Bytes(relay_data.depositor);
    let contract_address_token: Token = Token::Bytes(contract_address.as_bytes().to_vec());

    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        contract_address_token.clone(),
    ]);

    return bytes32(env::keccak256(&encoded_data)).unwrap();
}

fn get_irelay_message_msg_hash(
    relay_data: RelayDataMessage,
    contract_address: AccountId,
) -> Bytes32 {
    let amount_token: Token = Token::Uint(U256::from(u128::from(relay_data.amount.clone())));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
    let dest_token_token: Token = Token::String(relay_data.dest_token.to_string());
    let recipient_token: Token = Token::Bytes(relay_data.recipient);
    let depositor_token: Token = Token::Bytes(relay_data.depositor);
    let contract_address_token: Token = Token::Bytes(contract_address.as_bytes().to_vec());
    let msg_token: Token = Token::Bytes(relay_data.message);

    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        contract_address_token.clone(),
        msg_token,
    ]);

    return bytes32(env::keccak256(&encoded_data)).unwrap();
}

fn get_irelay_payload(
    tx_type: U128,
    relay_data: RelayData,
    forwarder_router_address: String,
) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(tx_type.0));
    let src_chain_id_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
    let dest_token: Token = Token::String(relay_data.dest_token.clone().to_string());
    let recipient_token: Token = Token::Bytes(relay_data.recipient.clone());
    let depositor_token: Token = Token::Bytes(relay_data.depositor);
    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_token,
        deposit_id_token,
        dest_token,
        recipient_token,
        depositor_token,
    ]);

    let forwarder_router_address_token: Token = Token::String(forwarder_router_address);

    encode(&[
        request_type_token,
        relay_data_token,
        forwarder_router_address_token,
    ])
}

fn get_irelay_message_payload(
    tx_type: U128,
    relay_data: RelayDataMessage,
    forwarder_router_address: String,
) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(tx_type.0));
    let src_chain_id_token: Token = Token::FixedBytes(relay_data.src_chain_id.to_vec());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(relay_data.deposit_id)));
    let dest_token: Token = Token::String(relay_data.dest_token.clone().to_string());
    let recipient_token: Token = Token::Bytes(relay_data.recipient.clone());
    let depositor_token: Token = Token::Bytes(relay_data.depositor);
    let msg_token: Token = Token::Bytes(relay_data.message);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_token,
        deposit_id_token,
        dest_token,
        recipient_token,
        depositor_token,
        msg_token,
    ]);

    let forwarder_router_address_token: Token = Token::String(forwarder_router_address);

    encode(&[
        request_type_token,
        relay_data_token,
        forwarder_router_address_token,
    ])
}

fn bytes32(vec_u8: Vec<u8>) -> Result<[u8; 32], String> {
    if vec_u8.len() == 32 {
        let mut array: [u8; 32] = Default::default();
        array.copy_from_slice(&vec_u8);
        Ok(array)
    } else {
        Err("Vec length must be 32".to_string())
    }
}

async fn test_irelay_message(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();
    let message_handler = deploy_message_handler(worker).await?;
    let initial_balance: u128 = 10_u128.pow(24);
    let token: Contract = deploy_token(
        worker,
        "USDC",
        "USDC",
        18,
        U128(initial_balance),
        root_account_id,
    )
    .await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;
    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![asset_forwarder.id(), message_handler.id()],
    )
    .await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let amount = 1000000_u128;
    let recipient: Vec<u8> = message_handler.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let forwarder_address = "forwarder_address".to_string();
    let relay_data: RelayDataMessage = RelayDataMessage {
        amount: U128(amount),
        src_chain_id: Bytes32::from(CHAIN_ID_VEC),
        deposit_id: U128(12),
        dest_token: token.id().to_owned(),
        recipient,
        depositor,
        message: vec![1, 2, 3, 4, 5, 6, 7, 8, 9],
    };
    let msg = get_irelay_message_payload(U128(5), relay_data.clone(), forwarder_address);
    let msg_hash: Bytes32 =
        get_irelay_message_msg_hash(relay_data, asset_forwarder.id().to_owned());

    let exec_record_before: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": asset_forwarder.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg)
        }))
        .gas(100000000000000)
        .deposit(1)
        .transact()
        .await?
        .unwrap();

    let exec_record_after: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    if exec_record_before.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_before is true"));
    }

    if !exec_record_after.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_after is false"));
    }

    println!("      Passed ✅ test_i_relay_with_message");
    Ok(())
}

async fn test_irelay_message_native(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let message_handler = deploy_message_handler(worker).await?;
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;

    let user_native_balance_before: u128 = get_near_balance(&root_account).await?;
    let asset_forwarder_native_balance_before: u128 =
        get_near_balance(&asset_forwarder.as_account()).await?;

    let amount = 1000000_u128;
    let recipient: Vec<u8> = message_handler.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let forwarder_address = "forwarder_address".to_string();
    let message: Vec<u8> = vec![1, 2, 3, 4, 5];

    let relay_data: RelayDataMessage = RelayDataMessage {
        amount: U128(amount),
        src_chain_id: Bytes32::from(CHAIN_ID_VEC),
        deposit_id: U128(12),
        dest_token: AccountId::from_str("native").unwrap(),
        recipient,
        depositor,
        message,
    };
    let msg = get_irelay_message_payload(U128(5), relay_data.clone(), forwarder_address);
    let msg_hash: Bytes32 =
        get_irelay_message_msg_hash(relay_data, asset_forwarder.id().to_owned());
    let exec_record_before: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg.clone())
        }))
        .gas(100000000000000)
        .deposit(amount)
        .transact()
        .await?
        .unwrap();

    let exec_record_after: serde_json::Value =
        get_exec_record(worker, &asset_forwarder, msg_hash.clone()).await?;

    let user_native_balance_after: u128 = get_near_balance(&root_account).await?;
    let asset_forwarder_native_balance_after: u128 =
        get_near_balance(&asset_forwarder.as_account()).await?;

    if exec_record_before.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_before is true"));
    }

    if !exec_record_after.as_bool().unwrap() {
        return anyhow::Result::Err(anyhow::format_err!("exec_record_after is false"));
    }

    if user_native_balance_after >= user_native_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near successful but user native balance increased"
        ));
    }

    if asset_forwarder_native_balance_before >= asset_forwarder_native_balance_after {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near successful but asset_forwarder native balance decreased"
        ));
    }

    println!("      Passed ✅ test_i_relay_near_with_message");
    Ok(())
}
