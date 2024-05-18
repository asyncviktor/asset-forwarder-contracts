import { ApiPromise, Keyring } from "@polkadot/api";
import { KeyringPair } from "@polkadot/keyring/types";
import AssetForwarder from "../types/contracts/asset_forwarder";
import assert from "assert";
import { increaseAllowanceIfNotThere } from "./deposit.relay";
import {
  RelayData,
  RelayDataMessage,
} from "../types/types-arguments/asset_forwarder";
const ethers = require("ethers");

export async function irelay(
  account: KeyringPair,
  api: ApiPromise,
  contract: string,
  token: string
) {
  let amount = 1;
  await increaseAllowanceIfNotThere(account, api, contract, token, amount);
  const assetForwarderInstance = new AssetForwarder(contract, account, api);

  const srcChainIdBytes =
    "0x3433313133000000000000000000000000000000000000000000000000000000";

  const relayData: RelayData = {
    amount,
    srcChainId: Array.from(
      Uint8Array.from(Buffer.from(srcChainIdBytes.slice(2), "hex"))
    ),
    depositId: 10000,
    destToken: token,
    recipient: Array.from(account.addressRaw),
  };
  const msg_hash = get_msg_hash(
    api,
    relayData,
    api.registry.createType("AccountId", contract).toU8a()
  );
  const forwarderAddress = "router_forwarder_address";
  const beforeEventNonce = (
    await assetForwarderInstance.query.getDepositNonce()
  ).value
    .unwrap()
    .toNumber();

  const tx = await assetForwarderInstance.tx.iRelay(
    relayData,
    forwarderAddress
  );
  const { block } = await api.rpc.chain.getBlock(tx.blockHash);
  console.log(
    `|| iRelay: Sent With TxHash: `,
    tx.txHash,
    ", BlockHash: ",
    tx.blockHash,
    ", BlockNumber: ",
    block.header.number.toString()
  );
  console.log(tx.events[0]);

  // assert event
  assert(
    tx.events[0].name == "asset_forwarder::asset_forwarder::FundsPaid",
    "tx.events[0].name == asset_forwarder::asset_forwarder::FundsPaid"
  );
  const args = tx.events[0].args;
  assert(
    args.forwarder == account.address,
    "args.forwarder == account.address"
  );
  assert(
    args.nonce.toString() == (beforeEventNonce + 1).toString(),
    "args.nonce == (beforeEventNonce + 1)"
  );
  assert(
    args.depositId.toString() == relayData.depositId.toString(),
    "args.depositId == relayData.depositId"
  );
  assert(
    args.srcChainId == srcChainIdBytes.toLowerCase(),
    "args.srcChainId == srcChainIdBytes"
  );
  assert(
    args.destToken.toString() == relayData.destToken.toString(),
    "args.destToken == relayData.destToken"
  );
  assert(
    args.destAmount.toString() == relayData.amount.toString(),
    "args.destAmount == relayData.destAmount"
  );
  assert(
    args.forwarderRouterAddress.toString() == forwarderAddress.toString(),
    "args.forwarderRouterAddress == forwarderRouterAddress"
  );
  assert(
    args.messageHash.toString() == msg_hash.toLowerCase(),
    "args.messageHash == msg_hash"
  );
}

