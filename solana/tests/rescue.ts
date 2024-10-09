import * as anchor from "@coral-xyz/anchor";
import { SystemProgram } from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  getOrCreateAssociatedTokenAccount,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  transfer,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";
import { transferSOL } from "../utils/utils";

export const rescueTests = async (testClient: TestClient) => {
  const recipient = anchor.web3.Keypair.generate();

  it("rescue_spl_token", async () => {
    let amount = new anchor.BN(1);
    const tokenInfo = testClient.tokens["USDT"];
    const recipientAssociateAccount = await getOrCreateAssociatedTokenAccount(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.mint,
      testClient.recipient.publicKey,
      true,
      "confirmed",
      {
        "commitment": "confirmed",
      },
      TOKEN_2022_PROGRAM_ID,
      ASSOCIATED_TOKEN_PROGRAM_ID
    );
    await transfer(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.deployerAssociatePda,
      tokenInfo.assetForwarderAssociatePda,
      testClient.deployer,
      amount.toNumber(),
      [testClient.deployer],
      { "commitment": "confirmed" },
      TOKEN_2022_PROGRAM_ID
    );
    const beforeBalance = await testClient.tokenBalance(
      recipientAssociateAccount.address
    );
    const beforeVaultBalance = await testClient.tokenBalance(
      tokenInfo.assetForwarderAssociatePda
    );
    await testClient.asset_forwarder_program.methods
      .rescue(amount, tokenInfo.decimal)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        signer: testClient.deployer.publicKey,
        recipient: testClient.recipient.publicKey,
        recipientAssociateToken: recipientAssociateAccount.address,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        assetForwarderAssociateToken: tokenInfo.assetForwarderAssociatePda,
        defaultAdminAcc: testClient.assetForwarderAdminPdaAccount,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const afterBalance = await testClient.tokenBalance(
      recipientAssociateAccount.address
    );
    const afterVaultBalance = await testClient.tokenBalance(
      tokenInfo.assetForwarderAssociatePda
    );
    assert(beforeBalance.add(new anchor.BN(amount)).eq(afterBalance));
    assert(beforeVaultBalance.sub(new anchor.BN(amount)).eq(afterVaultBalance));
  });

  it("rescue_native_token", async () => {
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      testClient.assetForwarderAccount,
      100
    );
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      testClient.recipient.publicKey,
      1000000000
    );
    const beforeRecipientBalance =
      await testClient.provider.connection.getBalance(
        testClient.recipient.publicKey,
        { "commitment": "confirmed" }
      );
    const beforeVaultBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderAccount,
      { "commitment": "confirmed" }
    );
    let amount = new anchor.BN(1);
    await testClient.asset_forwarder_program.methods
      .rescue(amount, null)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        signer: testClient.deployer.publicKey,
        recipient: testClient.recipient.publicKey,
        recipientAssociateToken: null,
        mint: null,
        tokenProgram: null,
        associatedTokenProgram: null,
        assetForwarderAssociateToken: null,
        defaultAdminAcc: testClient.assetForwarderAdminPdaAccount,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const afterRecipientBalance =
      await testClient.provider.connection.getBalance(
        testClient.recipient.publicKey,
        { "commitment": "confirmed" }
      );
    const afterVaultBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderAccount,
      { "commitment": "confirmed" }
    );
    assert(beforeRecipientBalance + amount.toNumber() == afterRecipientBalance);
    assert(beforeVaultBalance - amount.toNumber() == afterVaultBalance);
  });
};
