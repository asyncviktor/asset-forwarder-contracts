import { ApiPromise } from "@polkadot/api";
import { KeyringPair } from "@polkadot/keyring/types";
import Token from "../types/contracts/token";
import AssetForwarder from "../types/contracts/asset_forwarder";
import { DepositData } from "../types/types-arguments/asset_forwarder";
import assert from "assert";
import { increaseAllowanceIfNotThere } from "./deposit.relay";

const destToken = "0x1C609537a32630c054202e2B089B9Da268667C5D";
export async function isend(
  account: KeyringPair,
  api: ApiPromise,
  contract: string,
  token: string
) {
  const destChainIdBytes =
    "0x3433313133000000000000000000000000000000000000000000000000000000";
  let amount = 1;
  let destAmount = 100000000;
  const tokenInstance = new Token(token, account, api);

  const assetForwarderInstance = new AssetForwarder(contract, account, api);

  await increaseAllowanceIfNotThere(account, api, contract, token, amount);

  const beforeBalance = (await tokenInstance.query.balanceOf(contract)).value
    .unwrap()
    .toNumber();

  console.log("ISend: Sending tx");
  let depositData: DepositData = {
    partnerId: 1,
    amount,
    destAmount,
    srcToken: token,
    refundRecipient: account.address,
    destChainIdBytes: Array.from(
      Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
    ),
  };
  const beforeDepositId = (
    await assetForwarderInstance.query.getDepositNonce()
  ).value
    .unwrap()
    .toNumber();

  const recipient = "0x1c609537a32630c054202e2b089b9da268667c5d";
  const tx = await assetForwarderInstance.tx.iDeposit(
    depositData,
    Array.from(Uint8Array.from(Buffer.from(destToken.slice(2), "hex"))),
    Array.from(Uint8Array.from(Buffer.from(recipient.slice(2), "hex")))
  );
  const { block } = await api.rpc.chain.getBlock(tx.blockHash);
  console.log(
    `|| iDeposit tx sent with txHash: `,
    tx.txHash,
    ", BlockHash: ",
    tx.blockHash,
    ", BlockNumber: ",
    block.header.number.toString(),
    " ||"
  );
  console.log(tx.events[0]);

  const aftersBalance = (await tokenInstance.query.balanceOf(contract)).value
    .unwrap()
    .toNumber();
  assert(
    aftersBalance - beforeBalance == amount,
    "AssetForwarder: beforeBalance + amount != aftersBalance "
  );
  assert(tx.from == account.address, "tx.from == account.address");

  // assert event
  assert(
    tx.events[0].name == "asset_forwarder::asset_forwarder::FundsDeposited",
    "tx.events[0].name == FundsDeposited"
  );
  const args = tx.events[0].args;
  assert(
    args.destChainIdBytes == destChainIdBytes,
    "args.destChainIdBytes == depositData.destChainIdBytes"
  );
  assert(
    args.srcToken == depositData.srcToken.toString(),
    "args.srcToken == depositData.srcToken"
  );
  assert(
    args.recipient == recipient.toLowerCase(),
    "args.recipient == recipient"
  );
  assert(
    args.depositor == account.address,
    "args.depositor == account.address"
  );
  assert(
    args.destToken == destToken.toLowerCase(),
    "args.destToken == destToken"
  );
  assert(
    args.depositId.toString() == (beforeDepositId + 1).toString(),
    "args.depositId == depositData.depositId"
  );
  assert(
    args.partnerId.toString() == depositData.partnerId.toString(),
    "args.partnerId == depositData.partnerId"
  );
  assert(
    args.destAmount.toString() == depositData.destAmount.toString(),
    "args.destAmount == depositData.destAmount"
  );
}

