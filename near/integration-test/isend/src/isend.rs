use std::str::FromStr;

use near_sdk::json_types::U128;
use near_workspaces::{network::Sandbox, sandbox, Account, AccountId, Contract, Worker};
use router_wasm_bindings::ethabi::{encode, ethereum_types::U256, Token};
use serde_json::json;

const ASSET_FORWARDER_WASM_FILEPATH: &str = "artifacts/asset_forwarder.wasm";
const TOKEN_WASM_FILEPATH: &str = "artifacts/token.wasm";
const MAX_TRANSFER_SIZE: u128 = 10_u128.pow(36);
const CHAIN_ID: &str = "near-testnet";
const ROUTER_MIDDLEWARE_BASE: &str = "middleware";
const GATEWAY: &str = "gateway";
type Bytes32 = [u8; 32];
const CHAIN_ID_VEC: [u8; 32] = [
    1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1,
    2,
];

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    let mut num_tests: u64 = 0;
    let worker: Worker<Sandbox> = sandbox().await?;
    let mut failed_tests: Vec<(String, anyhow::Error)> = vec![];

    println!("Started Integration Test For ISend...");

    // Test token deposits
    num_tests += 1;
    let t1: Result<(), anyhow::Error> = test_token_deposit(&worker).await;
    match t1 {
        Err(e) => {
            let name: String = String::from("test_token_deposit");
            failed_tests.push((name.clone(), e));
            println!(
                "      Failed ❌ {name} :  {:?}",
                failed_tests[failed_tests.len() - 1]
            );
        }
        _ => {}
    }

    num_tests += 1;
    let t2 = cannot_deposit_if_contract_is_paused(&worker).await;
    match t2 {
        Err(e) => {
            let name: String = String::from("cannot_deposit_if_contract_is_paused");
            failed_tests.push((name.clone(), e));
            println!(
                "      Failed ❌ {name} : {:?}",
                failed_tests[failed_tests.len() - 1]
            );
        }
        _ => {}
    }

    num_tests += 1;
    let t3 = cannot_deposit_if_amount_too_large(&worker).await;
    match t3 {
        Err(e) => {
            let name: String = String::from("cannot_deposit_if_amount_too_large");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t4 = cannot_deposit_if_invalid_payload(&worker).await;
    match t4 {
        Err(e) => {
            let name: String = String::from("cannot_deposit_if_invalid_payload");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t5 = cannot_deposit_if_invalid_tx_type(&worker).await;
    match t5 {
        Err(e) => {
            let name: String = String::from("cannot_deposit_if_invalid_tx_type");
            failed_tests.push((name.clone(), e));
            println!(
                "      Failed ❌ {name} : {:?}",
                failed_tests[failed_tests.len() - 1]
            );
        }
        _ => {}
    }

    num_tests += 1;
    let t6 = test_native_deposit(&worker).await;
    match t6 {
        Err(e) => {
            let name: String = String::from("test_native_deposit");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t7 = test_deposit_with_message(&worker).await;
    match t7 {
        Err(e) => {
            let name: String = String::from("test_deposit_with_message");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t7 = test_deposit_token_with_message(&worker).await;
    match t7 {
        Err(e) => {
            let name: String = String::from("test_deposit_with_message");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t8 = test_deposit_info_with_native_token(&worker).await;
    match t8 {
        Err(e) => {
            let name: String = String::from("test_deposit_info_with_native_token");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t9 = test_deposit_info_with_token(&worker).await;
    match t9 {
        Err(e) => {
            let name: String = String::from("test_deposit_info_with_token");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name} : {:?}", failed_tests.last());
        }
        _ => {}
    }

    num_tests += 1;
    let t10 = test_deposit_info_with_native_token(&worker).await;
    match t10 {
        Err(e) => {
            let name: String = String::from("test_deposit_info_with_native_token");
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

async fn test_token_deposit(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();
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

    register_all_involved_accounts_for_token(worker, &token, vec![asset_forwarder.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let dest_token: Vec<u8> = "dest_token".as_bytes().to_vec();

    let partner_id = U128(1);
    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let amount: u64 = 10_u64.pow(8);
    let dest_amount = U128(amount as u128 - 100);
    let msg = get_isend_payload(
        U128(1),
        partner_id,
        chain_id_bytes,
        recipient,
        token.id().clone(),
        dest_amount,
        dest_token,
        root_account.id().clone(),
    );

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

    let asset_forwarder_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;
    if user_ft_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if user_ft_balance_after == (amount - 100).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != (initial_balance.clone() - amount as u128)"
        ));
    }

    if asset_forwarder_ft_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_before != 1"
        ));
    }

    if asset_forwarder_ft_balance_after.to_string() == amount.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_after != amount"
        ));
    }
    if deposit_nonce != 1.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 1"));
    }
    println!("      Passed ✅ test_token_deposit");
    Ok(())
}

async fn cannot_deposit_if_contract_is_paused(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();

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
    register_all_involved_accounts_for_token(worker, &token, vec![asset_forwarder.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;
    pause_contract(worker, &asset_forwarder).await?;
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let dest_token: Vec<u8> = "dest_token".as_bytes().to_vec();

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let partner_id = U128(1);
    let amount: u64 = 10_u64.pow(8);
    let dest_amount = U128(amount as u128 - 100);
    let msg = get_isend_payload(
        U128(1),
        partner_id,
        chain_id_bytes,
        recipient,
        token.id().clone(),
        dest_amount,
        dest_token,
        root_account.id().clone(),
    );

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
    let asset_forwarder_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;
    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;

    if String::from(user_ft_balance_before.as_str().unwrap())
        != String::from(initial_balance.clone().to_string())
    {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if String::from(user_ft_balance_after.as_str().unwrap()) != initial_balance.clone().to_string()
    {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != initial_balance"
        ));
    }

    if String::from(asset_forwarder_ft_balance_before.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_before != 0"
        ));
    }
    if String::from(asset_forwarder_ft_balance_after.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("asset_forwarder_ft_balance_after != 0"));
    }
    if String::from(deposit_nonce.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 0"));
    }

    println!("      Passed ✅ cannot_deposit_if_contract_is_paused");
    Ok(())
}

async fn cannot_deposit_if_amount_too_large(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();

    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;
    let initial_balance: u128 = 10_u128.pow(37);
    let token: Contract = deploy_token(
        worker,
        "USDC",
        "USDC",
        18,
        U128(initial_balance),
        root_account_id,
    )
    .await?;
    register_all_involved_accounts_for_token(worker, &token, vec![asset_forwarder.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let dest_token: Vec<u8> = "dest_token".as_bytes().to_vec();

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let amount: u128 = MAX_TRANSFER_SIZE + 1;
    let partner_id = U128(1);
    let dest_amount = U128(amount as u128 - 100);
    let msg = get_isend_payload(
        U128(1),
        partner_id,
        Bytes32::from(CHAIN_ID_VEC),
        recipient,
        token.id().clone(),
        dest_amount,
        dest_token,
        root_account.id().clone(),
    );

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
    let asset_forwarder_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;
    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;

    if String::from(user_ft_balance_before.as_str().unwrap()) != initial_balance.clone().to_string()
    {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if String::from(user_ft_balance_after.as_str().unwrap()) != initial_balance.clone().to_string()
    {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != initial_balance"
        ));
    }
    if String::from(asset_forwarder_ft_balance_before.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_before != 0"
        ));
    }
    if String::from(asset_forwarder_ft_balance_after.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("asset_forwarder_ft_balance_after != 0"));
    }
    if String::from(deposit_nonce.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 0"));
    }

    println!("      Passed ✅ cannot_deposit_if_amount_too_large");

    Ok(())
}

async fn cannot_deposit_if_invalid_payload(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();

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
    register_all_involved_accounts_for_token(worker, &token, vec![asset_forwarder.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let amount: u128 = 10_u128.pow(8);
    let tx = root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": asset_forwarder.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encode(&[Token::Uint(U256::from(1u32)), Token::Bytes(recipient)]))
        }))
        .gas(100000000000000)
        .deposit(1)
        .transact()
        .await?;

    if tx.receipt_failures().len() == 0 {
        return anyhow::Result::Err(anyhow::format_err!("tx not failed"));
    }
    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;
    if String::from(user_ft_balance_before.as_str().unwrap()) != initial_balance.clone().to_string()
    {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if String::from(user_ft_balance_after.as_str().unwrap()) != initial_balance.clone().to_string()
    {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != initial_balance"
        ));
    }
    if String::from(asset_forwarder_ft_balance_before.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_before != 0"
        ));
    }
    if String::from(asset_forwarder_ft_balance_after.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("asset_forwarder_ft_balance_after != 0"));
    }
    if String::from(deposit_nonce.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 0"));
    }

    println!("      Passed ✅ cannot_deposit_if_invalid_payload");
    Ok(())
}

