use near_sdk::env;
use near_workspaces::{
    network::Sandbox, result::ExecutionFinalResult, sandbox, Account, AccountId, Contract, Worker,
};
use router_wasm_bindings::ethabi::{encode, ethereum_types::U256, Token};
use serde_json::json;
use std::convert::TryInto;

const TRUSTLESS_VOYAGER_WASM_FILEPATH: &str = "artifacts/trustless_voyager.wasm";
const TOKEN_WASM_FILEPATH: &str = "artifacts/token.wasm";

pub const MAX_TRANSFER_SIZE: u128 = 10_u128.pow(36);
pub const CHAIN_ID: &str = "near-testnet";
pub const ROUTER_MIDDLEWARE_BASE: &str = "middleware";
pub const GATEWAY: &str = "test.near"; // by default account is gateway
// pub const DEPOSIT_FEE: u128 = 10_u128.pow(24); // 10 ^ 24
// pub const RELAY_FEE: u128 = 10_u128.pow(24); // 10 ^ 24
pub const DEPOSIT_FEE: u128 = 0;
pub const RELAY_FEE: u128 = 0;

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    let mut num_tests: u64 = 0;
    let worker: Worker<Sandbox> = sandbox().await?;

    let mut failed_tests: Vec<(String, anyhow::Error)> = vec![];

    // Test token deposits
    num_tests += 1;
    let t1 = test_token_deposit(&worker).await;
    match t1 {
        Err(e) => {
            let name: String = String::from("test_token_deposit");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t2 = cannot_deposit_if_contract_is_paused(&worker).await;
    match t2 {
        Err(e) => {
            let name: String = String::from("cannot_deposit_if_contract_is_paused");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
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
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t6 = test_near_deposit(&worker).await;
    match t6 {
        Err(e) => {
            let name: String = String::from("test_near_deposit");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t7 = cannot_deposit_near_on_paused_contract(&worker).await;
    match t7 {
        Err(e) => {
            let name: String = String::from("cannot_deposit_near_on_paused_contract");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t8 = cannot_deposit_near_with_invalid_fee(&worker).await;
    match t8 {
        Err(e) => {
            let name: String = String::from("cannot_deposit_near_with_invalid_fee");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t9 = cannot_deposit_near_with_invalid_payload(&worker).await;
    match t9 {
        Err(e) => {
            let name: String = String::from("cannot_deposit_near_with_invalid_payload");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t10 = test_i_relay(&worker).await;
    match t10 {
        Err(e) => {
            let name: String = String::from("test_i_relay");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t11 = cannot_relay_with_invalid_data(&worker).await;
    match t11 {
        Err(e) => {
            let name: String = String::from("cannot_relay_with_invalid_data");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t12 = cannot_relay_again(&worker).await;
    match t12 {
        Err(e) => {
            let name: String = String::from("cannot_relay_again");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t13 = cannot_relay_if_dest_token_is_not_relayed_token(&worker).await;
    match t13 {
        Err(e) => {
            let name: String = String::from("cannot_relay_if_dest_token_is_not_relayed_token");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t14 = test_i_relay_near(&worker).await;
    match t14 {
        Err(e) => {
            let name: String = String::from("test_i_relay_near");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t15 = cannot_relay_near_with_invalid_data(&worker).await;
    match t15 {
        Err(e) => {
            let name: String = String::from("cannot_relay_near_with_invalid_data");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t16 = cannot_relay_near_again(&worker).await;
    match t16 {
        Err(e) => {
            let name: String = String::from("cannot_relay_near_again");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t17 = cannot_relay_near_with_ft_address(&worker).await;
    match t17 {
        Err(e) => {
            let name: String = String::from("cannot_relay_near_with_ft_address");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t18 = cannot_i_receive_only_gateway(&worker).await;
    match t18 {
        Err(e) => {
            let name: String = String::from("cannot_i_receive_only_gateway");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t19 = cannot_i_receive_invalid_request_sender(&worker).await;
    match t19 {
        Err(e) => {
            let name: String = String::from("cannot_i_receive_invalid_request_sender");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t20 = cannot_i_receive_invalid_tx_type(&worker).await;
    match t20 {
        Err(e) => {
            let name: String = String::from("cannot_i_receive_invalid_tx_type");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t21 = test_refund_forwarder(&worker).await;
    match t21 {
        Err(e) => {
            let name: String = String::from("test_refund_forwarder");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t22 = test_refund_forwarder_when_balance_is_low(&worker).await;
    match t22 {
        Err(e) => {
            let name: String = String::from("test_refund_forwarder_when_balance_is_low");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t23 = cannot_refund_forwarder_if_no_balance_to_withdraw(&worker).await;
    match t23 {
        Err(e) => {
            let name: String = String::from("cannot_refund_forwarder_if_no_balance_to_withdraw");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t24 = cannot_refund_forwarder_if_array_len_mismatch(&worker).await;
    match t24 {
        Err(e) => {
            let name: String = String::from("cannot_refund_forwarder_if_array_len_mismatch");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t25 = test_handle_expired_tx(&worker).await;
    match t25 {
        Err(e) => {
            let name: String = String::from("test_handle_expired_tx");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t26 = cannot_handle_expired_tx_invalid_payload(&worker).await;
    match t26 {
        Err(e) => {
            let name: String = String::from("cannot_handle_expired_tx_invalid_payload");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t27 = cannot_handle_expired_tx_if_low_balance(&worker).await;
    match t27 {
        Err(e) => {
            let name: String = String::from("cannot_handle_expired_tx_if_low_balance");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t28 = test_forwarder_withdraw_refund(&worker).await;
    match t28 {
        Err(e) => {
            let name: String = String::from("test_forwarder_withdraw_refund");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
        }
        _ => {}
    }

    num_tests += 1;
    let t29 = cannot_forwarder_withdraw_refund_if_no_balances_left(&worker).await;
    match t29 {
        Err(e) => {
            let name: String = String::from("cannot_forwarder_withdraw_refund_if_no_balances_left");
            failed_tests.push((name.clone(), e));
            println!("      Failed ❌ {name}");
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

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);
    register_all_involved_accounts_for_token(worker, &token, vec![voyager.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let tx_type: u64 = 1;
    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[
        tx_type_token,
        chain_id_bytes_token,
        recipient_token,
        relayer_fee_pct_token,
    ]);

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let amount: u64 = 10_u64.pow(8);

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(DEPOSIT_FEE + 1)
        .transact()
        .await?
        .unwrap();

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if user_ft_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }

    if user_ft_balance_after != (initial_balance.clone() - amount as u128).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != (initial_balance.clone() - amount as u128)"
        ));
    }

    if voyager_ft_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_before != 1"));
    }

    if voyager_ft_balance_after != amount.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_after != amount"));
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

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);
    register_all_involved_accounts_for_token(worker, &token, vec![voyager.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;
    pause_contract(worker, &voyager).await?;

    let tx_type: u64 = 1;
    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[
        tx_type_token,
        chain_id_bytes_token,
        recipient_token,
        relayer_fee_pct_token,
    ]);

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let amount: u64 = 10_u64.pow(8);

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(DEPOSIT_FEE + 1)
        .transact()
        .await?
        .unwrap();

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if user_ft_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if user_ft_balance_after != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != initial_balance"
        ));
    }
    if voyager_ft_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_before != 0"));
    }
    if voyager_ft_balance_after != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_after != 0"));
    }
    if deposit_nonce != 0.to_string() {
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

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(37);
    register_all_involved_accounts_for_token(worker, &token, vec![voyager.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let tx_type: u64 = 1;
    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[
        tx_type_token,
        chain_id_bytes_token,
        recipient_token,
        relayer_fee_pct_token,
    ]);

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let amount: u128 = MAX_TRANSFER_SIZE + 1;

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(DEPOSIT_FEE + 1)
        .transact()
        .await?
        .unwrap();

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if user_ft_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if user_ft_balance_after != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != initial_balance"
        ));
    }
    if voyager_ft_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_before != 0"));
    }
    if voyager_ft_balance_after != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_after != 0"));
    }
    if deposit_nonce != 0.to_string() {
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

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);
    register_all_involved_accounts_for_token(worker, &token, vec![voyager.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let tx_type: u64 = 1;
    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let _recipient_token: Token = Token::Bytes(recipient);
    let _relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, chain_id_bytes_token]);

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let amount: u128 = 10_u128.pow(8);

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(DEPOSIT_FEE + 1)
        .transact()
        .await?
        .unwrap();

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if user_ft_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if user_ft_balance_after != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != initial_balance"
        ));
    }
    if voyager_ft_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_before != 0"));
    }
    if voyager_ft_balance_after != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_after != 0"));
    }
    if deposit_nonce != 0.to_string() {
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

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);
    register_all_involved_accounts_for_token(worker, &token, vec![voyager.id()]).await?;
    mint_token(
        worker,
        &token,
        root_account_id,
        initial_balance.clone().to_string(),
    )
    .await?;

    let tx_type: u64 = 10;
    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[
        tx_type_token,
        chain_id_bytes_token,
        recipient_token,
        relayer_fee_pct_token,
    ]);

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let amount: u128 = 10_u128.pow(8);

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(DEPOSIT_FEE + 1)
        .transact()
        .await?
        .unwrap();

    let user_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;
    let voyager_ft_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if user_ft_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_before != initial_balance"
        ));
    }
    if user_ft_balance_after != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_ft_balance_after != initial_balance"
        ));
    }
    if voyager_ft_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_before != 0"));
    }
    if voyager_ft_balance_after != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("voyager_ft_balance_after != 0"));
    }
    if deposit_nonce != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 0"));
    }

    println!("      Passed ✅ cannot_deposit_if_invalid_tx_type");

    Ok(())
}

async fn test_near_deposit(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();

    let voyager: Contract = deploy_voyager(worker).await?;

    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> =
        encode(&[chain_id_bytes_token, recipient_token, relayer_fee_pct_token]);

    let voyager_near_balance_before: u128 = get_near_balance(voyager.as_account()).await?;
    let account_near_balance_before: u128 = get_near_balance(&root_account).await?;

    let amount: u128 = 10_u128.pow(24);

    root_account
        .call(voyager.id(), "deposit_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(DEPOSIT_FEE + amount)
        .transact()
        .await?
        .unwrap();

    let voyager_near_balance_after: u128 = get_near_balance(voyager.as_account()).await?;
    let account_near_balance_after: u128 = get_near_balance(&root_account).await?;

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if voyager_near_balance_after <= voyager_near_balance_before {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_near_balance_after <= voyager_near_balance_before"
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

async fn cannot_deposit_near_on_paused_contract(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();

    let voyager: Contract = deploy_voyager(worker).await?;
    pause_contract(worker, &voyager).await?;

    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> =
        encode(&[chain_id_bytes_token, recipient_token, relayer_fee_pct_token]);

    let amount: u128 = 10_u128.pow(24);

    let res = root_account
        .call(voyager.id(), "deposit_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(DEPOSIT_FEE + amount)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "deposit near successful but contract is paused"
        ));
    }

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if deposit_nonce != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 0"));
    }

    println!("      Passed ✅ cannot_deposit_near_on_paused_contract");

    Ok(())
}

async fn cannot_deposit_near_with_invalid_fee(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();

    let voyager: Contract = deploy_voyager(worker).await?;
    pause_contract(worker, &voyager).await?;

    let chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let chain_id_bytes_token: Token = Token::FixedBytes(chain_id_bytes);
    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> =
        encode(&[chain_id_bytes_token, recipient_token, relayer_fee_pct_token]);

    let res = root_account
        .call(voyager.id(), "deposit_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(0)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "deposit near successful but amount passed is 0"
        ));
    }

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if deposit_nonce != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 0"));
    }

    println!("      Passed ✅ cannot_deposit_near_with_invalid_fee");

    Ok(())
}

async fn cannot_deposit_near_with_invalid_payload(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();

    let voyager: Contract = deploy_voyager(worker).await?;

    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let relayer_fee_pct: u128 = 10_u128.pow(18);

    let recipient_token: Token = Token::Bytes(recipient);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));

    let encoded_payload: Vec<u8> = encode(&[recipient_token, relayer_fee_pct_token]);

    let amount: u128 = 10_u128.pow(24);

    let res = root_account
        .call(voyager.id(), "deposit_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(DEPOSIT_FEE + amount)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "deposit near successful but payload is invalid"
        ));
    }

    let deposit_nonce: serde_json::Value = get_voyager_nonce(worker, &voyager).await?;

    if deposit_nonce != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("deposit_nonce != 0"));
    }

    println!("      Passed ✅ cannot_deposit_near_with_invalid_payload");

    Ok(())
}

async fn test_i_relay(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let root_account_id: &AccountId = root_account.id();

    let recipient_account: Account = worker.dev_create_account().await?;

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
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
    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = token.id().to_string();
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let amount_token: Token = Token::Uint(U256::from(amount));
    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        relayer_fee_pct_token,
    ]);

    let msg_hash: [u8; 32] = env::keccak256(&encoded_data).try_into().unwrap();

    let exec_record_before: serde_json::Value =
        get_exec_record(worker, &voyager, msg_hash.clone()).await?;

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);
    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + 1)
        .transact()
        .await?
        .unwrap();

    let exec_record_after: serde_json::Value =
        get_exec_record(worker, &voyager, msg_hash.clone()).await?;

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

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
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
    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let deposit_id: u64 = 1;
    let dest_token: String = "usdc".to_string();
    let recipient: Vec<u8> = "recipient".as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        router_address_token,
    ]);

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);
    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;

    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + 1)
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

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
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
    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = token.id().to_string();
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let amount_token: Token = Token::Uint(U256::from(amount));
    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        relayer_fee_pct_token,
    ]);

    let msg_hash: [u8; 32] = env::keccak256(&encoded_data).try_into().unwrap();

    let exec_record_before: serde_json::Value =
        get_exec_record(worker, &voyager, msg_hash.clone()).await?;

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);
    root_account
        .call(token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload.clone())
        }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + 1)
        .transact()
        .await?
        .unwrap();

    let exec_record_after: serde_json::Value =
        get_exec_record(worker, &voyager, msg_hash.clone()).await?;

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
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload)
        }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + 1)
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

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let another_token: Contract = deploy_token(worker, "USDT", "USDT", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;
    register_all_involved_accounts_for_token(
        worker,
        &another_token,
        vec![voyager.id(), recipient_account.id()],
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

    let amount: u128 = 1000000_u128;

    let tx_type: u64 = 2;
    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = token.id().to_string();
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let encoded_payload: Vec<u8> = encode(&[tx_type_token, relay_data_token]);

    let user_ft_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, root_account_id).await?;

    root_account
        .call(another_token.id(), "ft_transfer_call")
        .args_json(json!({
            "receiver_id": voyager.id(),
            "amount": amount.to_string(),
            "msg": hex::encode(encoded_payload.clone())
        }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + 1)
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

async fn test_i_relay_near(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;

    let voyager: Contract = deploy_voyager(worker).await?;

    let amount: u128 = 1000000_u128;

    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = "native".to_string();
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let amount_token: Token = Token::Uint(U256::from(amount));
    let encoded_data: Vec<u8> = encode(&[
        amount_token,
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        relayer_fee_pct_token,
    ]);

    let msg_hash: [u8; 32] = env::keccak256(&encoded_data).try_into().unwrap();

    let exec_record_before: serde_json::Value =
        get_exec_record(worker, &voyager, msg_hash.clone()).await?;
    let user_native_balance_before: u128 = get_near_balance(&root_account).await?;
    let voyager_native_balance_before: u128 = get_near_balance(&voyager.as_account()).await?;

    let encoded_payload: Vec<u8> = encode(&[relay_data_token]);
    root_account
        .call(voyager.id(), "i_relay_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + amount)
        .transact()
        .await?
        .unwrap();

    let exec_record_after: serde_json::Value =
        get_exec_record(worker, &voyager, msg_hash.clone()).await?;

    let user_native_balance_after: u128 = get_near_balance(&root_account).await?;
    let voyager_native_balance_after: u128 = get_near_balance(&voyager.as_account()).await?;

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

    if voyager_native_balance_before >= voyager_native_balance_after {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_relay_near successful but voyager native balance decreased"
        ));
    }

    println!("      Passed ✅ test_i_relay_near");

    Ok(())
}

async fn cannot_relay_near_with_invalid_data(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;

    let voyager: Contract = deploy_voyager(worker).await?;

    let amount: u128 = 1000000_u128;

    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let deposit_id: u64 = 1;
    let dest_token: String = "native".to_string();
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token,
        deposit_id_token,
        dest_token_token,
        recipient_token,
        depositor_token,
        router_address_token,
    ]);

    let encoded_payload: Vec<u8> = encode(&[relay_data_token]);
    let res = root_account
        .call(voyager.id(), "i_relay_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + amount)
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

async fn cannot_relay_near_again(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;

    let voyager: Contract = deploy_voyager(worker).await?;
    let amount: u128 = 1000000_u128;

    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = "native".to_string();
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let encoded_payload: Vec<u8> = encode(&[relay_data_token]);
    root_account
        .call(voyager.id(), "i_relay_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + amount)
        .transact()
        .await?
        .unwrap();

    let res = root_account
        .call(voyager.id(), "i_relay_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + amount)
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

    let voyager: Contract = deploy_voyager(worker).await?;
    let amount: u128 = 1000000_u128;

    let src_chain_id_bytes: Vec<u8> = vec![
        1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5, 6, 7, 8, 9,
        10, 1, 2,
    ];
    let relayer_fee_pct: u128 = 10_u128.pow(18);
    let deposit_id: u64 = 1;
    let dest_token: String = "non-native".to_string();
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let depositor: Vec<u8> = "depositor".as_bytes().to_vec();
    let router_address: Vec<u8> = "router_address".as_bytes().to_vec();

    let src_chain_id_bytes_token: Token = Token::FixedBytes(src_chain_id_bytes);
    let relayer_fee_pct_token: Token = Token::Uint(U256::from(relayer_fee_pct));
    let deposit_id_token: Token = Token::Uint(U256::from(deposit_id));
    let dest_token_token: Token = Token::String(dest_token);
    let recipient_token: Token = Token::Bytes(recipient);
    let depositor_token: Token = Token::Bytes(depositor);
    let router_address_token: Token = Token::Bytes(router_address);

    let relay_data_token: Token = Token::Tuple(vec![
        src_chain_id_bytes_token.clone(),
        relayer_fee_pct_token.clone(),
        deposit_id_token.clone(),
        dest_token_token.clone(),
        recipient_token.clone(),
        depositor_token.clone(),
        router_address_token.clone(),
    ]);

    let encoded_payload: Vec<u8> = encode(&[relay_data_token]);

    let res = root_account
        .call(voyager.id(), "i_relay_near")
        .args_json(json!({ "payload": encoded_payload }))
        .gas(100000000000000)
        .deposit(RELAY_FEE + amount)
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

async fn cannot_i_receive_only_gateway(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let another_account: Account = worker.dev_create_account().await?;
    let voyager: Contract = deploy_voyager(worker).await?;

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("recipient"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128, 1000_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    let res = another_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_receive successful but not called by gateway"
        ));
    }

    println!("      Passed ✅ cannot_i_receive_only_gateway");

    Ok(())
}

async fn cannot_i_receive_invalid_request_sender(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();

    let voyager: Contract = deploy_voyager(worker).await?;

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("recipient"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128, 1000_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    let res = root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": "abcd", "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_receive successful but not request sender was invalid"
        ));
    }

    println!("      Passed ✅ cannot_i_receive_invalid_request_sender");

    Ok(())
}

