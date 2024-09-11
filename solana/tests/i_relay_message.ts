import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import {
  ComputeBudgetProgram,
  PublicKey,
  SystemProgram,
  TransactionInstruction,
  TransactionMessage,
  VersionedTransaction,
  sendAndConfirmRawTransaction,
} from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  getOrCreateAssociatedTokenAccount,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  getAssociatedTokenAddressSync,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";
import {
  CLAIM_MSG_HASH_SEED_PREFIX,
  I_RELAY_EXECUTION_SEED_PREFIX,
  PACKET_SEED_PREFIX,
  getIRelayMessageMsgHash,
} from "../utils/utils";

const forwarderEvmAddress = Array.from(
  ethers.getBytes("0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639")
);

export const iRelayMessageTests = async (testClient: TestClient) => {
  it("i_relay_message", async () => {
    const recipient = anchor.web3.Keypair.generate();
    const tokenInfo = testClient.tokens["USDT"];
    const beforeDepositorBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const recipientAssociateAccountAddress = getAssociatedTokenAddressSync(
      tokenInfo.mint,
      recipient.publicKey,
      true,
      TOKEN_2022_PROGRAM_ID,
      ASSOCIATED_TOKEN_PROGRAM_ID
    );
    let beforeRecipientBalance = new anchor.BN(0);
    try {
      beforeRecipientBalance = await testClient.tokenBalance(
        recipientAssociateAccountAddress
      );
    } catch (err) {}

    // const recipientAssociateAccount = await getOrCreateAssociatedTokenAccount(
    //   testClient.provider.connection,
    //   testClient.deployer,
    //   tokenInfo.mint,
    //   recipient.publicKey,
    //   true,
    //   "confirmed",
    //   {
    //     "commitment": "confirmed",
    //   },
    //   TOKEN_2022_PROGRAM_ID,
    //   ASSOCIATED_TOKEN_PROGRAM_ID
    // );
    const relayDataMessage = {
      handlerProgram: testClient.message_handler_program.programId,
      handlerAccount: testClient.messageHandlerAccount,
      recipient: recipient.publicKey,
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
    // const beforeRecipientBalance = await testClient.tokenBalance(
    //   recipientAssociateAccount.address
    // );
    const {
      account: iRelayMessageExecutionAccount,
      seed: iRelayMessageExecutionSeed,
    } = testClient.getNewPdaAccount([I_RELAY_EXECUTION_SEED_PREFIX]);
    const { account: packetAccount, seed: packetSeed } =
      testClient.getNewPdaAccount([PACKET_SEED_PREFIX]);

    const remainingAccounts = new Array(64).fill(0).map(() => ({
      pubkey: testClient.deployer.publicKey,
      isSigner: false,
      isWritable: true,
    }));

    await signAndSendVersionedTransaction(
      testClient,
      [
        await testClient.asset_forwarder_program.methods
          .iRelayMessage(
            iRelayMessageExecutionSeed,
            relayDataMessage,
            forwarderEvmAddress
          )
          .accounts({
            assetForwarderAccount: testClient.assetForwarderAccount,
            iRelayMessageExecution: iRelayMessageExecutionAccount,
            depositor: testClient.deployer.publicKey,
            systemProgram: SystemProgram.programId,
          })
          .remainingAccounts(remainingAccounts)
          .signers([testClient.deployer])
          .instruction(),
      ],
      {
        computeUints: 400000,
      }
    );

    await testClient.asset_forwarder_program.methods
      .attachIRelayMessage(
        iRelayMessageExecutionSeed,
        packetSeed,
        Buffer.from(message)
      )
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
        recipient: recipient.publicKey,
        recipientAssociateToken: recipientAssociateAccountAddress,
        handlerProgram: testClient.message_handler_program.programId,
        handlerAccount: testClient.messageHandlerAccount,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .remainingAccounts(remainingAccounts)
      .preInstructions([
        ComputeBudgetProgram.setComputeUnitLimit({
          units: 2000_000,
        }),
      ])
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    console.log(
      await testClient.provider.connection.getTransaction(signature, {
        "commitment": "confirmed",
      })
    );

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
      recipientAssociateAccountAddress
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

  it("i_relay_message_native", async () => {
    const recipient = anchor.web3.Keypair.generate();
    const relayDataMessage = {
      handlerProgram: testClient.message_handler_program.programId,
      handlerAccount: testClient.messageHandlerAccount,
      recipient: recipient.publicKey,
      dstToken: new PublicKey(0),
      srcChainId: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      amount: new anchor.BN(10),
      depositId: new anchor.BN(1),
      decimals: 0,
    };
    const message = [1, 2, 3, 4];
    const {
      account: iRelayMessageExecutionAccount,
      seed: iRelayMessageExecutionSeed,
    } = testClient.getNewPdaAccount([I_RELAY_EXECUTION_SEED_PREFIX]);
    const { account: packetAccount, seed: packetSeed } =
      testClient.getNewPdaAccount([PACKET_SEED_PREFIX]);

    const remainingAccounts = new Array(64).fill(0).map(() => ({
      pubkey: testClient.deployer.publicKey,
      isSigner: false,
      isWritable: true,
    }));

    await signAndSendVersionedTransaction(
      testClient,
      [
        await testClient.asset_forwarder_program.methods
          .iRelayMessage(
            iRelayMessageExecutionSeed,
            relayDataMessage,
            forwarderEvmAddress
          )
          .accounts({
            assetForwarderAccount: testClient.assetForwarderAccount,
            iRelayMessageExecution: iRelayMessageExecutionAccount,
            depositor: testClient.deployer.publicKey,
            systemProgram: SystemProgram.programId,
          })
          .remainingAccounts(remainingAccounts)
          .signers([testClient.deployer])
          .instruction(),
      ],
      {
        computeUints: 400000,
      }
    );

    await testClient.asset_forwarder_program.methods
      .attachIRelayMessage(
        iRelayMessageExecutionSeed,
        packetSeed,
        Buffer.from(message)
      )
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
      message
    );
    const [msgHashAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [CLAIM_MSG_HASH_SEED_PREFIX, msg_hash],
      testClient.asset_forwarder_program.programId
    );
    console.log({
      assetForwarderAccount: testClient.assetForwarderAccount,
      iRelayMessageExecution: iRelayMessageExecutionAccount,
      packetAccount,
      authority: testClient.assetForwarderAuthorityAccount,
      depositor: testClient.deployer.publicKey,
      msgHashAccount,
      depositorAssociateToken: null,
      recipient: recipient.publicKey,
      recipientAssociateToken: null,
      handlerProgram: testClient.message_handler_program.programId,
      handlerAccount: testClient.messageHandlerAccount,
      mint: null,
      tokenProgram: null,
      associatedTokenProgram: null,
      systemProgram: SystemProgram.programId,
    });

    const signature = await testClient.asset_forwarder_program.methods
      .completeIRelayMessage(iRelayMessageExecutionSeed, packetSeed, msg_hash)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        iRelayMessageExecution: iRelayMessageExecutionAccount,
        packetAccount,
        authority: testClient.assetForwarderAuthorityAccount,
        depositor: testClient.deployer.publicKey,
        msgHashAccount,
        recipient: recipient.publicKey,
        handlerProgram: testClient.message_handler_program.programId,
        handlerAccount: testClient.messageHandlerAccount,
        depositorAssociateToken: null,
        recipientAssociateToken: null,
        mint: null,
        tokenProgram: null,
        associatedTokenProgram: null,
        systemProgram: SystemProgram.programId,
      })
      .remainingAccounts(remainingAccounts)
      .preInstructions([
        ComputeBudgetProgram.setComputeUnitLimit({
          units: 2000_000,
        }),
      ])
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    console.log(
      await testClient.provider.connection.getTransaction(signature, {
        "commitment": "confirmed",
      })
    );

    const iRelayMessageEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsPaidWithMessage"
    );
    console.log(iRelayMessageEvent);
    assert(
      Array.from(msg_hash).toString() ==
        Array.from(iRelayMessageEvent.messageHash).toString(),
      "Wrong Message Calulated"
    );
  });
};

