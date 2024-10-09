import {
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  test,
} from "@jest/globals";
import { ApiPromise, WsProvider, Keyring } from "@polkadot/api";
import { KeyringPair } from "@polkadot/keyring/types";
import type { WeightV2 } from "@polkadot/types/interfaces";
// import { txSignAndSend } from "@727-ventures/typechain-types";
import { txSignAndSend } from "@dpowxconsensus/typechain-types";
import type { EventRecord, Phase } from "@polkadot/types/interfaces";
import { ContractPromise } from "@polkadot/api-contract";
import { SubstrateNode } from "./utils/node.utils";
import { getUtf8ToBytes } from "./testHelpers";
import { ethers } from "ethers";
import { Accounts, Client } from "./client/client";
import { BN } from "bn.js";
import assert from "assert";
// import { iDepositTests } from "./i_deposit.test";

describe("initialization tests", (client: Client = globalThis.client, accounts: Accounts = globalThis.accounts) => {
  beforeAll(async () => {
    if (!client || !accounts) {
      throw new Error("Global client setup failed");
    }
  });

  it("initialize asset forwarder", async () => {
    const routerChainId = "router_9625-1";
    const routerMiddlewareBase =
      "router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt";
    const chainId = "aleph-testnet";
    await client.deployAssetForwarder(
      chainId,
      routerChainId,
      "router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt",
      accounts.alice.address
    );

    //@ts-ignore
    const routerMiddlewareBaseBytes: string = (
      await client.assetForwarder.query.getRouterMiddlewareBase()
    ).value.ok;
    const rchainId: string = (await client.assetForwarder.query.getChainId())
      .value.ok;
    const depositNonce = (await client.assetForwarder.query.getDepositNonce())
      .value.ok;
    const pauseValue = (await client.assetForwarder.query.getPauseValue()).value
      .ok;
    const gateway = (await client.assetForwarder.query.getGateway()).value.ok;
    assert(chainId == rchainId);
    assert(
      routerMiddlewareBaseBytes ==
        ethers.hexlify(
          //@ts-ignore
          ethers.keccak256(
            //@ts-ignore
            Uint8Array.from(getUtf8ToBytes(routerMiddlewareBase))
          )
        )
    );
    assert(depositNonce.toNumber() == 0);
    assert(!pauseValue);
    assert(gateway == accounts.alice.address);
  });

  it("initialize tokens", async () => {
    await client.deployToken("USDT", "USDT", 18, new BN("1000000000"));
    await client.deployToken("ROUTE", "ROUTE", 6, new BN("1000000000"));
    await client.deployToken("USDC", "USDC", 6, new BN("1000000000"));
  });
});