export async function isend_with_message(
  account: KeyringPair,
  api: ApiPromise,
  contract: string,
  token: string
) {
  const destChainIdBytes =
    "0x3433313133000000000000000000000000000000000000000000000000000000";
  let amount = 1000000000;
  let destAmount = 100000000;
  const tokenInstance = new Token(token, account, api);
  const assetForwarderInstance = new AssetForwarder(contract, account, api);
  await increaseAllowanceIfNotThere(account, api, contract, token, amount);

  const beforeBalance = (await tokenInstance.query.balanceOf(contract)).value
    .unwrap()
    .toNumber();

  console.log("IDepositMessage: Sending tx");
  let depositData: DepositData = {
    partnerId: 1,
    amount,
    destAmount,
    srcToken: token,
    refundRecipient: account.address,
    destChainIdBytes: Array.from(
      Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
    ),
  };
  const beforeDepositId = (
    await assetForwarderInstance.query.getDepositNonce()
  ).value
    .unwrap()
    .toNumber();

  const recipient = "0x1c609537a32630c054202e2b089b9da268667c5d";
  const message =
    "0x1c609537a32630c054202e2b089b9da268667c5d1c609537a32630c054202e2b089b9da268667c5d1c609537a32630c054202e2b089b9da268667c5d";
  const tx = await assetForwarderInstance.tx.iDepositMessage(
    depositData,
    Array.from(Uint8Array.from(Buffer.from(destToken.slice(2), "hex"))),
    Array.from(Uint8Array.from(Buffer.from(recipient.slice(2), "hex"))),
    Array.from(Uint8Array.from(Buffer.from(message.slice(2), "hex")))
  );
  const { block } = await api.rpc.chain.getBlock(tx.blockHash);
  console.log(
    `|| iDepositMessage tx sent with txHash: `,
    tx.txHash,
    ", BlockHash: ",
    tx.blockHash,
    ", BlockNumber: ",
    block.header.number.toString(),
    " ||"
  );
  console.log(tx.events[0]);

  const aftersBalance = (await tokenInstance.query.balanceOf(contract)).value
    .unwrap()
    .toNumber();
  assert(
    aftersBalance - beforeBalance == amount,
    "AssetForwarder: beforeBalance + amount != aftersBalance "
  );
  assert(tx.from == account.address, "tx.from == account.address");

  // assert event
  assert(
    tx.events[0].name ==
      "asset_forwarder::asset_forwarder::FundsDepositedWithMessage",
    "tx.events[0].name == asset_forwarder::asset_forwarder::FundsDepositedWithMessage"
  );
  const args = tx.events[0].args;
  assert(
    args.destChainIdBytes == destChainIdBytes,
    "args.destChainIdBytes == depositData.destChainIdBytes"
  );
  assert(args.message == message.toLowerCase(), "args.message == message");
  assert(
    args.srcToken == depositData.srcToken.toString(),
    "args.srcToken == depositData.srcToken"
  );
  assert(
    args.recipient == recipient.toLowerCase(),
    "args.recipient == recipient"
  );
  assert(
    args.depositor == account.address,
    "args.depositor == account.address"
  );
  assert(
    args.destToken == destToken.toLowerCase(),
    "args.destToken == destToken"
  );
  assert(
    args.depositId.toString() == (beforeDepositId + 1).toString(),
    "args.depositId == depositData.depositId"
  );
  assert(
    args.partnerId.toString() == depositData.partnerId.toString(),
    "args.partnerId == depositData.partnerId"
  );
  assert(
    args.destAmount.toString() == depositData.destAmount.toString(),
    "args.destAmount == depositData.destAmount"
  );
}

export async function isend_info_update(
  account: KeyringPair,
  api: ApiPromise,
  contract: string,
  token: string
) {
  let amount = 1000000000;
  const assetForwarderInstance = new AssetForwarder(contract, account, api);
  const tokenInstance = new Token(token, account, api);

  await increaseAllowanceIfNotThere(account, api, contract, token, amount);

  const beforeBalance = (await tokenInstance.query.balanceOf(contract)).value
    .unwrap()
    .toNumber();

  console.log("IdepositInfoUpdate: Sending tx");
  const depositId = 1;
  const initiateWithdrawal = false;
  if (initiateWithdrawal && amount > 0)
    throw new Error("initiateWithdrawal is true, fee amount should be zero");

  const beforeEventNonce = (
    await assetForwarderInstance.query.getDepositNonce()
  ).value
    .unwrap()
    .toNumber();

  const tx = await assetForwarderInstance.tx.iDepositInfoUpdate(
    token,
    amount,
    depositId,
    initiateWithdrawal
  );
  console.log(
    `|| idepositInfoUpdate tx sent with txHash: `,
    tx.txHash,
    ", BlockHash: ",
    tx.blockHash,
    " ||"
  );

  const aftersBalance = (await tokenInstance.query.balanceOf(contract)).value
    .unwrap()
    .toNumber();
  if (!initiateWithdrawal)
    assert(
      aftersBalance - beforeBalance == amount,
      "AssetForwarder: beforeBalance + amount != aftersBalance, in case of incresing fee"
    );
  else
    assert(
      aftersBalance == beforeBalance,
      "AssetForwarder: aftersBalance != beforeBalance, in case of withdrawal"
    );

  // assert event
  assert(
    tx.events[0].name == "asset_forwarder::asset_forwarder::DepositInfoUpdate",
    "tx.events[0].name == asset_forwarder::asset_forwarder::DepositInfoUpdate"
  );
  const args = tx.events[0].args;
  assert(args.srcToken == token.toString(), "args.srcToken == token");
  assert(
    args.feeAmount.toString() == amount.toString(),
    "args.feeAmount == amount"
  );
  assert(
    args.depositId.toString() == depositId.toString(),
    "args.depositId == depositId"
  );
  assert(
    args.eventNonce.toString() == (beforeEventNonce + 1).toString(),
    "args.eventNonce == depositData.eventNonce"
  );
  assert(
    args.initiateWithdrawal == initiateWithdrawal,
    "args.initiateWithdrawal == depositData.initiateWithdrawal"
  );
  assert(
    args.depositor == account.address,
    "args.depositor == account.address"
  );
}