async fn cannot_i_receive_invalid_tx_type(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();

    let voyager: Contract = deploy_voyager(worker).await?;

    let tx_type: u64 = 5;
    let recipient: Vec<u8> = String::from("recipient").as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![String::from("recipient"), String::from("usdc")];
    let amounts: Vec<u128> = vec![100_u128, 1000_u128];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    let res = root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "i_receive successful but tx type was invalid"
        ));
    }

    println!("      Passed ✅ cannot_i_receive_invalid_tx_type");

    Ok(())
}

async fn test_refund_forwarder(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let another_token: Contract = deploy_token(worker, "USDT", "USDT", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    register_all_involved_accounts_for_token(
        worker,
        &another_token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    mint_token(
        worker,
        &token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    mint_token(
        worker,
        &another_token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    let amount_token: u128 = 10_u128.pow(18);
    let amount_another_token: u128 = 10_u128.pow(19);

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![token.id().to_string(), another_token.id().to_string()];
    let amounts: Vec<u128> = vec![amount_token, amount_another_token];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    let voyager_token_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;
    let voyager_another_token_balance_before: serde_json::Value =
        get_ft_balance(worker, &another_token, voyager.id()).await?;
    let recipient_token_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, recipient_account.id()).await?;
    let recipient_another_token_balance_before: serde_json::Value =
        get_ft_balance(worker, &another_token, recipient_account.id()).await?;
    let forwarder_balances_before: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances_before = forwarder_balances_before.as_array().unwrap();

    root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?.unwrap();

    let voyager_token_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;
    let voyager_another_token_balance_after: serde_json::Value =
        get_ft_balance(worker, &another_token, voyager.id()).await?;
    let recipient_token_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, recipient_account.id()).await?;
    let recipient_another_token_balance_after: serde_json::Value =
        get_ft_balance(worker, &another_token, recipient_account.id()).await?;
    let forwarder_balances_after: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances_after = forwarder_balances_after.as_array().unwrap();

    if voyager_token_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_before != initial balance"
        ));
    }
    if voyager_another_token_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_another_token_balance_before != initial balance"
        ));
    }

    if recipient_token_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("recipient_token_balance_before != 0"));
    }
    if recipient_another_token_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "recipient_another_token_balance_before != 0"
        ));
    }

    if voyager_token_balance_after != (initial_balance - amount_token).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_after != (initial_balance - amount_token)"
        ));
    }
    if voyager_another_token_balance_after != (initial_balance - amount_another_token).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_another_token_balance_after != (initial_balance - amount_another_token)"
        ));
    }

    if recipient_token_balance_after != amount_token.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "recipient_token_balance_after != amount_token"
        ));
    }
    if recipient_another_token_balance_after != amount_another_token.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "recipient_another_token_balance_after != amount_another_token"
        ));
    }

    if forwarder_balances_before.len() != 0 {
        return anyhow::Result::Err(anyhow::format_err!("forwarder_balances_before.len() != 0"));
    }

    if forwarder_balances_after.len() != 0 {
        return anyhow::Result::Err(anyhow::format_err!("forwarder_balances_after.len() != 0"));
    }

    println!("      Passed ✅ test_refund_forwarder");

    Ok(())
}

