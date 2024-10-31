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
import { RelayData } from "../types/types-arguments/asset_forwarder";
import { getMsgHash } from "./../utils/utils";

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
    await client.deployToken("USDT", "USDT", 18, new BN("1000000000"));
    await client.deployToken("ROUTE", "ROUTE", 6, new BN("1000000000"));
    await client.deployToken("USDC", "USDC", 6, new BN("1000000000"));
  });

  it("i_relay_usdt", async () => {
    const destChainIdBytes =
      "0x3433313133000000000000000000000000000000000000000000000000000000";
    const recipient = Array.from(
      ethers.getBytes(
        ss558AccountIdToHexEncodedString(client.api, accounts.bob.address)
      )
    );
    const tokenInfo = client.tokens["USDT"];
    const relayData: RelayData = {
      amount: new BN(10000),
      depositId: new BN(1123),
      destToken: tokenInfo.address,
      recipient,
      srcChainId: Array.from(
        Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
      ),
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
    const tx = await client.assetForwarder.tx.iRelay(
      relayData,
      forwarderRouterAddress
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertFundPaidEvent(
      client,
      tx.events[0],
      relayData,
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

  it("i_relay_native", async () => {
    const destChainIdBytes =
      "0x3433313133000000000000000000000000000000000000000000000000000000";
    const recipient = Array.from(
      ethers.getBytes(
        ss558AccountIdToHexEncodedString(client.api, accounts.bob.address)
      )
    );
    const relayData: RelayData = {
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
    const tx = await client.assetForwarder.tx.iRelay(
      relayData,
      forwarderRouterAddress,
      { value: relayData.amount }
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertFundPaidEvent(
      client,
      tx.events[0],
      relayData,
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

function assertFundPaidEvent(
  client: Client,
  fundPaidEvent: any,
  relayData: RelayData,
  forwarder: string,
  forwarderRouterAddress: string,
  beforeDepositId: ReturnNumber,
  afterDepositId: ReturnNumber
) {
  assert(fundPaidEvent.name == "asset_forwarder::asset_forwarder::FundsPaid");
  assert(
    fundPaidEvent.args.messageHash.toString() ==
      getMsgHash(client.api, relayData, client.assetForwarder.address)
  );
  assert(fundPaidEvent.args.forwarder.toString() == forwarder.toString());
  assert(fundPaidEvent.args.nonce.toString() == afterDepositId.toString());
  assert(
    fundPaidEvent.args.depositId.toString() == relayData.depositId.toString()
  );
  assert(
    fundPaidEvent.args.srcChainId.toString() ==
      //@ts-ignore
      ethers.hexlify(Uint8Array.from(relayData.srcChainId)).toString()
  );
  assert(fundPaidEvent.args.destToken.toString() == relayData.destToken);
  assert(
    fundPaidEvent.args.destAmount.toString() == relayData.amount.toString()
  );
  assert(
    fundPaidEvent.args.forwarderRouterAddress.toString() ==
      forwarderRouterAddress.toString()
  );
  assert(beforeDepositId.rawNumber.add(new BN(1)).eq(afterDepositId.rawNumber));
}
