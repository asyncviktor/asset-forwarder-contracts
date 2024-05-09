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

export const iRelayMessageTests = async (testClient: TestClient) => {
  it("i_relay_message", async () => {
    const recipient = anchor.web3.Keypair.generate();

    const tokenInfo = testClient.tokens["USDT"];
    const beforeDepositorBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );

    const relayData = {
      amount: new anchor.BN(10),
      src_chain_id: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      deposit_id: new anchor.BN(1),
      decimals: tokenInfo.decimal,
    };
    const message = [1, 2, 3, 4];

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
    const beforeRecipientBalance = await testClient.tokenBalance(
      recipientAssociateAccount.address
    );

    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(Buffer.from(message));
    const signature = await testClient.asset_forwarder_program.methods
      //@ts-ignore
      .iRelayMessage(packetSeed, relayData)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        authority: testClient.assetForwarderAuthorityAccount,
        recipient: recipientAssociateAccount.address,
        packetAccount,
        handlerAccount: testClient.messageHandlerAccount,
        handlerProgram: testClient.message_handler_program.programId,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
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
      beforeRecipientBalance.add(relayData.amount).eq(afterRecipientBalance)
    );
    assert(
      beforeDepositorBalance.sub(relayData.amount).eq(afterDepositorBalance)
    );
  });
};