async fn test_refund_forwarder_when_balance_is_low(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let another_token: Contract = deploy_token(worker, "USDT", "USDT", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    register_all_involved_accounts_for_token(
        worker,
        &another_token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    mint_token(
        worker,
        &token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    let amount_token: u128 = 10_u128.pow(18);
    let amount_another_token: u128 = 10_u128.pow(19);

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![token.id().to_string(), another_token.id().to_string()];
    let amounts: Vec<u128> = vec![amount_token, amount_another_token];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    let voyager_token_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;
    let voyager_another_token_balance_before: serde_json::Value =
        get_ft_balance(worker, &another_token, voyager.id()).await?;
    let recipient_token_balance_before: serde_json::Value =
        get_ft_balance(worker, &token, recipient_account.id()).await?;
    let recipient_another_token_balance_before: serde_json::Value =
        get_ft_balance(worker, &another_token, recipient_account.id()).await?;
    let forwarder_balances_before: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances_before = forwarder_balances_before.as_array().unwrap();

    root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?.unwrap();

    let voyager_token_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, voyager.id()).await?;
    let voyager_another_token_balance_after: serde_json::Value =
        get_ft_balance(worker, &another_token, voyager.id()).await?;
    let recipient_token_balance_after: serde_json::Value =
        get_ft_balance(worker, &token, recipient_account.id()).await?;
    let recipient_another_token_balance_after: serde_json::Value =
        get_ft_balance(worker, &another_token, recipient_account.id()).await?;
    let forwarder_balances_after: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances_after = forwarder_balances_after.as_array().unwrap();

    if voyager_token_balance_before != initial_balance.clone().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_before != initial balance"
        ));
    }
    if voyager_another_token_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_another_token_balance_before != 0"
        ));
    }

    if recipient_token_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("recipient_token_balance_before != 0"));
    }
    if recipient_another_token_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "recipient_another_token_balance_before != 0"
        ));
    }

    if voyager_token_balance_after != (initial_balance - amount_token).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_after != (initial_balance - amount_token)"
        ));
    }
    if voyager_another_token_balance_after != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_another_token_balance_after != 0"
        ));
    }

    if recipient_token_balance_after != amount_token.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "recipient_token_balance_after != amount_token"
        ));
    }
    if recipient_another_token_balance_after != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "recipient_another_token_balance_after != 0"
        ));
    }

    if forwarder_balances_before.len() != 0 {
        return anyhow::Result::Err(anyhow::format_err!("forwarder_balances_before.len() != 0"));
    }

    let forwarder_balances_after = forwarder_balances_after[0].as_array().unwrap();
    if forwarder_balances_after[0].clone() != another_token.id().to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "forwarder_balances_after[0] != another_token.id()"
        ));
    }
    if forwarder_balances_after[1] != amount_another_token.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "forwarder_balances_after[1] != amount_another_token"
        ));
    }

    println!("      Passed ✅ test_refund_forwarder_when_balance_is_low");

    Ok(())
}

