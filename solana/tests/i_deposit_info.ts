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
  TOKEN_PROGRAM_ID,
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

const CHAIN_ID = "CHAIN_ID";
const ROUTER_MIDDLEWARE_ADDR = "ROUTER_MIDDLEWARE_ADDR";
const MAX_APPROVAL = new anchor.BN("100000000000000000000000000000");
const USDC_DATA_FEE = new anchor.BN(10000000);

export const iDepositInfoTests = async (testClient: TestClient) => {
  it("i_deposit_info_with_withdraw", async () => {
    let deposit_id = new anchor.BN(1);
    const signature = await testClient.asset_forwarder_program.methods
      .iDepositInfo(new PublicKey(0), new anchor.BN(0), deposit_id, true, null)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: null,
        vault: null,
        vaultAssociateToken: null,
        mint: null,
        tokenProgram: null,
        associatedTokenProgram: null,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const iDepositInfoEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "DepositInfoUpdate"
    );
    console.log(iDepositInfoEvent);
  });

  it("i_deposit_info_with_native_fee", async () => {
    const beforeBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderVaultAccount,
      { "commitment": "confirmed" }
    );
    let deposit_id = new anchor.BN(1);
    let fee_amount = new anchor.BN(1000);
    let src_token = new PublicKey(0);
    const signature = await testClient.asset_forwarder_program.methods
      .iDepositInfo(src_token, fee_amount, deposit_id, false, null)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: null,
        vault: testClient.assetForwarderVaultAccount,
        vaultAssociateToken: null,
        mint: null,
        tokenProgram: null,
        associatedTokenProgram: null,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const iDepositInfoEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "DepositInfoUpdate"
    );
    console.log(iDepositInfoEvent);
    const afterBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderVaultAccount,
      { "commitment": "confirmed" }
    );
    assert(beforeBalance + fee_amount.toNumber() == afterBalance);
  });

  it("i_deposit_info_with_spl_token_as_fee", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    const beforeDeployerBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const beforeVaultBalance = await testClient.tokenBalance(
      tokenInfo.vaultAssociatePda
    );
    let deposit_id = new anchor.BN(1);
    let fee_amount = new anchor.BN(1000);
    await testClient.approveChecked(
      tokenInfo.mint,
      "USDT",
      fee_amount,
      testClient.assetForwarderVaultAccount
    );
    const signature = await testClient.asset_forwarder_program.methods
      .iDepositInfo(
        tokenInfo.mint,
        fee_amount,
        deposit_id,
        false,
        tokenInfo.decimal
      )
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
        vault: testClient.assetForwarderVaultAccount,
        vaultAssociateToken: tokenInfo.vaultAssociatePda,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const iDepositInfoEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "DepositInfoUpdate"
    );
    console.log(iDepositInfoEvent);
    const afterDeployerBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const afterVaultBalance = await testClient.tokenBalance(
      tokenInfo.vaultAssociatePda
    );
    assert(beforeDeployerBalance.sub(fee_amount).eq(afterDeployerBalance));
    assert(beforeVaultBalance.add(fee_amount).eq(afterVaultBalance));
  });
};