async fn cannot_deposit_if_invalid_tx_type(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();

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
    register_all_involved_accounts_for_token(worker, &token, vec![asset_forwarder.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let dest_token: Vec<u8> = "dest_token".as_bytes().to_vec();

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let amount: u128 = 10_u128.pow(8);
    let partner_id = U128(10);
    let dest_amount = U128(amount as u128 - 100);
    let msg = get_isend_payload(
        U128(10),
        partner_id,
        Bytes32::from(CHAIN_ID_VEC),
        recipient,
        token.id().clone(),
        dest_amount,
        dest_token,
        root_account.id().clone(),
    );

    let tx = root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": asset_forwarder.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg)
        }))
        .gas(100000000000000)
        .deposit(1)
        .transact()
        .await?;

    if tx.receipt_failures().len() == 0 {
        return anyhow::Result::Err(anyhow::format_err!("tx not failed"));
    }

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;
    if String::from(user_ft_balance_before.as_str().unwrap()) != initial_balance.clone().to_string()
    {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if String::from(user_ft_balance_after.as_str().unwrap()) != initial_balance.clone().to_string()
    {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != initial_balance"
        ));
    }
    if String::from(asset_forwarder_ft_balance_before.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_before != 0"
        ));
    }
    if String::from(asset_forwarder_ft_balance_after.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("asset_forwarder_ft_balance_after != 0"));
    }
    if String::from(deposit_nonce.as_str().unwrap()) != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 0"));
    }

    println!("      Passed ✅ cannot_deposit_if_invalid_tx_type");

    Ok(())
}