async fn cannot_refund_forwarder_if_no_balance_to_withdraw(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let voyager: Contract = deploy_voyager(worker).await?;

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let token_addrs_token_vec: Vec<Token> = vec![];
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let amount_token_vec: Vec<Token> = vec![];
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    let forwarder_balances_before: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances_before = forwarder_balances_before.as_array().unwrap();

    let res = root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "refund_forwarder successful despite no balances to withdraw"
        ));
    }

    let forwarder_balances_after: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances_after = forwarder_balances_after.as_array().unwrap();

    if forwarder_balances_before.len() != 0 {
        return anyhow::Result::Err(anyhow::format_err!("forwarder_balances_before.len() != 0"));
    }

    if forwarder_balances_after.len() != 0 {
        return anyhow::Result::Err(anyhow::format_err!("forwarder_balances_after.len() != 0"));
    }

    println!("      Passed ✅ cannot_refund_forwarder_if_no_balance_to_withdraw");

    Ok(())
}

async fn cannot_refund_forwarder_if_array_len_mismatch(
    worker: &Worker<Sandbox>,
) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let another_token: Contract = deploy_token(worker, "USDT", "USDT", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    register_all_involved_accounts_for_token(
        worker,
        &another_token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    mint_token(
        worker,
        &token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let token_addrs: Vec<String> = vec![token.id().to_string(), another_token.id().to_string()];
    let amounts: Vec<u128> = vec![100_u128];

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }

    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    let forwarder_balances_before: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances_before = forwarder_balances_before.as_array().unwrap();

    let res = root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "refund_forwarder successful despite array length mismatch"
        ));
    }

    let forwarder_balances_after: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances_after = forwarder_balances_after.as_array().unwrap();

    if forwarder_balances_before.len() != 0 {
        return anyhow::Result::Err(anyhow::format_err!("forwarder_balances_before.len() != 0"));
    }

    if forwarder_balances_after.len() != 0 {
        return anyhow::Result::Err(anyhow::format_err!("forwarder_balances_after.len() != 0"));
    }

    println!("      Passed ✅ cannot_refund_forwarder_if_array_len_mismatch");

    Ok(())
}

