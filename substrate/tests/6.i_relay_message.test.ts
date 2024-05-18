import { beforeAll, describe } from "@jest/globals";
// import { txSignAndSend } from "@727-ventures/typechain-types";
import { ReturnNumber } from "@dpowxconsensus/typechain-types";
import {
  NATIVE_HEX_ADDRESS,
  ss558AccountIdFromHexEncodedString,
  ss558AccountIdToHexEncodedString,
} from "./testHelpers";
import { ethers } from "ethers";
import { Accounts, Client } from "./client/client";
import { BN } from "bn.js";
import assert from "assert";
import { RelayDataMessage } from "../types/types-arguments/asset_forwarder";
import { getMsgHashWithMessage } from "./../utils/utils";

describe("i_relay", (client: Client = globalThis.client, accounts: Accounts = globalThis.accounts) => {
  const routerChainId = "router_9625-1";
  const routerMiddlewareBase =
    "router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt";
  const chainId = "aleph-testnet";

  beforeAll(async () => {
    if (!client || !accounts) {
      throw new Error("Global client setup failed");
    }
  });

  it("setup", async () => {
    await client.deployAssetForwarder(
      chainId,
      routerChainId,
      routerMiddlewareBase,
      accounts.alice.address
    );
    await client.deployMessageHandler();
    await client.deployToken("USDT", "USDT", 18, new BN("1000000000"));
    await client.deployToken("ROUTE", "ROUTE", 6, new BN("1000000000"));
    await client.deployToken("USDC", "USDC", 6, new BN("1000000000"));
  });

  it("i_relay_message_usdt_with_exec_flag_true", async () => {
    const destChainIdBytes =
      "0x3433313133000000000000000000000000000000000000000000000000000000";
    const recipient = Array.from(
      ethers.getBytes(
        ss558AccountIdToHexEncodedString(
          client.api,
          client.messageHandler.address
        )
      )
    );
    const message = [1, 2, 3, 4, 5, 6, 7, 9, 1, 2, 3];
    const tokenInfo = client.tokens["USDT"];
    const relayData: RelayDataMessage = {
      amount: new BN(10000),
      depositId: new BN(1123),
      destToken: tokenInfo.address,
      recipient,
      srcChainId: Array.from(
        Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
      ),
      message,
    };
    const forwarderRouterAddress = "forwarderRouterAddress";

    await tokenInfo.token.tx.approve(
      client.assetForwarder.address,
      relayData.amount
    );

    const beforeAliceTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.alice.address
    );
    const beforeRecipientTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      client.messageHandler.address
    );

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const tx = await client.assetForwarder.tx.iRelayMessage(
      relayData,
      forwarderRouterAddress
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertFundPaidMesssageEvent(
      client,
      tx.events[0],
      relayData,
      "0x",
      true,
      accounts.alice.address,
      forwarderRouterAddress,
      beforeDepositId,
      afterDepositId
    );

    const afterAliceTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.alice.address
    );
    const afterRecipientTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      client.messageHandler.address
    );

    assert(
      afterRecipientTokenBalance
        .sub(beforeRecipientTokenBalance)
        .eq(new BN(relayData.amount))
    );
    assert(
      beforeAliceTokenBalance
        .sub(afterAliceTokenBalance)
        .eq(new BN(relayData.amount))
    );
  });

  it("i_relay_message_usdt_with_exec_flag_false", async () => {
    const destChainIdBytes =
      "0x3433313133000000000000000000000000000000000000000000000000000000";
    const recipient = Array.from(
      ethers.getBytes(
        ss558AccountIdToHexEncodedString(client.api, accounts.bob.address)
      )
    );
    const message = [1, 2, 3, 4, 5, 6, 7, 9, 1, 2, 3];
    const tokenInfo = client.tokens["USDT"];
    const relayData: RelayDataMessage = {
      amount: new BN(10000),
      depositId: new BN(1123),
      destToken: tokenInfo.address,
      recipient,
      srcChainId: Array.from(
        Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
      ),
      message,
    };
    const forwarderRouterAddress = "forwarderRouterAddress";

    await tokenInfo.token.tx.approve(
      client.assetForwarder.address,
      relayData.amount
    );

    const beforeAliceTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.alice.address
    );
    const beforeRecipientTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.bob.address
    );

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const tx = await client.assetForwarder.tx.iRelayMessage(
      relayData,
      forwarderRouterAddress
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertFundPaidMesssageEvent(
      client,
      tx.events[0],
      relayData,
      "0x",
      false,
      accounts.alice.address,
      forwarderRouterAddress,
      beforeDepositId,
      afterDepositId
    );

    const afterAliceTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.alice.address
    );
    const afterRecipientTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.bob.address
    );

    assert(
      afterRecipientTokenBalance
        .sub(beforeRecipientTokenBalance)
        .eq(new BN(relayData.amount))
    );
    assert(
      beforeAliceTokenBalance
        .sub(afterAliceTokenBalance)
        .eq(new BN(relayData.amount))
    );
  });

  it("i_relay_native_with_exec_flag_true", async () => {
    const destChainIdBytes =
      "0x3433313133000000000000000000000000000000000000000000000000000000";
    const recipient = Array.from(
      ethers.getBytes(
        ss558AccountIdToHexEncodedString(
          client.api,
          client.messageHandler.address
        )
      )
    );
    const message = [1, 1, 1, 1, 1, 2, 3, 4];
    const relayData: RelayDataMessage = {
      amount: new BN(10000),
      depositId: new BN(1123),
      destToken: ss558AccountIdFromHexEncodedString(
        client.api,
        NATIVE_HEX_ADDRESS
      ),
      recipient,
      srcChainId: Array.from(
        Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
      ),
      message,
    };
    const forwarderRouterAddress = "forwarderRouterAddress";

    const beforeAliceNativeBalance = await client.nativeBalanceOf(
      accounts.alice.address
    );
    const beforeRecipientNativeBalance = await client.nativeBalanceOf(
      client.messageHandler.address
    );

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const tx = await client.assetForwarder.tx.iRelayMessage(
      relayData,
      forwarderRouterAddress,
      { value: relayData.amount }
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertFundPaidMesssageEvent(
      client,
      tx.events[0],
      relayData,
      "0x",
      true,
      accounts.alice.address,
      forwarderRouterAddress,
      beforeDepositId,
      afterDepositId
    );

    const afterAliceNativeBalance = await client.nativeBalanceOf(
      accounts.alice.address
    );
    const afterRecipientNativeBalance = await client.nativeBalanceOf(
      client.messageHandler.address
    );
    assert(
      afterRecipientNativeBalance
        .sub(beforeRecipientNativeBalance)
        .eq(new BN(relayData.amount))
    );
    // includes tx fee
    assert(
      beforeAliceNativeBalance
        .sub(afterAliceNativeBalance)
        .gt(new BN(relayData.amount))
    );
  });

  it("i_relay_native_with_exec_flag_false", async () => {
    const destChainIdBytes =
      "0x3433313133000000000000000000000000000000000000000000000000000000";
    const recipient = Array.from(
      ethers.getBytes(
        ss558AccountIdToHexEncodedString(client.api, accounts.bob.address)
      )
    );
    const message = [1, 1, 1, 1, 1, 2, 3, 4];
    const relayData: RelayDataMessage = {
      amount: new BN(10000),
      depositId: new BN(1123),
      destToken: ss558AccountIdFromHexEncodedString(
        client.api,
        NATIVE_HEX_ADDRESS
      ),
      recipient,
      srcChainId: Array.from(
        Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
      ),
      message,
    };
    const forwarderRouterAddress = "forwarderRouterAddress";

    const beforeAliceNativeBalance = await client.nativeBalanceOf(
      accounts.alice.address
    );
    const beforeRecipientNativeBalance = await client.nativeBalanceOf(
      accounts.bob.address
    );

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const tx = await client.assetForwarder.tx.iRelayMessage(
      relayData,
      forwarderRouterAddress,
      { value: relayData.amount }
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertFundPaidMesssageEvent(
      client,
      tx.events[0],
      relayData,
      "0x",
      false,
      accounts.alice.address,
      forwarderRouterAddress,
      beforeDepositId,
      afterDepositId
    );

    const afterAliceNativeBalance = await client.nativeBalanceOf(
      accounts.alice.address
    );
    const afterRecipientNativeBalance = await client.nativeBalanceOf(
      accounts.bob.address
    );
    assert(
      afterRecipientNativeBalance
        .sub(beforeRecipientNativeBalance)
        .eq(new BN(relayData.amount))
    );
    // includes tx fee
    assert(
      beforeAliceNativeBalance
        .sub(afterAliceNativeBalance)
        .gt(new BN(relayData.amount))
    );
  });
});

