import { Transaction, sendAndConfirmTransaction } from "@solana/web3.js";
import { TestClient } from "./test-utils/test_client";
import * as anchor from "@coral-xyz/anchor";
import {
  ASSOCIATED_TOKEN_PROGRAM_ID,
  TOKEN_2022_PROGRAM_ID,
  createAssociatedTokenAccountInstruction,
} from "@solana/spl-token";

export const initializeTests = async (
  testClient: TestClient,
  chainId: string,
  routerMiddlewareBase: string
) => {
  it("initialize test", async () => {
    await testClient.init();
  });

  it("initialize message handler", async () => {
    await testClient.initMessageHandler();
  });

  it("initialize tokens", async () => {
    await testClient.initNonMintableToken(
      "USDT",
      "USDT",
      6,
      new anchor.BN("1000000000"),
      testClient.deployer.publicKey,
      "usdt.io"
    );
    await testClient.initNonMintableToken(
      "USDC",
      "USDC",
      9,
      new anchor.BN("1000000000"),
      testClient.deployer.publicKey,
      "usdt.io"
    );
  });

  it("create asset forwarder associate token address", async () => {
    const transaction = new Transaction();
    Object.keys(testClient.tokens).map(async (symbol) => {
      transaction.add(
        createAssociatedTokenAccountInstruction(
          testClient.deployer.publicKey,
          testClient.tokens[symbol].assetForwarderAssociatePda,
          testClient.assetForwarderAccount,
          testClient.tokens[symbol].mint,
          TOKEN_2022_PROGRAM_ID,
          ASSOCIATED_TOKEN_PROGRAM_ID
        )
      );
    });
    await sendAndConfirmTransaction(
      testClient.provider.connection,
      transaction,
      [testClient.deployer],
      {
        commitment: "confirmed",
      }
    );
  });

  it("initialize asset-forwarder", async () => {
    await testClient.initAssetForwarder(chainId, routerMiddlewareBase);
  });

  it("grant account manager role", async () => {
    await testClient.grantAdminRole(
      "ACCOUNT_MANAGER",
      testClient.deployer.publicKey
    );

    await testClient.grantRole(
      "ACCOUNT_MANAGER",
      testClient.deployer.publicKey
    );
  });
};