async fn test_handle_expired_tx(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    mint_token(
        worker,
        &token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    let tx_type: u64 = 2;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let token_addr: String = token.id().to_string();
    let amount: u128 = 100_u128;

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);
    let token_addr_token: Token = Token::String(token_addr);
    let amount_token: Token = Token::Uint(U256::from(amount));

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addr_token,
        amount_token,
    ]);

    let user_token_balance_before = get_ft_balance(worker, &token, recipient_account.id()).await?;
    let voyager_token_balance_before =
        get_ft_balance(worker, &token, voyager.id()).await?;

    root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?.unwrap();

    let user_token_balance_after = get_ft_balance(worker, &token, recipient_account.id()).await?;
    let voyager_token_balance_after =
        get_ft_balance(worker, &token, voyager.id()).await?;

    if user_token_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("user_token_balance_before != 0"));
    }

    if voyager_token_balance_before != initial_balance.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_before != initial_balance"
        ));
    }

    if user_token_balance_after != amount.to_string() {
        return anyhow::Result::Err(anyhow::format_err!("user_token_balance_after != amount"));
    }

    if voyager_token_balance_after != (initial_balance - amount).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_after != (initial_balance - amount)"
        ));
    }

    println!("      Passed ✅ test_handle_expired_tx");

    Ok(())
}