async fn test_native_deposit(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let dest_token: Vec<u8> = "dest_token".as_bytes().to_vec();

    let asset_forwarder_near_balance_before: u128 =
        get_near_balance(asset_forwarder.as_account()).await?;
    let account_near_balance_before: u128 = get_near_balance(&root_account).await?;

    let amount: u128 = 10_u128.pow(24);
    let partner_id = U128(10);
    let dest_amount = U128(amount as u128 - 100);
    let msg = get_isend_payload(
        U128(1),
        partner_id,
        Bytes32::from(CHAIN_ID_VEC),
        recipient,
        AccountId::from_str("native").unwrap(),
        dest_amount,
        dest_token,
        root_account.id().clone(),
    );

    root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg)
        }))
        .gas(100000000000000)
        .deposit(amount)
        .transact()
        .await?
        .unwrap();

    let asset_forwarder_near_balance_after: u128 =
        get_near_balance(asset_forwarder.as_account()).await?;
    let account_near_balance_after: u128 = get_near_balance(&root_account).await?;

    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;

    if asset_forwarder_near_balance_after <= asset_forwarder_near_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_near_balance_after <= asset_forwarder_near_balance_before"
        ));
    }

    if account_near_balance_after >= account_near_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "account_near_balance_after >= account_near_balance_before"
        ));
    }

    if deposit_nonce != 1.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 1"));
    }

    println!("      Passed ✅ test_near_deposit");

    Ok(())
}

async fn test_deposit_with_message(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let dest_token: Vec<u8> = "dest_token".as_bytes().to_vec();

    let asset_forwarder_near_balance_before: u128 =
        get_near_balance(asset_forwarder.as_account()).await?;
    let account_near_balance_before: u128 = get_near_balance(&root_account).await?;

    let amount: u128 = 10_u128.pow(24);
    let partner_id = U128(10);
    let dest_amount = U128(amount as u128 - 100);
    let message: Vec<u8> = vec![1, 2, 3, 4, 5, 5];
    let msg = get_isend_with_message_payload(
        U128(2),
        partner_id,
        Bytes32::from(CHAIN_ID_VEC),
        recipient,
        AccountId::from_str("native").unwrap(),
        dest_amount,
        dest_token,
        root_account.id().clone(),
        message,
    );

    root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(msg)
        }))
        .gas(100000000000000)
        .deposit(amount)
        .transact()
        .await?
        .unwrap();

    let asset_forwarder_near_balance_after: u128 =
        get_near_balance(asset_forwarder.as_account()).await?;
    let account_near_balance_after: u128 = get_near_balance(&root_account).await?;

    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;

    if asset_forwarder_near_balance_after <= asset_forwarder_near_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_near_balance_after <= asset_forwarder_near_balance_before"
        ));
    }

    if account_near_balance_after >= account_near_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "account_near_balance_after >= account_near_balance_before"
        ));
    }

    if deposit_nonce != 1.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 1"));
    }

    println!("      Passed ✅ test_near_deposit_with_message");

    Ok(())
}

