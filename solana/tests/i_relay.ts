import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import { PublicKey, SystemProgram } from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  getOrCreateAssociatedTokenAccount,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  getAssociatedTokenAddressSync,
  createMint,
  TOKEN_PROGRAM_ID,
  mintToChecked,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";
import {
  CLAIM_MSG_HASH_SEED_PREFIX,
  getIRelayMsgHash,
  transferSOL,
} from "../utils/utils";

const forwarderEvmAddress = Array.from(
  ethers.getBytes("0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639")
);

export const iRelayTests = async (testClient: TestClient) => {
  it("i_relay_if_recipient_ata_already created", async () => {
    const recipient = anchor.web3.Keypair.generate();
    const tokenInfo = testClient.tokens["USDT"];
    const beforeDepositorBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const relayData = {
      amount: new anchor.BN(10),
      srcChainId: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      depositId: new anchor.BN(1),
      decimals: tokenInfo.decimal,
    };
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
    const msg_hash = getIRelayMsgHash(
      relayData.amount.toNumber(),
      Uint8Array.from(relayData.srcChainId),
      relayData.depositId,
      tokenInfo.mint,
      recipient.publicKey,
      testClient.asset_forwarder_program.programId
    );
    const [msgHashAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [CLAIM_MSG_HASH_SEED_PREFIX, msg_hash],
      testClient.asset_forwarder_program.programId
    );
    try {
      await testClient.asset_forwarder_program.account.emptyAccount.fetch(
        msgHashAccount
      );
      assert(false);
    } catch (error) {
      assert(true);
    }
    const signature = await testClient.asset_forwarder_program.methods
      .iRelay(msg_hash, relayData, forwarderEvmAddress)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        msgHashAccount,
        depositor: testClient.deployer.publicKey,
        recipient: recipient.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
        recipientAssociateToken: recipientAssociateAccount.address,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const iRelayEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsPaid"
    );
    console.log(iRelayEvent);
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

    assert(
      Array.from(msg_hash).toString() ==
        Array.from(iRelayEvent.messageHash).toString(),
      "Wrong Message Calulated"
    );

    await testClient.asset_forwarder_program.account.emptyAccount.fetch(
      msgHashAccount
    );
  });

  it("i_relay_if_recipient_ata not created", async () => {
    const recipient = anchor.web3.Keypair.generate();

    const tokenInfo = testClient.tokens["USDT"];
    const beforeDepositorBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const relayData = {
      amount: new anchor.BN(10),
      srcChainId: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      depositId: new anchor.BN(1),
      decimals: tokenInfo.decimal,
    };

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
    const msg_hash = getIRelayMsgHash(
      relayData.amount.toNumber(),
      Uint8Array.from(relayData.srcChainId),
      relayData.depositId,
      tokenInfo.mint,
      recipient.publicKey,
      testClient.asset_forwarder_program.programId
    );

    const [msgHashAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [CLAIM_MSG_HASH_SEED_PREFIX, msg_hash],
      testClient.asset_forwarder_program.programId
    );

    try {
      await testClient.asset_forwarder_program.account.emptyAccount.fetch(
        msgHashAccount
      );
      assert(false);
    } catch (error) {
      assert(true);
    }
    const signature = await testClient.asset_forwarder_program.methods
      .iRelay(msg_hash, relayData, forwarderEvmAddress)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        msgHashAccount,
        depositor: testClient.deployer.publicKey,
        recipient: recipient.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
        recipientAssociateToken: recipientAssociateAccountAddress,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    console.log(
      await testClient.provider.connection.getTransaction(signature, {
        "commitment": "confirmed",
      })
    );

    const iRelayEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsPaid"
    );
    console.log(iRelayEvent);
    const afterDepositorBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const afterRecipientBalance = await testClient.tokenBalance(
      recipientAssociateAccountAddress
    );
    assert(
      beforeRecipientBalance.add(relayData.amount).eq(afterRecipientBalance)
    );
    assert(
      beforeDepositorBalance.sub(relayData.amount).eq(afterDepositorBalance)
    );

    assert(
      Array.from(msg_hash).toString() ==
        Array.from(iRelayEvent.messageHash).toString(),
      "Wrong Message Calulated"
    );

    await testClient.asset_forwarder_program.account.emptyAccount.fetch(
      msgHashAccount
    );
  });

  it("i_relay_native_from_asset_forwarder", async () => {
    const recipient = anchor.web3.Keypair.generate();
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      recipient.publicKey,
      2000000000
    );

    const mint = new PublicKey(0);
    const beforeRecipientBalance =
      await testClient.provider.connection.getBalance(recipient.publicKey, {
        "commitment": "confirmed",
      });

    const relayData = {
      amount: new anchor.BN(10),
      srcChainId: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      depositId: new anchor.BN(1),
      decimals: null,
    };

    const msg_hash = getIRelayMsgHash(
      relayData.amount.toNumber(),
      Uint8Array.from(relayData.srcChainId),
      relayData.depositId,
      mint,
      recipient.publicKey,
      testClient.asset_forwarder_program.programId
    );

    const [msgHashAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [CLAIM_MSG_HASH_SEED_PREFIX, msg_hash],
      testClient.asset_forwarder_program.programId
    );

    try {
      await testClient.asset_forwarder_program.account.emptyAccount.fetch(
        msgHashAccount
      );
      assert(false);
    } catch (error) {
      assert(true);
    }
    const signature = await testClient.asset_forwarder_program.methods
      .iRelay(msg_hash, relayData, forwarderEvmAddress)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        msgHashAccount,
        depositor: testClient.deployer.publicKey,
        recipient: recipient.publicKey,
        depositorAssociateToken: null,
        recipientAssociateToken: null,
        mint: null,
        tokenProgram: null,
        associatedTokenProgram: null,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const iRelayEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsPaid"
    );
    console.log(iRelayEvent);
    assert(
      Array.from(msg_hash).toString() ==
        Array.from(iRelayEvent.messageHash).toString(),
      "Wrong Message Calulated"
    );

    await testClient.asset_forwarder_program.account.emptyAccount.fetch(
      msgHashAccount
    );

    const afterRecipientBalance =
      await testClient.provider.connection.getBalance(recipient.publicKey, {
        "commitment": "confirmed",
      });
    assert(
      beforeRecipientBalance + relayData.amount.toNumber() ==
        afterRecipientBalance
    );
  });

  it("i_relay_if_recipient_ata not created with token program", async () => {
    const recipient = anchor.web3.Keypair.generate();
    const decimals = 6;
    const mintAmount = 100000;
    const mintKeyPair = anchor.web3.Keypair.generate();
    const tokenMint = await createMint(
      testClient.provider.connection,
      testClient.deployer,
      testClient.deployer.publicKey,
      new PublicKey(0),
      decimals,
      mintKeyPair,
      {
        "commitment": "confirmed",
      },
      TOKEN_PROGRAM_ID
    );

    const recipientAssociateToken = getAssociatedTokenAddressSync(
      tokenMint,
      recipient.publicKey,
      true,
      TOKEN_PROGRAM_ID,
      ASSOCIATED_TOKEN_PROGRAM_ID
    );

    const depositorAssociateToken = (
      await getOrCreateAssociatedTokenAccount(
        testClient.provider.connection,
        testClient.deployer,
        tokenMint,
        testClient.deployer.publicKey,
        true,
        "confirmed",
        {
          "commitment": "confirmed",
        },
        TOKEN_PROGRAM_ID,
        ASSOCIATED_TOKEN_PROGRAM_ID
      )
    ).address;

    await mintToChecked(
      testClient.provider.connection,
      testClient.deployer,
      tokenMint,
      depositorAssociateToken, // dst
      testClient.deployer,
      mintAmount * 1000000,
      decimals,
      [],
      {
        "commitment": "confirmed",
      },
      TOKEN_PROGRAM_ID
    );

    const beforeDepositorBalance = await testClient.tokenBalance(
      depositorAssociateToken,
      TOKEN_PROGRAM_ID
    );
    console.log(beforeDepositorBalance);

    const relayData = {
      amount: new anchor.BN(10),
      srcChainId: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      depositId: new anchor.BN(1),
      decimals: decimals,
    };

    let beforeRecipientBalance = new anchor.BN(0);
    try {
      beforeRecipientBalance = await testClient.tokenBalance(
        recipientAssociateToken,
        TOKEN_PROGRAM_ID
      );
    } catch (err) {}
    const msg_hash = getIRelayMsgHash(
      relayData.amount.toNumber(),
      Uint8Array.from(relayData.srcChainId),
      relayData.depositId,
      tokenMint,
      recipient.publicKey,
      testClient.asset_forwarder_program.programId
    );

    const [msgHashAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [CLAIM_MSG_HASH_SEED_PREFIX, msg_hash],
      testClient.asset_forwarder_program.programId
    );

    try {
      await testClient.asset_forwarder_program.account.emptyAccount.fetch(
        msgHashAccount
      );
      assert(false);
    } catch (error) {
      assert(true);
    }
    const signature = await testClient.asset_forwarder_program.methods
      .iRelay(msg_hash, relayData, forwarderEvmAddress)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        msgHashAccount,
        depositor: testClient.deployer.publicKey,
        recipient: recipient.publicKey,
        depositorAssociateToken: depositorAssociateToken,
        recipientAssociateToken: recipientAssociateToken,
        mint: tokenMint,
        tokenProgram: TOKEN_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    console.log(
      await testClient.provider.connection.getTransaction(signature, {
        "commitment": "confirmed",
      })
    );

    const iRelayEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsPaid"
    );
    console.log(iRelayEvent);
    const afterDepositorBalance = await testClient.tokenBalance(
      depositorAssociateToken,
      TOKEN_PROGRAM_ID
    );
    const afterRecipientBalance = await testClient.tokenBalance(
      recipientAssociateToken,
      TOKEN_PROGRAM_ID
    );
    assert(
      beforeRecipientBalance.add(relayData.amount).eq(afterRecipientBalance)
    );
    assert(
      beforeDepositorBalance.sub(relayData.amount).eq(afterDepositorBalance)
    );

    assert(
      Array.from(msg_hash).toString() ==
        Array.from(iRelayEvent.messageHash).toString(),
      "Wrong Message Calulated"
    );

    await testClient.asset_forwarder_program.account.emptyAccount.fetch(
      msgHashAccount
    );
  });
};
