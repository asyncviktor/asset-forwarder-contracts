import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import { PublicKey, SystemProgram } from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  getOrCreateAssociatedTokenAccount,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  getAssociatedTokenAddressSync,
  getAccount,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";
import {
  CLAIM_MSG_HASH_SEED_PREFIX,
  getIRelayMsgHash,
  toLeBytes,
} from "../utils/utils";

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
      .iRelay(msg_hash, relayData, "forwarder-router-address")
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
    // const beforeRecipientBalance = await testClient.tokenBalance(
    //   recipientAssociateAccount.address
    // );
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
      .iRelay(msg_hash, relayData, "forwarder-router-address")
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        msgHashAccount,
        depositor: testClient.deployer.publicKey,
        recipient: recipient.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
        recipientAssociateToken: recipientAssociateAccountAddress, //recipientAssociateAccount.address,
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

  // it("i_deposit_native_from_asset_forwarder", async () => {
  //   const beforeBalance = await testClient.provider.connection.getBalance(
  //     testClient.assetForwarderAccount,
  //     { "commitment": "confirmed" }
  //   );
  //   const depositData = {
  //     partnerId: new anchor.BN(1),
  //     amount: new anchor.BN(10),
  //     destAmount: new anchor.BN(10),
  //     srcToken: new PublicKey(0),
  //     refundRecipient: testClient.deployer.publicKey,
  //     destChainIdBytes: Array.from(
  //       ethers.getBytes(
  //         "0x3500000000000000000000000000000000000000000000000000000000000000"
  //       )
  //     ),
  //     decimals: null,
  //   };
  //   const dst_token = Buffer.from("0x4A7239751857bCc1Cd75485FdE66B07224C448Bf");
  //   const recipient = Buffer.from("0x4A7239751857bCc1Cd75485FdE66B07224C448Bf");
  //   const signature = await testClient.asset_forwarder_program.methods
  //     .iDeposit(depositData, dst_token, recipient)
  //     .accounts({
  //       assetForwarderAccount: testClient.assetForwarderAccount,
  //       depositor: testClient.deployer.publicKey,
  //       depositorAssociateToken: null,
  //       vault: testClient.assetForwarderVaultAccount,
  //       vaultAssociateToken: null,
  //       mint: null,
  //       tokenProgram: null,
  //       associatedTokenProgram: null,
  //       systemProgram: SystemProgram.programId,
  //     })
  //     .signers([testClient.deployer])
  //     .rpc({
  //       commitment: "confirmed",
  //     });
  //   const fundDepositedEvent = await testClient.getEvent(
  //     signature,
  //     [testClient.asset_forwarder_program],
  //     "FundsDeposited"
  //   );
  //   console.log(fundDepositedEvent);
  //   const afterBalance = await testClient.provider.connection.getBalance(
  //     testClient.assetForwarderVaultAccount,
  //     { "commitment": "confirmed" }
  //   );
  //   assert(beforeBalance + depositData.amount.toNumber() == afterBalance);
  // });
};