async fn test_deposit_token_with_message(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();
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

    register_all_involved_accounts_for_token(worker, &token, vec![asset_forwarder.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;
    let chain_id_bytes: Bytes32 = Bytes32::from(CHAIN_ID_VEC);
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let dest_token: Vec<u8> = "dest_token".as_bytes().to_vec();
    let partner_id = U128(1);
    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let amount: u64 = 10_u64.pow(8);
    let dest_amount = U128(amount as u128 - 100);
    let msg = get_isend_with_message_payload(
        U128(2),
        partner_id,
        chain_id_bytes,
        recipient,
        token.id().clone(),
        dest_amount,
        dest_token,
        root_account.id().clone(),
        vec![1, 2, 3, 4, 55],
    );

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

    let asset_forwarder_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;
    if user_ft_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if user_ft_balance_after == (amount - 100).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != (initial_balance.clone() - amount as u128)"
        ));
    }

    if asset_forwarder_ft_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_before != 1"
        ));
    }

    if asset_forwarder_ft_balance_after.to_string() == amount.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_after != amount"
        ));
    }
    if deposit_nonce != 1.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 1"));
    }
    println!("      Passed ✅ test_token_deposit_with_message");
    Ok(())
}

async fn test_deposit_info_with_token(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();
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
    register_all_involved_accounts_for_token(worker, &token, vec![asset_forwarder.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;
    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let asset_forwarder_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let amount: u64 = 10_u64.pow(8);
    let deposit_id = U128(1);
    let msg = get_deposit_info_payload(U128(3), token.id().to_string(), deposit_id, false);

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

    let asset_forwarder_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, asset_forwarder.id()).await?;

    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;
    if user_ft_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if user_ft_balance_after == (amount - 100).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != (initial_balance.clone() - amount as u128)"
        ));
    }

    if asset_forwarder_ft_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_before != 1"
        ));
    }

    if asset_forwarder_ft_balance_after.to_string() == amount.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_ft_balance_after != amount"
        ));
    }
    if deposit_nonce != 1.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 1"));
    }
    println!("      Passed ✅ test_token_deposit_with_message");
    Ok(())
}

async fn test_deposit_info_with_native_token(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let asset_forwarder: Contract = deploy_asset_forwarder(worker).await?;

    let asset_forwarder_near_balance_before: u128 =
        get_near_balance(asset_forwarder.as_account()).await?;
    let account_near_balance_before: u128 = get_near_balance(&root_account).await?;

    let fee_amount: u128 = 10_u128.pow(24);
    let msg = get_deposit_info_payload(
        U128(3),
        AccountId::from_str("native").unwrap().to_string(),
        U128(1),
        false,
    );

    root_account
        .call(asset_forwarder.id(), "ft_on_transfer")
        .args_json(json!({
            "sender_id": root_account.id(),
            "amount": fee_amount.to_string(),
            "msg": hex::encode(msg)
        }))
        .gas(100000000000000)
        .deposit(fee_amount)
        .transact()
        .await?
        .unwrap();

    let asset_forwarder_near_balance_after: u128 =
        get_near_balance(asset_forwarder.as_account()).await?;
    let account_near_balance_after: u128 = get_near_balance(&root_account).await?;

    let deposit_nonce: serde_json::Value =
        get_asset_forwarder_nonce(worker, &asset_forwarder).await?;

    if asset_forwarder_near_balance_after <= asset_forwarder_near_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "asset_forwarder_near_balance_after <= asset_forwarder_near_balance_before"
        ));
    }

    if account_near_balance_after >= account_near_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "account_near_balance_after >= account_near_balance_before"
        ));
    }

    if deposit_nonce != 1.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 1"));
    }

    println!("      Passed ✅ test_deposit_info_with_native_token");

    Ok(())
}

