use cosmwasm_std::{Binary, StdResult, Deps, to_json_binary, Uint128, Order};

use crate::state::{
    EXECUTE_RECORD, IS_PAUSED, IBC_RELAYER_INCENTIVE, CONFIG,
    TOTAL_STAKE_AMOUNT, TOKEN_TRANSFER_CHANNELS, IS_COMMUNITY_PAUSED_ENABLED,
    PACKET_STATUS, PacketInfo, DEPOSIT_NONCE, PacketStatus,
};
use crate::contract::DEFAULT_INCENTIVE;
use hex;
use access_control::contract::ac_query;
use asset_forwarder_package::asset_nitro::{QueryMsg, Config};

pub fn handle_query_msg(
    deps: Deps,
    msg: QueryMsg,
) -> StdResult<Binary> {
    match msg {
        QueryMsg::IsExecuted {
            message_hash
        } => to_json_binary(&is_executed(deps, message_hash)?),
        QueryMsg::AccessControl(ac_msg) => ac_query(deps, ac_msg),
        QueryMsg::IsPaused { } => to_json_binary(&is_paused(deps)),
        QueryMsg::IsCommunityPausedEnabled {} => to_json_binary(&is_community_paused_enabled(deps)),
        QueryMsg::RelayerIncentive { denom } => to_json_binary(&relayer_incentive(deps, denom)?),
        QueryMsg::TotalStakeAmount {} => to_json_binary(&get_total_stake_amount(deps)?),
        QueryMsg::TransferChannel { prefix } => to_json_binary(&get_channel(deps, prefix)?),
        QueryMsg::PacketStatus { nonce } => to_json_binary(&get_packet_status(deps, nonce)?),
        QueryMsg::Config {} => to_json_binary(&get_config(deps)?),
        QueryMsg::LatestDepositNonce {} => to_json_binary(&get_latest_deposit_nonce(deps)?),
        QueryMsg::QueryAllPendingNonces { } => to_json_binary(&get_all_pending_nonces(deps)?)
    }
}

fn is_executed(
    deps: Deps,
    message_hash: Binary,
) -> StdResult<bool> {
    let message_hash_hex_str: String = hex::encode(message_hash);
    let executed = EXECUTE_RECORD.may_load(deps.storage, &message_hash_hex_str)?;
    if executed == Some(true) {
        return Ok(true)
    }

    Ok(false)
}

pub fn is_paused(deps: Deps) -> bool {
    IS_PAUSED.load(deps.storage).unwrap_or(false)
}

pub fn is_community_paused_enabled(deps: Deps) -> bool {
    IS_COMMUNITY_PAUSED_ENABLED.load(deps.storage).unwrap_or(false)
}

pub fn relayer_incentive(deps: Deps, denom: String) -> StdResult<Uint128> {
    let incentive = IBC_RELAYER_INCENTIVE.load(deps.storage, denom.as_str()).unwrap_or(Uint128::new(DEFAULT_INCENTIVE));

    Ok(incentive)
}

pub fn get_total_stake_amount(deps: Deps) -> StdResult<Uint128> {
    TOTAL_STAKE_AMOUNT.load(deps.storage)
}

pub fn get_channel(deps: Deps, prefix: String) -> StdResult<String> {
    let channel = TOKEN_TRANSFER_CHANNELS.load(deps.storage, &prefix)?;

    Ok(channel)
}

pub fn get_packet_status(deps: Deps, nonce: u64) -> StdResult<PacketInfo> {
    let packet_info = PACKET_STATUS.load(deps.storage, nonce)?;

    Ok(packet_info)
}

pub fn get_config(deps: Deps) -> StdResult<Config> {
    let config = CONFIG.load(deps.storage)?;

    Ok(config)
}

pub fn get_latest_deposit_nonce(deps: Deps) -> StdResult<u64> {
    let deposit_nonce = DEPOSIT_NONCE.load(deps.storage)?;

    Ok(deposit_nonce)
}

pub fn get_all_pending_nonces(deps: Deps) -> StdResult<Vec<u64>> {
    let iter = PACKET_STATUS.range(deps.storage, None, None, Order::Descending);
    let mut pending_nonces: Vec<u64> = vec![];

    for item in iter {
        let (key, value) = item?;
        
        if value.status == PacketStatus::Expired {
            let sequence = value.sequence;
            let channel = value.channel;

            if sequence.is_none() || channel.is_none() {
                continue;
            }

            pending_nonces.push(key)
        }
    }

    Ok(pending_nonces)
}