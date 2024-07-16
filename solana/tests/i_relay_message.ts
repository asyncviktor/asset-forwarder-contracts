import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import { SystemProgram } from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  getOrCreateAssociatedTokenAccount,
  ASSOCIATED_TOKEN_PROGRAM_ID,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";
import {
  CLAIM_MSG_HASH_SEED_PREFIX,
  I_RELAY_EXECUTION_SEED_PREFIX,
  getIRelayMessageMsgHash,
} from "../utils/utils";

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
    } = testClient.getNewPdaAccount([I_RELAY_EXECUTION_SEED_PREFIX]);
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
      .iRelayMessage(
        iRelayMessageExecutionSeed,
        packetSeed,
        relayDataMessage,
        "forwarder-router-address"
      )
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
    const [msgHashAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [CLAIM_MSG_HASH_SEED_PREFIX, msg_hash],
      testClient.asset_forwarder_program.programId
    );
    const signature = await testClient.asset_forwarder_program.methods
      .completeIRelayMessage(iRelayMessageExecutionSeed, packetSeed, msg_hash)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        iRelayMessageExecution: iRelayMessageExecutionAccount,
        packetAccount,
        authority: testClient.assetForwarderAuthorityAccount,
        depositor: testClient.deployer.publicKey,
        msgHashAccount,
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

    assert(
      Array.from(msg_hash).toString() ==
        Array.from(iRelayMessageEvent.messageHash).toString(),
      "Wrong Message Calulated"
    );
  });
};
