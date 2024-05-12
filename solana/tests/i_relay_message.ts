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
import { getIRelayMessageMsgHash, toLeBytes } from "../utils/utils";

const CHAIN_ID = "CHAIN_ID";
const ROUTER_MIDDLEWARE_ADDR = "ROUTER_MIDDLEWARE_ADDR";
const MAX_APPROVAL = new anchor.BN("100000000000000000000000000000");
const USDC_DATA_FEE = new anchor.BN(10000000);

export const iRelayMessageTests = async (testClient: TestClient) => {
  it("i_relay_message", async () => {
    const recipient = anchor.web3.Keypair.generate();
    const tokenInfo = testClient.tokens["USDT"];
    const beforeDepositorBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const recipientAssociateAccount = await getOrCreateAssociatedTokenAccount(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.mint,
      recipient.publicKey,
      true,
      "confirmed",
      {
        "commitment": "confirmed",
      },
      TOKEN_2022_PROGRAM_ID,
      ASSOCIATED_TOKEN_PROGRAM_ID
    );
    const relayDataMessage = {
      handlerProgram: testClient.message_handler_program.programId,
      handlerAccount: testClient.messageHandlerAccount,
      recipient: recipientAssociateAccount.address,
      dstToken: tokenInfo.mint,
      srcChainId: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      amount: new anchor.BN(10),
      depositId: new anchor.BN(1),
      decimals: tokenInfo.decimal,
    };
    const message = [1, 2, 3, 4];
    const beforeRecipientBalance = await testClient.tokenBalance(
      recipientAssociateAccount.address
    );
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(Buffer.from(message));
    const {
      account: iRelayMessageExecutionAccount,
      seed: iRelayMessageExecutionSeed,
    } = testClient.getNewPdaAccount();
    const remainingAccounts = [
      {
        pubkey: testClient.deployer.publicKey,
        isSigner: false,
        isWritable: true,
      },
      {
        pubkey: testClient.deployer.publicKey,
        isSigner: false,
        isWritable: true,
      },
    ];
    await testClient.asset_forwarder_program.methods
      .iRelayMessage(iRelayMessageExecutionSeed, packetSeed, relayDataMessage)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        iRelayMessageExecution: iRelayMessageExecutionAccount,
        packetAccount,
        depositor: testClient.deployer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .remainingAccounts(remainingAccounts)
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });

    await testClient.asset_forwarder_program.methods
      .attachIRelayMessage(iRelayMessageExecutionSeed, packetSeed)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        iRelayMessageExecution: iRelayMessageExecutionAccount,
        packetAccount,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });

    const signature = await testClient.asset_forwarder_program.methods
      .completeIRelayMessage(iRelayMessageExecutionSeed, packetSeed)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        iRelayMessageExecution: iRelayMessageExecutionAccount,
        packetAccount,
        authority: testClient.assetForwarderAuthorityAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
        recipient: recipientAssociateAccount.address,
        handlerProgram: testClient.message_handler_program.programId,
        handlerAccount: testClient.messageHandlerAccount,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const iRelayMessageEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsPaidWithMessage"
    );
    console.log(iRelayMessageEvent);
    const afterDepositorBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const afterRecipientBalance = await testClient.tokenBalance(
      recipientAssociateAccount.address
    );
    assert(
      beforeRecipientBalance
        .add(relayDataMessage.amount)
        .eq(afterRecipientBalance)
    );
    assert(
      beforeDepositorBalance
        .sub(relayDataMessage.amount)
        .eq(afterDepositorBalance)
    );
    const msg_hash = getIRelayMessageMsgHash(
      relayDataMessage.amount.toNumber(),
      Uint8Array.from(relayDataMessage.srcChainId),
      relayDataMessage.depositId,
      relayDataMessage.dstToken,
      relayDataMessage.handlerProgram,
      relayDataMessage.handlerAccount,
      relayDataMessage.recipient,
      remainingAccounts.map((ac) => ac.pubkey),
      testClient.asset_forwarder_program.programId,
      testClient.assetForwarderAccount,
      message
    );
    assert(
      Array.from(msg_hash).toString() ==
        Array.from(iRelayMessageEvent.messageHash).toString(),
      "Wrong Message Calulated"
    );
  });
};