export async function irelay_with_message(
  account: KeyringPair,
  api: ApiPromise,
  contract: string,
  token: string,
  messageHandler: string
) {
  let amount = 1;
  await increaseAllowanceIfNotThere(account, api, contract, token, amount);
  const assetForwarderInstance = new AssetForwarder(contract, account, api);

  const srcChainIdBytes =
    "0x3433313133000000000000000000000000000000000000000000000000000000";

  const relayData: RelayDataMessage = {
    amount,
    srcChainId: Array.from(
      Uint8Array.from(Buffer.from(srcChainIdBytes.slice(2), "hex"))
    ),
    depositId: 1,
    destToken: token,
    recipient: Array.from(
      api.registry.createType("AccountId", messageHandler).toU8a()
    ),
    message: [],
  };
  const msg_hash = get_msg_hash_with_message(
    api,
    relayData,
    api.registry.createType("AccountId", contract).toU8a()
  );
  const forwarderAddress = "router_forwarder_address";
  const beforeEventNonce = (
    await assetForwarderInstance.query.getDepositNonce()
  ).value
    .unwrap()
    .toNumber();

  const tx = await assetForwarderInstance.tx.iRelayMessage(
    relayData,
    forwarderAddress
  );
  const { block } = await api.rpc.chain.getBlock(tx.blockHash);
  console.log(
    `|| iRelay: Sent With TxHash: `,
    tx.txHash,
    ", BlockHash: ",
    tx.blockHash,
    ", BlockNumber: ",
    block.header.number.toString()
  );
  console.log(tx.events[0]);

  // assert event
  assert(
    tx.events[0].name ==
      "asset_forwarder::asset_forwarder::FundsPaidWithMessage",
    "tx.events[0].name == asset_forwarder::asset_forwarder::FundsPaidWithMessage"
  );
  const args = tx.events[0].args;
  assert(
    args.forwarder == account.address,
    "args.forwarder == account.address"
  );
  assert(
    args.nonce.toString() == (beforeEventNonce + 1).toString(),
    "args.nonce == (beforeEventNonce + 1)"
  );
  assert(
    args.depositId.toString() == relayData.depositId.toString(),
    "args.depositId == relayData.depositId"
  );
  assert(
    args.srcChainId == srcChainIdBytes.toLowerCase(),
    "args.srcChainId == srcChainIdBytes"
  );
  assert(
    args.destToken.toString() == relayData.destToken.toString(),
    "args.destToken == relayData.destToken"
  );
  assert(
    args.destAmount.toString() == relayData.amount.toString(),
    "args.destAmount == relayData.destAmount"
  );
  assert(
    args.forwarderRouterAddress.toString() == forwarderAddress.toString(),
    "args.forwarderRouterAddress == forwarderRouterAddress"
  );
  assert(
    args.messageHash.toString() == msg_hash.toLowerCase(),
    "args.messageHash == msg_hash"
  );

  //instead of assert it can be printed
  assert(args.execFlag == false, "args.execFlag == false");
  assert(args.execData == "0x", "args.execData == execData");
}

// --- ----- ---- utils
function get_msg_hash(
  api: ApiPromise,
  relayData: RelayData,
  contractAddress: Uint8Array
) {
  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    ["uint256", "bytes32", "uint256", "string", "string", "string"],
    [
      relayData.amount,
      toHex(relayData.srcChainId),
      relayData.depositId,
      ss558AccountIdToHexEncodedString(api, relayData.destToken.toString()),
      toHex(relayData.recipient),
      toHex(contractAddress),
    ]
  );
  return ethers.keccak256(msg);
}

function get_msg_hash_with_message(
  api: ApiPromise,
  relayData: RelayDataMessage,
  contractAddress: Uint8Array
) {
  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    ["uint256", "bytes32", "uint256", "string", "string", "string", "bytes"],
    [
      relayData.amount,
      toHex(relayData.srcChainId),
      relayData.depositId,
      ss558AccountIdToHexEncodedString(api, relayData.destToken.toString()),
      toHex(relayData.recipient),
      toHex(contractAddress),
      toHex(relayData.message),
    ]
  );
  return ethers.keccak256(msg);
}

function toHex(data: any) {
  return "0x" + Buffer.from(data).toString("hex");
}

function ss558AccountIdToHexEncodedString(
  api: ApiPromise,
  accountId: string
): string {
  return (
    "0x" +
    Buffer.from(
      api.registry.createType("AccountId", accountId).toU8a()
    ).toString("hex")
  );
}
