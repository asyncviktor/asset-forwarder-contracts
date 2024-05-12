import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { MessageHandler } from "../target/types/message_handler";
import { ADMIN, PAUSER, RESOURCE_SETTER, getPayer } from "./utils";
import { ethers } from "ethers";
import {
  Keypair,
  Transaction,
  LAMPORTS_PER_SOL,
  sendAndConfirmTransaction,
  SystemProgram,
  Account,
  PublicKey,
} from "@solana/web3.js";
import {
  ExtensionType,
  createInitializeMintInstruction,
  createInitializePermanentDelegateInstruction,
  mintTo,
  createAccount,
  getMintLen,
  TOKEN_2022_PROGRAM_ID,
  createMint,
  getAccount,
  createAssociatedTokenAccount,
  TYPE_SIZE,
  LENGTH_SIZE,
  createInitializeMetadataPointerInstruction,
  createAssociatedTokenAccountInstruction,
  getTokenMetadata,
  getOrCreateAssociatedTokenAccount,
  getMint,
  getAssociatedTokenAddressSync,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  approve,
  approveChecked,
  transfer,
} from "@solana/spl-token";
import { BorshCoder, EventParser, web3 } from "@coral-xyz/anchor";
import type { TokenMetadata } from "@solana/spl-token-metadata";
import {
  createInitializeInstruction,
  pack,
  createUpdateFieldInstruction,
  createRemoveKeyInstruction,
} from "@solana/spl-token-metadata";
import { BN, min } from "bn.js";
import assert from "assert";
import { requestAndConfirmAirdrop } from "@solana-developers/helpers";
import { TestClient } from "./test-utils/test_client";
import { transferSOL } from "../utils/utils";

const CHAIN_ID = "CHAIN_ID";
const ROUTER_MIDDLEWARE_ADDR = "ROUTER_MIDDLEWARE_ADDR";
const MAX_APPROVAL = new anchor.BN("100000000000000000000000000000");
const USDC_DATA_FEE = new anchor.BN(10000000);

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
      tokenInfo.vaultAssociatePda,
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
      tokenInfo.vaultAssociatePda
    );
    await testClient.asset_forwarder_program.methods
      .rescue(tokenInfo.mint, amount, tokenInfo.decimal)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        signer: testClient.deployer.publicKey,
        recipient: testClient.recipient.publicKey,
        recipientAssociateToken: recipientAssociateAccount.address,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        vault: testClient.assetForwarderVaultAccount,
        vaultAssosicateToken: tokenInfo.vaultAssociatePda,
        adminPdaAccount: testClient.assetForwarderAdminPdaAccount,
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
      tokenInfo.vaultAssociatePda
    );
    assert(beforeBalance.add(new anchor.BN(amount)).eq(afterBalance));
    assert(beforeVaultBalance.sub(new anchor.BN(amount)).eq(afterVaultBalance));
  });

  it("rescue_native_token", async () => {
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      testClient.assetForwarderVaultAccount,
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
      testClient.assetForwarderVaultAccount,
      { "commitment": "confirmed" }
    );
    let amount = new anchor.BN(1);
    await testClient.asset_forwarder_program.methods
      .rescue(new PublicKey(0), amount, null)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        signer: testClient.deployer.publicKey,
        recipient: testClient.recipient.publicKey,
        recipientAssociateToken: null,
        mint: null,
        tokenProgram: null,
        associatedTokenProgram: null,
        vault: testClient.assetForwarderVaultAccount,
        vaultAssosicateToken: null,
        adminPdaAccount: testClient.assetForwarderAdminPdaAccount,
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
      testClient.assetForwarderVaultAccount,
      { "commitment": "confirmed" }
    );
    assert(beforeRecipientBalance + amount.toNumber() == afterRecipientBalance);
    assert(beforeVaultBalance - amount.toNumber() == afterVaultBalance);
  });
};
