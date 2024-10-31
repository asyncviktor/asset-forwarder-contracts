import { beforeAll, describe } from "@jest/globals";
// import { txSignAndSend } from "@727-ventures/typechain-types";
import { ReturnNumber } from "@dpowxconsensus/typechain-types";
import {
  NATIVE_HEX_ADDRESS,
  ss558AccountIdFromHexEncodedString,
} from "./testHelpers";
import { ethers } from "ethers";
import { Accounts, Client } from "./client/client";
import { BN } from "bn.js";
import assert from "assert";

describe("i_deposit_info", (client: Client = globalThis.client, accounts: Accounts = globalThis.accounts) => {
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

  it("i_deposit_info_initiate_withdrawal", async () => {
    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const feeAmount = new BN(122);
    const depositId = new BN(100);
    const srcToken = ss558AccountIdFromHexEncodedString(
      client.api,
      NATIVE_HEX_ADDRESS
    );
    const tx = await client.assetForwarder.tx.iDepositInfoUpdate(
      srcToken,
      feeAmount,
      depositId,
      true
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertIDepositInfoEvent(
      tx.events[0],
      srcToken,
      new BN(0),
      depositId,
      true,
      accounts.alice.address.toString(),
      beforeDepositId,
      afterDepositId
    );
  });

  it("i_deposit_info_usdt_as_fee", async () => {
    const tokenInfo = client.tokens["USDT"];
    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const beforeAliceTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      accounts.alice.address
    );
    const beforeAfTokenBalance = await client.tokenBalanceOf(
      tokenInfo.token,
      client.assetForwarder.address
    );
    const feeAmount = new BN(122);
    const depositId = new BN(100);
    await tokenInfo.token.tx.approve(client.assetForwarder.address, feeAmount);
    const tx = await client.assetForwarder.tx.iDepositInfoUpdate(
      tokenInfo.address,
      feeAmount,
      depositId,
      false
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertIDepositInfoEvent(
      tx.events[0],
      tokenInfo.address,
      feeAmount,
      depositId,
      false,
      accounts.alice.address.toString(),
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

    assert(afterAfTokenBalance.sub(beforeAfTokenBalance).eq(feeAmount));
    assert(beforeAliceTokenBalance.sub(afterAliceTokenBalance).eq(feeAmount));
  });

  it("i_deposit_info_native_as_fee", async () => {
    const srcToken = ss558AccountIdFromHexEncodedString(
      client.api,
      ethers.hexlify(
        Uint8Array.from([
          0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
          0, 0, 0, 0, 0, 0, 0, 0, 0,
        ])
      )
    );
    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    const beforeAliceNativeBalance = await client.nativeBalanceOf(
      accounts.alice.address
    );
    const beforeAfNativeBalance = await client.nativeBalanceOf(
      client.assetForwarder.address
    );
    const feeAmount = new BN(122);
    const depositId = new BN(100);
    const tx = await client.assetForwarder.tx.iDepositInfoUpdate(
      srcToken,
      feeAmount,
      depositId,
      false,
      {
        value: feeAmount,
      }
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assertIDepositInfoEvent(
      tx.events[0],
      srcToken,
      feeAmount,
      depositId,
      false,
      accounts.alice.address.toString(),
      beforeDepositId,
      afterDepositId
    );

    const afterAliceNativeBalance = await client.nativeBalanceOf(
      accounts.alice.address
    );
    const afterAfNativeBalance = await client.nativeBalanceOf(
      client.assetForwarder.address
    );

    assert(afterAfNativeBalance.sub(beforeAfNativeBalance).eq(feeAmount));
    // includes tx fee
    assert(beforeAliceNativeBalance.sub(afterAliceNativeBalance).gt(feeAmount));
  });
});

function assertIDepositInfoEvent(
  iDepositInfoUpdateEvent: any,
  srcToken: string,
  feeAmount: any,
  depositId: any,
  initializeWithdrawal: boolean,
  depositor: string,
  beforeDepositId: ReturnNumber,
  afterDepositId: ReturnNumber
) {
  assert(
    iDepositInfoUpdateEvent.name ==
      "asset_forwarder::asset_forwarder::DepositInfoUpdate"
  );
  assert(
    iDepositInfoUpdateEvent.args.srcToken.toString() == srcToken.toString()
  );
  assert(
    iDepositInfoUpdateEvent.args.feeAmount.toString() == feeAmount.toString()
  );
  assert(
    iDepositInfoUpdateEvent.args.depositId.toString() == depositId.toString()
  );
  assert(
    iDepositInfoUpdateEvent.args.initiateWithdrawal.toString() ==
      initializeWithdrawal.toString()
  );
  assert(
    iDepositInfoUpdateEvent.args.depositor.toString() == depositor.toString()
  );
  assert(
    iDepositInfoUpdateEvent.args.eventNonce.toString() ==
      afterDepositId.toString()
  );
  assert(beforeDepositId.rawNumber.add(new BN(1)).eq(afterDepositId.rawNumber));
}
