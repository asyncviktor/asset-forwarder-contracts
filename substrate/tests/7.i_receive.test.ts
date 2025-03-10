import { beforeAll, describe } from "@jest/globals";
// import { txSignAndSend } from "@727-ventures/typechain-types";
import { ReturnNumber } from "@dpowxconsensus/typechain-types";
import {
  NATIVE_HEX_ADDRESS,
  ss558AccountIdFromHexEncodedString,
  ss558AccountIdToHexEncodedString,
} from "./testHelpers";
import { ethers, toUtf8Bytes } from "ethers";
import { Accounts, Client } from "./client/client";
import { BN } from "bn.js";
import assert from "assert";
import { RelayData } from "../types/types-arguments/asset_forwarder";
import { getMsgHash } from "./../utils/utils";
import Token from "./../types/contracts/token";

describe("i_receive", (client: Client = globalThis.client, accounts: Accounts = globalThis.accounts) => {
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

  it("deposit_sufficient_tokens_and_native_coin_for_i_receive", async () => {
    const keys = Object.keys(client.tokens);
    for (let idx = 0; idx < keys.length; idx++) {
      const tokenInfo = client.tokens[keys[idx]];
      await tokenInfo.token.tx.transfer(
        client.assetForwarder.address,
        new BN("10000000").mul(new BN(10).pow(new BN(tokenInfo.decimals))),
        []
      );
    }

    const transfer = client.api.tx.balances.transferAllowDeath(
      client.assetForwarder.address,
      new BN("10000000").mul(new BN(10).pow(new BN(9)))
    );
    await transfer.signAndSend(client.signer);
  });

  it("i_receive_only_tokens_(usdc and usdt)", async () => {
    const usdtTokenInfo = client.tokens["USDT"];
    const usdcTokenInfo = client.tokens["USDC"];

    const requetSender = Array.from(toUtf8Bytes(routerMiddlewareBase));
    const srcChainId = Array.from(toUtf8Bytes(routerChainId));

    const recipient = accounts.bob.address;
    const tokens = [
      ss558AccountIdToHexEncodedString(client.api, usdtTokenInfo.address),
      ss558AccountIdToHexEncodedString(client.api, usdcTokenInfo.address),
    ];
    const amounts = [11200, 1235578];

    const packet = getIReceivePacket(
      client,
      ss558AccountIdToHexEncodedString(client.api, recipient),
      tokens,
      amounts
    );
    const beforeBalances = [];
    for (let idx = 0; idx < tokens.length; idx++) {
      let a: any, b: any;
      if (tokens[idx] != NATIVE_HEX_ADDRESS) {
        a = await client.tokenBalanceOf(
          new Token(
            ss558AccountIdFromHexEncodedString(client.api, tokens[idx]),
            client.signer,
            client.api
          ),
          client.assetForwarder.address
        );
        b = await client.tokenBalanceOf(
          new Token(tokens[idx], client.signer, client.api),
          recipient
        );
      } else {
        a = await client.nativeBalanceOf(client.assetForwarder.address);
        b = await client.nativeBalanceOf(recipient);
      }
      assert(a.gt(new BN(amounts[idx])));
      beforeBalances.push([a, b]);
    }

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    await client.assetForwarder.tx.iReceive(
      requetSender,
      Array.from(ethers.getBytes(packet)),
      srcChainId
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assert(afterDepositId.toString() == beforeDepositId.toString());

    for (let idx = 0; idx < tokens.length; idx++) {
      let afterAssetForwarderBalance: any, afterRecipientBalance: any;
      if (tokens[idx] != NATIVE_HEX_ADDRESS) {
        afterAssetForwarderBalance = await client.tokenBalanceOf(
          new Token(
            ss558AccountIdFromHexEncodedString(client.api, tokens[idx]),
            client.signer,
            client.api
          ),
          client.assetForwarder.address
        );
        afterRecipientBalance = await client.tokenBalanceOf(
          new Token(tokens[idx], client.signer, client.api),
          recipient
        );
      } else {
        afterAssetForwarderBalance = await client.nativeBalanceOf(
          client.assetForwarder.address
        );
        afterRecipientBalance = await client.nativeBalanceOf(recipient);
      }
      const [beforeAssetForwarderBalance, beforeRecipientBalance] =
        beforeBalances[idx];
      assert(
        afterRecipientBalance
          .sub(beforeRecipientBalance)
          .eq(new BN(amounts[idx]))
      );
      assert(
        beforeAssetForwarderBalance
          .sub(afterAssetForwarderBalance)
          .eq(new BN(amounts[idx]))
      );
    }
  });

  it("i_receive_only_native", async () => {
    const requetSender = Array.from(toUtf8Bytes(routerMiddlewareBase));
    const srcChainId = Array.from(toUtf8Bytes(routerChainId));

    const recipient = accounts.bob.address;
    const tokens = [NATIVE_HEX_ADDRESS];
    const amounts = [11200190];

    const packet = getIReceivePacket(
      client,
      ss558AccountIdToHexEncodedString(client.api, recipient),
      tokens,
      amounts
    );
    const beforeBalances = [];
    for (let idx = 0; idx < tokens.length; idx++) {
      let a: any, b: any;
      if (tokens[idx] != NATIVE_HEX_ADDRESS) {
        a = await client.tokenBalanceOf(
          new Token(
            ss558AccountIdFromHexEncodedString(client.api, tokens[idx]),
            client.signer,
            client.api
          ),
          client.assetForwarder.address
        );
        b = await client.tokenBalanceOf(
          new Token(tokens[idx], client.signer, client.api),
          recipient
        );
      } else {
        a = await client.nativeBalanceOf(client.assetForwarder.address);
        b = await client.nativeBalanceOf(recipient);
      }
      assert(a.gt(new BN(amounts[idx])));
      beforeBalances.push([a, b]);
    }

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    await client.assetForwarder.tx.iReceive(
      requetSender,
      Array.from(ethers.getBytes(packet)),
      srcChainId
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assert(afterDepositId.toString() == beforeDepositId.toString());

    for (let idx = 0; idx < tokens.length; idx++) {
      let afterAssetForwarderBalance: any, afterRecipientBalance: any;
      if (tokens[idx] != NATIVE_HEX_ADDRESS) {
        afterAssetForwarderBalance = await client.tokenBalanceOf(
          new Token(
            ss558AccountIdFromHexEncodedString(client.api, tokens[idx]),
            client.signer,
            client.api
          ),
          client.assetForwarder.address
        );
        afterRecipientBalance = await client.tokenBalanceOf(
          new Token(tokens[idx], client.signer, client.api),
          recipient
        );
      } else {
        afterAssetForwarderBalance = await client.nativeBalanceOf(
          client.assetForwarder.address
        );
        afterRecipientBalance = await client.nativeBalanceOf(recipient);
      }
      const [beforeAssetForwarderBalance, beforeRecipientBalance] =
        beforeBalances[idx];
      assert(
        afterRecipientBalance
          .sub(beforeRecipientBalance)
          .eq(new BN(amounts[idx]))
      );
      assert(
        beforeAssetForwarderBalance
          .sub(afterAssetForwarderBalance)
          .eq(new BN(amounts[idx]))
      );
    }
  });

  it("i_receive_native_and_tokens(usdc and usdt and route)", async () => {
    const usdtTokenInfo = client.tokens["USDT"];
    const usdcTokenInfo = client.tokens["USDC"];
    const routeTokenInfo = client.tokens["ROUTE"];

    const requetSender = Array.from(toUtf8Bytes(routerMiddlewareBase));
    const srcChainId = Array.from(toUtf8Bytes(routerChainId));

    const recipient = accounts.bob.address;
    const tokens = [
      ss558AccountIdToHexEncodedString(client.api, usdtTokenInfo.address),
      NATIVE_HEX_ADDRESS,
      ss558AccountIdToHexEncodedString(client.api, usdcTokenInfo.address),
      ss558AccountIdToHexEncodedString(client.api, routeTokenInfo.address),
    ];
    const amounts = [11200190, 11200328490, 2342311200190, 1324211200190];

    const packet = getIReceivePacket(
      client,
      ss558AccountIdToHexEncodedString(client.api, recipient),
      tokens,
      amounts
    );
    const beforeBalances = [];
    for (let idx = 0; idx < tokens.length; idx++) {
      let a: any, b: any;
      if (tokens[idx] != NATIVE_HEX_ADDRESS) {
        a = await client.tokenBalanceOf(
          new Token(
            ss558AccountIdFromHexEncodedString(client.api, tokens[idx]),
            client.signer,
            client.api
          ),
          client.assetForwarder.address
        );
        b = await client.tokenBalanceOf(
          new Token(tokens[idx], client.signer, client.api),
          recipient
        );
      } else {
        a = await client.nativeBalanceOf(client.assetForwarder.address);
        b = await client.nativeBalanceOf(recipient);
      }
      assert(a.gt(new BN(amounts[idx])));
      beforeBalances.push([a, b]);
    }

    const beforeDepositId = (
      await client.assetForwarder.query.getDepositNonce()
    ).value.ok;
    await client.assetForwarder.tx.iReceive(
      requetSender,
      Array.from(ethers.getBytes(packet)),
      srcChainId
    );
    const afterDepositId = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    assert(afterDepositId.toString() == beforeDepositId.toString());

    for (let idx = 0; idx < tokens.length; idx++) {
      let afterAssetForwarderBalance: any, afterRecipientBalance: any;
      if (tokens[idx] != NATIVE_HEX_ADDRESS) {
        afterAssetForwarderBalance = await client.tokenBalanceOf(
          new Token(
            ss558AccountIdFromHexEncodedString(client.api, tokens[idx]),
            client.signer,
            client.api
          ),
          client.assetForwarder.address
        );
        afterRecipientBalance = await client.tokenBalanceOf(
          new Token(tokens[idx], client.signer, client.api),
          recipient
        );
      } else {
        afterAssetForwarderBalance = await client.nativeBalanceOf(
          client.assetForwarder.address
        );
        afterRecipientBalance = await client.nativeBalanceOf(recipient);
      }
      const [beforeAssetForwarderBalance, beforeRecipientBalance] =
        beforeBalances[idx];
      assert(
        afterRecipientBalance
          .sub(beforeRecipientBalance)
          .eq(new BN(amounts[idx]))
      );
      assert(
        beforeAssetForwarderBalance
          .sub(afterAssetForwarderBalance)
          .eq(new BN(amounts[idx]))
      );
    }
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

function getIReceivePacket(
  client: Client,
  recipient: string,
  tokens: string[],
  amounts: (string | number)[]
): string {
  return new ethers.AbiCoder().encode(
    ["string", "string[]", "uint256[]"],
    [ss558AccountIdToHexEncodedString(client.api, recipient), tokens, amounts]
  );
}