function assertFundPaidMesssageEvent(
  client: Client,
  fundPaidMessageEvent: any,
  relayData: RelayDataMessage,
  execData: string,
  execFlag: boolean,
  forwarder: string,
  forwarderRouterAddress: string,
  beforeDepositId: ReturnNumber,
  afterDepositId: ReturnNumber
) {
  assert(
    fundPaidMessageEvent.name ==
      "asset_forwarder::asset_forwarder::FundsPaidWithMessage"
  );
  assert(fundPaidMessageEvent.args.execFlag.toString() == execFlag.toString());
  assert(fundPaidMessageEvent.args.execData.toString() == execData);
  assert(
    fundPaidMessageEvent.args.messageHash.toString() ==
      getMsgHashWithMessage(
        client.api,
        relayData,
        client.assetForwarder.address
      )
  );
  assert(
    fundPaidMessageEvent.args.forwarder.toString() == forwarder.toString()
  );
  assert(
    fundPaidMessageEvent.args.nonce.toString() == afterDepositId.toString()
  );
  assert(
    fundPaidMessageEvent.args.depositId.toString() ==
      relayData.depositId.toString()
  );
  assert(
    fundPaidMessageEvent.args.srcChainId.toString() ==
      //@ts-ignore
      ethers.hexlify(Uint8Array.from(relayData.srcChainId)).toString()
  );
  assert(fundPaidMessageEvent.args.destToken.toString() == relayData.destToken);
  assert(
    fundPaidMessageEvent.args.destAmount.toString() ==
      relayData.amount.toString()
  );
  assert(
    fundPaidMessageEvent.args.forwarderRouterAddress.toString() ==
      forwarderRouterAddress.toString()
  );
  assert(beforeDepositId.rawNumber.add(new BN(1)).eq(afterDepositId.rawNumber));
}