async fn cannot_handle_expired_tx_invalid_payload(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    mint_token(
        worker,
        &token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    let tx_type: u64 = 2;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let token_addr: String = token.id().to_string();
    let amount: u128 = 100_u128;

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);
    let _token_addr_token: Token = Token::String(token_addr);
    let _amount_token: Token = Token::Uint(U256::from(amount));

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
    ]);

    let user_token_balance_before = get_ft_balance(worker, &token, recipient_account.id()).await?;
    let voyager_token_balance_before =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let res = root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "handle_expired_tx successful but payload was invalid"
        ));
    }

    let user_token_balance_after = get_ft_balance(worker, &token, recipient_account.id()).await?;
    let voyager_token_balance_after =
        get_ft_balance(worker, &token, voyager.id()).await?;

    if user_token_balance_before != user_token_balance_after {
        return anyhow::Result::Err(anyhow::format_err!("user_token_balance_before != user_token_balance_after"));
    }

    if voyager_token_balance_before != voyager_token_balance_after {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_before != voyager_token_balance_after"
        ));
    }

    println!("      Passed ✅ cannot_handle_expired_tx_invalid_payload");

    Ok(())
}

async fn cannot_handle_expired_tx_if_low_balance(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;
    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    mint_token(
        worker,
        &token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    let tx_type: u64 = 2;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let token_addr: String = token.id().to_string();
    let amount: u128 = initial_balance + 1;

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);
    let token_addr_token: Token = Token::String(token_addr);
    let amount_token: Token = Token::Uint(U256::from(amount));

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addr_token,
        amount_token,
    ]);

    let user_token_balance_before = get_ft_balance(worker, &token, recipient_account.id()).await?;
    let voyager_token_balance_before =
        get_ft_balance(worker, &token, voyager.id()).await?;

    let res = root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!("handle_expired_tx successful but token balance was insufficient"));
    }

    let user_token_balance_after = get_ft_balance(worker, &token, recipient_account.id()).await?;
    let voyager_token_balance_after =
        get_ft_balance(worker, &token, voyager.id()).await?;

    if user_token_balance_before != user_token_balance_after {
        return anyhow::Result::Err(anyhow::format_err!("user_token_balance_before != user_token_balance_after"));
    }

    if voyager_token_balance_before != voyager_token_balance_after {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_before != voyager_token_balance_after"
        ));
    }

    println!("      Passed ✅ cannot_handle_expired_tx_if_low_balance");

    Ok(())
}