//utils
async fn pause_contract(worker: &Worker<Sandbox>, contract: &Contract) -> anyhow::Result<()> {
    let root_account: Account = worker.root_account().unwrap();

    root_account
        .call(contract.id(), "pause")
        .transact()
        .await?
        .unwrap();

    Ok(())
}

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

async fn get_asset_forwarder_nonce(
    worker: &Worker<Sandbox>,
    asset_forwarder: &Contract,
) -> anyhow::Result<serde_json::Value> {
    let result: serde_json::Value = worker
        .view(asset_forwarder.id(), "get_deposit_nonce")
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

    let asset_forwarder_initialization = asset_forwarder_account
        .call(asset_forwarder.id(), "new")
        .args_json(json!({
                "chain_id": CHAIN_ID,
                "router_middleware_base": ROUTER_MIDDLEWARE_BASE,
                "gateway": GATEWAY,
                "members":vec![root_account.id()]
        }))
        .transact()
        .await?;

    if asset_forwarder_initialization.is_failure() {
        asset_forwarder_initialization.unwrap();
    }

    Ok(asset_forwarder)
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

    let initialization = token_account
        .call(token.id(), "new")
        .args_json(json!({
                "name": token_name,
                "symbol": token_symbol,
                "decimals": token_decimals,
                "mint_to":mint_to,
                "supply":supply,
                "owner":root_account.id()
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

fn get_isend_payload(
    tx_type: U128,
    partner_id: U128,
    dest_chain_id_bytes: Bytes32,
    recipient: Vec<u8>,
    src_token: AccountId,
    dest_amount: U128,
    dest_token: Vec<u8>,
    refund_recipient: AccountId,
) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(tx_type.0));
    let partner_id_token: Token = Token::Uint(U256::from(u128::from(partner_id.clone())));
    let dest_chain_id_bytes_token: Token = Token::FixedBytes(dest_chain_id_bytes.to_vec());
    let recipient_token: Token = Token::Bytes(recipient);
    let src_token_token: Token = Token::String(src_token.to_string());
    let dest_amount_token: Token = Token::Uint(U256::from(u128::from(dest_amount.clone())));
    let dest_token_token: Token = Token::Bytes(dest_token);
    let refund_recipient_token: Token = Token::String(refund_recipient.to_string());

    encode(&[
        request_type_token,
        Token::Tuple(vec![
            partner_id_token,
            dest_amount_token,
            src_token_token,
            refund_recipient_token,
            dest_chain_id_bytes_token,
        ]),
        dest_token_token,
        recipient_token,
    ])
}

fn get_isend_with_message_payload(
    tx_type: U128,
    partner_id: U128,
    dest_chain_id_bytes: Bytes32,
    recipient: Vec<u8>,
    src_token: AccountId,
    dest_amount: U128,
    dest_token: Vec<u8>,
    refund_recipient: AccountId,
    message: Vec<u8>,
) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(tx_type.0));
    let partner_id_token: Token = Token::Uint(U256::from(u128::from(partner_id.clone())));
    let dest_chain_id_bytes_token: Token = Token::FixedBytes(dest_chain_id_bytes.to_vec());
    let recipient_token: Token = Token::Bytes(recipient);
    let src_token_token: Token = Token::String(src_token.to_string());
    let dest_amount_token: Token = Token::Uint(U256::from(u128::from(dest_amount.clone())));
    let dest_token_token: Token = Token::Bytes(dest_token);
    let refund_recipient_token: Token = Token::String(refund_recipient.to_string());
    let message_token: Token = Token::Bytes(message);

    encode(&[
        request_type_token,
        Token::Tuple(vec![
            partner_id_token,
            dest_amount_token,
            src_token_token,
            refund_recipient_token,
            dest_chain_id_bytes_token,
        ]),
        dest_token_token,
        recipient_token,
        message_token,
    ])
}

fn get_deposit_info_payload(
    tx_type: U128,
    src_token: String,
    deposit_id: U128,
    initiate_withdrawal: bool,
) -> Vec<u8> {
    let request_type_token: Token = Token::Uint(U256::from(tx_type.0));
    let src_token_token: Token = Token::String(src_token.to_string());
    let deposit_id_token: Token = Token::Uint(U256::from(u128::from(deposit_id)));
    let initiate_withdrawal_token: Token = Token::Bool(initiate_withdrawal);
    encode(&[
        request_type_token,
        src_token_token,
        deposit_id_token,
        initiate_withdrawal_token,
    ])
}