async function signAndSendVersionedTransaction(
  t: TestClient,
  instructions: TransactionInstruction[],
  opts: {
    computeUints?: number | null;
    computeUnitPrice?: number | bigint | null;
  } | null = null
): Promise<string> {
  const { blockhash, lastValidBlockHeight } =
    await t.provider.connection.getLatestBlockhash();
  const pinstructions = [];
  if (opts) {
    if (opts.computeUints)
      pinstructions.push(
        ComputeBudgetProgram.setComputeUnitLimit({
          units: opts.computeUints,
        })
      );
    if (opts.computeUnitPrice)
      pinstructions.push(
        ComputeBudgetProgram.setComputeUnitPrice({
          microLamports: opts.computeUnitPrice,
        })
      );
  }
  const transactionMessage = new TransactionMessage({
    payerKey: t.deployer.publicKey,
    recentBlockhash: blockhash,
    instructions: [...pinstructions, ...instructions],
  }).compileToV0Message(); // Converts the message to V0 (versioned transaction)
  const versionedTx = new VersionedTransaction(transactionMessage);
  versionedTx.sign([t.deployer]);
  return await sendAndConfirmRawTransaction(
    t.provider.connection,
    Buffer.from(versionedTx.serialize()),
    {
      commitment: "confirmed",
    }
  );
}