async fn test_forwarder_withdraw_refund(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let root_account: Account = worker.root_account().unwrap();
    let recipient_account: Account = worker.dev_create_account().await?;

    let voyager: Contract = deploy_voyager(worker).await?;
    let token: Contract = deploy_token(worker, "USDC", "USDC", 18).await?;
    let another_token: Contract = deploy_token(worker, "USDT", "USDT", 18).await?;
    let initial_balance: u128 = 10_u128.pow(24);

    register_all_involved_accounts_for_token(
        worker,
        &token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    register_all_involved_accounts_for_token(
        worker,
        &another_token,
        vec![voyager.id(), recipient_account.id()],
    )
    .await?;

    let amount_token: u128 = 10_u128.pow(18);
    let amount_another_token: u128 = 10_u128.pow(19);

    let tx_type: u64 = 1;
    let recipient: Vec<u8> = recipient_account.id().as_bytes().to_vec();
    let token_addrs: Vec<String> = vec![token.id().to_string(), another_token.id().to_string()];
    let amounts: Vec<u128> = vec![amount_token, amount_another_token];

    let tx_type_token: Token = Token::Uint(U256::from(tx_type));
    let recipient_token: Token = Token::Bytes(recipient);

    let mut token_addrs_token_vec: Vec<Token> = vec![];
    for i in 0..token_addrs.len() {
        token_addrs_token_vec.push(Token::String(token_addrs[i].clone()));
    }
    let token_addrs_token: Token = Token::Array(token_addrs_token_vec);

    let mut amount_token_vec: Vec<Token> = vec![];
    for i in 0..amounts.len() {
        amount_token_vec.push(Token::Uint(U256::from(amounts[i].clone())));
    }
    let amounts_token: Token = Token::Array(amount_token_vec);

    let encoded_data: Vec<u8> = encode(&[
        tx_type_token,
        recipient_token,
        token_addrs_token,
        amounts_token,
    ]);

    root_account
        .call(voyager.id(), "i_receive")
        .args_json(json!({ "request_sender": ROUTER_MIDDLEWARE_BASE, "packet": encoded_data, "src_chain_id": "router_9605-1" }))
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?.unwrap();

    let forwarder_balances: serde_json::Value =
        get_all_forwarder_balances(worker, &voyager, &recipient_account.id().to_string()).await?;
    let forwarder_balances = forwarder_balances.as_array().unwrap();
    
    if forwarder_balances.len() != 2 {
        return anyhow::Result::Err(anyhow::format_err!(
            "forwarder_balances.len() != 2"
        ));
    }
    
    mint_token(
        worker,
        &token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    mint_token(
        worker,
        &another_token,
        voyager.id(),
        initial_balance.clone().to_string(),
    )
    .await?;

    let user_token_balance_before: serde_json::Value = get_ft_balance(worker, &token, recipient_account.id()).await?;
    let user_another_token_balance_before: serde_json::Value = get_ft_balance(worker, &another_token, recipient_account.id()).await?;
    let voyager_token_balance_before: serde_json::Value = get_ft_balance(worker, &token, voyager.id()).await?;
    let voyager_another_token_balance_before: serde_json::Value = get_ft_balance(worker, &another_token, voyager.id()).await?;
    
    recipient_account
        .call(voyager.id(), "forwarder_withdraw_refund")
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?.unwrap();

    let user_token_balance_after: serde_json::Value = get_ft_balance(worker, &token, recipient_account.id()).await?;
    let user_another_token_balance_after: serde_json::Value = get_ft_balance(worker, &another_token, recipient_account.id()).await?;
    let voyager_token_balance_after: serde_json::Value = get_ft_balance(worker, &token, voyager.id()).await?;
    let voyager_another_token_balance_after: serde_json::Value = get_ft_balance(worker, &another_token, voyager.id()).await?;

    if user_token_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_token_balance_before != 0"
        ));
    }
    if user_another_token_balance_before != 0.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_another_token_balance_before != 0"
        ));
    }
    if voyager_token_balance_before != initial_balance.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_before != initial_balance"
        ));
    }
    if voyager_another_token_balance_before != initial_balance.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_another_token_balance_before != initial_balance"
        ));
    }

    if user_token_balance_after != amount_token.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_token_balance_after != amount_token"
        ));
    }
    if user_another_token_balance_after != amount_another_token.to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "user_another_token_balance_after != amount_another_token"
        ));
    }
    if voyager_token_balance_after != (initial_balance - amount_token).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_token_balance_after != (initial_balance - amount_token)"
        ));
    }
    if voyager_another_token_balance_after != (initial_balance - amount_another_token).to_string() {
        return anyhow::Result::Err(anyhow::format_err!(
            "voyager_another_token_balance_after != (initial_balance - amount_another_token)"
        ));
    }

    println!("      Passed ✅ test_forwarder_withdraw_refund");

    Ok(())
}

