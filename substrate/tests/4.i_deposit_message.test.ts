import { beforeAll, describe } from "@jest/globals";
// import { txSignAndSend } from "@727-ventures/typechain-types";
import { ReturnNumber, txSignAndSend } from "@dpowxconsensus/typechain-types";
import { ss558AccountIdFromHexEncodedString } from "./testHelpers";
import { ethers } from "ethers";
import { Accounts, Client } from "./client/client";
import { BN } from "bn.js";
import assert from "assert";
import { DepositData } from "../types/types-arguments/asset_forwarder";

describe("i_deposit_message", (client: Client = globalThis.client, accounts: Accounts = globalThis.accounts) => {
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

  it("i_deposit_message_usdt", async () => {
    const destChainIdBytes =
      "0x3433313133000000000000000000000000000000000000000000000000000000";
    const dstToken = "0x1C609537a32630c054202e2B089B9Da268667C5D";
    const recipient = "0x1c609537a32630c054202e2b089b9da268667c5d";
    const tokenInfo = client.tokens["USDT"];
    const depositData = {
      partnerId: 1,
      amount: new BN(10000),
      destAmount: new BN(1),
      srcToken: tokenInfo.address,
      refundRecipient: accounts.alice.address,
      destChainIdBytes: Array.from(
        Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
      ),
    };

    await tokenInfo.token.tx.approve(
      client.assetForwarder.address,
      depositData.amount
    );

    const beforeAliceTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.alice.address
    );
    const beforeAfTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      client.assetForwarder.address
    );
    const message = [1, 2, 3, 4];

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const tx = await client.assetForwarder.tx.iDepositMessage(
      depositData,
      Array.from(ethers.getBytes(dstToken)),
      Array.from(ethers.getBytes(recipient)),
      message
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertIDepositMessageEvent(
      tx.events[0],
      depositData,
      recipient,
      dstToken,
      ethers.hexlify(Uint8Array.from(message)),
      beforeDepositId,
      afterDepositId
    );

    const afterAliceTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.alice.address
    );
    const afterAfTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      client.assetForwarder.address
    );

    assert(
      afterAfTokenBalance.sub(beforeAfTokenBalance).eq(depositData.amount)
    );
    assert(
      beforeAliceTokenBalance.sub(afterAliceTokenBalance).eq(depositData.amount)
    );
  });

  it("i_deposit_message_native", async () => {
    const destChainIdBytes =
      "0x3433313133000000000000000000000000000000000000000000000000000000";
    const dstToken = "0x1C609537a32630c054202e2B089B9Da268667C5D";
    const recipient = "0x1c609537a32630c054202e2b089b9da268667c5d";
    const depositData = {
      partnerId: 1,
      amount: new BN(10000),
      destAmount: new BN(1),
      srcToken: ss558AccountIdFromHexEncodedString(
        client.api,
        ethers.hexlify(
          Uint8Array.from([
            0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
            0, 0, 0, 0, 0, 0, 0, 0, 0,
          ])
        )
      ),
      refundRecipient: accounts.alice.address,
      destChainIdBytes: Array.from(
        Uint8Array.from(Buffer.from(destChainIdBytes.slice(2), "hex"))
      ),
    };
    const message = [1, 2, 3, 4, 4, 5, 5, 5, 5, 5, 5, 5];

    const beforeAliceNativeBalance = await client.nativeBalanceOf(
      accounts.alice.address
    );
    const beforeAfNativeBalance = await client.nativeBalanceOf(
      client.assetForwarder.address
    );

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const tx = await client.assetForwarder.tx.iDepositMessage(
      depositData,
      Array.from(ethers.getBytes(dstToken)),
      Array.from(ethers.getBytes(recipient)),
      message,
      {
        value: depositData.amount,
      }
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertIDepositMessageEvent(
      tx.events[0],
      depositData,
      recipient,
      dstToken,
      ethers.hexlify(Uint8Array.from(message)),
      beforeDepositId,
      afterDepositId
    );

    const afterAliceNativeBalance = await client.nativeBalanceOf(
      accounts.alice.address
    );
    const afterAfNativeBalance = await client.nativeBalanceOf(
      client.assetForwarder.address
    );

    assert(
      afterAfNativeBalance.sub(beforeAfNativeBalance).eq(depositData.amount)
    );
    // includes tx fee
    assert(
      beforeAliceNativeBalance
        .sub(afterAliceNativeBalance)
        .gt(depositData.amount)
    );
  });
});

function assertIDepositMessageEvent(
  fundsDepositedMessageEvent: any,
  depositData: DepositData,
  recipient: string,
  dstToken: string,
  message: string,
  beforeDepositId: ReturnNumber,
  afterDepositId: ReturnNumber
) {
  assert(
    fundsDepositedMessageEvent.name ==
      "asset_forwarder::asset_forwarder::FundsDepositedWithMessage"
  );
  assert(
    fundsDepositedMessageEvent.args.message.toString() == message.toString()
  );

  assert(
    fundsDepositedMessageEvent.args.amount.toString() ==
      depositData.amount.toString()
  );
  assert(
    fundsDepositedMessageEvent.args.destAmount.toString() ==
      depositData.destAmount.toString()
  );
  assert(
    fundsDepositedMessageEvent.args.srcToken.toString() == depositData.srcToken
  );
  assert(
    fundsDepositedMessageEvent.args.recipient.toString() ==
      recipient.toString().toLowerCase()
  );
  assert(
    fundsDepositedMessageEvent.args.depositor.toString() ==
      depositData.refundRecipient.toString()
  );
  assert(
    fundsDepositedMessageEvent.args.destToken.toString() ==
      dstToken.toString().toLowerCase()
  );
  assert(
    fundsDepositedMessageEvent.args.depositId.toString() ==
      afterDepositId.toString()
  );
  assert(beforeDepositId.rawNumber.add(new BN(1)).eq(afterDepositId.rawNumber));
}