async fn cannot_forwarder_withdraw_refund_if_no_balances_left(worker: &Worker<Sandbox>) -> anyhow::Result<(), anyhow::Error> {
    let recipient_account: Account = worker.dev_create_account().await?;
    let voyager: Contract = deploy_voyager(worker).await?;

    let res = recipient_account
        .call(voyager.id(), "forwarder_withdraw_refund")
        .gas(100000000000000)
        .deposit(2)
        .transact()
        .await?;

    if res.is_success() {
        return anyhow::Result::Err(anyhow::format_err!(
            "forwarder_withdraw_refund successful but there were no funds to withdraw"
        ));
    }

    println!("      Passed ✅ cannot_forwarder_withdraw_refund_if_no_balances_left");

    Ok(())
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
    voyager: &Contract,
    msg_hash: [u8; 32],
) -> anyhow::Result<serde_json::Value> {
    let result: serde_json::Value = worker
        .view(voyager.id(), "get_execute_record")
        .args_json(json!({ "message_hash": msg_hash }))
        .await?
        .json()?;

    Ok(result)
}

async fn get_voyager_nonce(
    worker: &Worker<Sandbox>,
    voyager: &Contract,
) -> anyhow::Result<serde_json::Value> {
    let result: serde_json::Value = worker
        .view(voyager.id(), "get_deposit_nonce")
        .await?
        .json()?;

    Ok(result)
}

async fn get_all_forwarder_balances(
    worker: &Worker<Sandbox>,
    voyager: &Contract,
    forwarder: &str,
) -> anyhow::Result<serde_json::Value> {
    let result: serde_json::Value = worker
        .view(voyager.id(), "get_all_forwarder_balance")
        .args_json(json!({ "forwarder": forwarder }))
        .await?
        .json()?;

    Ok(result)
}

async fn deploy_voyager(worker: &Worker<Sandbox>) -> anyhow::Result<Contract> {
    let root_account: Account = worker.root_account().unwrap();
    let voyager_wasm: Vec<u8> = std::fs::read(TRUSTLESS_VOYAGER_WASM_FILEPATH)?;

    let voyager_account: Account = worker.dev_create_account().await?;
    let voyager: Contract = voyager_account.deploy(&voyager_wasm).await?.result;

    let voyager_initialization: ExecutionFinalResult = root_account
        .call(voyager.id(), "new")
        .args_json(json!({
                "chain_id": CHAIN_ID,
                "router_middleware_base": ROUTER_MIDDLEWARE_BASE,
                "gateway": GATEWAY,
                "deposit_fee": DEPOSIT_FEE.to_string(),
                "relay_fee": RELAY_FEE.to_string()
        }))
        .transact()
        .await?;

    if voyager_initialization.is_failure() {
        voyager_initialization.unwrap();
    }

    Ok(voyager)
}

async fn deploy_token(
    worker: &Worker<Sandbox>,
    token_name: &str,
    token_symbol: &str,
    token_decimals: u8,
) -> anyhow::Result<Contract> {
    let root_account: Account = worker.root_account().unwrap();
    let token_wasm: Vec<u8> = std::fs::read(TOKEN_WASM_FILEPATH)?;

    let token_account: Account = worker.dev_create_account().await?;
    let token: Contract = token_account.deploy(&token_wasm).await?.result;

    let initialization: ExecutionFinalResult = root_account
        .call(token.id(), "new")
        .args_json(json!({
                "name": token_name,
                "symbol": token_symbol,
                "decimals": token_decimals,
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

    root_account
        .call(token.id(), "owner_mint")
        .args_json(json!({
            "account": to,
            "amount": amount,
        }))
        .transact()
        .await?
        .unwrap();

    Ok(())
}

async fn register_all_involved_accounts_for_token(
    worker: &Worker<Sandbox>,
    token: &Contract,
    involved_accounts: Vec<&AccountId>,
) -> anyhow::Result<()> {
    let root_account: Account = worker.root_account().unwrap();

    for i in 0..involved_accounts.len() {
        root_account
            .call(token.id(), "register")
            .args_json(json!({
                "account": involved_accounts[i]
            }))
            .deposit(1)
            .transact()
            .await?
            .unwrap();
    }

    Ok(())
}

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
