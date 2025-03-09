import * as anchor from "@coral-xyz/anchor";
import {
  SystemProgram,
  PublicKey,
  sendAndConfirmTransaction,
  Transaction,
  ConfirmOptions,
  Keypair,
} from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  getAssociatedTokenAddressSync,
  transfer,
  getOrCreateAssociatedTokenAccount,
  NATIVE_MINT,
  createSyncNativeInstruction,
  TOKEN_PROGRAM_ID,
  getAssociatedTokenAddress,
  createAssociatedTokenAccountInstruction,
  createTransferInstruction,
  getAccount,
} from "@solana/spl-token";
import { BN, min } from "bn.js";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";
import { Dexspan } from "../target/types/dexspan";
import {
  CLAIM_MSG_HASH_SEED_PREFIX,
  getIRelayMsgHash,
  transferSOL,
} from "../utils/utils";
import { ethers } from "ethers";
import { discriminator } from "@coral-xyz/anchor/dist/cjs/coder/borsh/discriminator";
import { wrapSol } from "./test-utils/utils";

const forwarderEvmAddress = Array.from(
  ethers.getBytes("0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639")
);

export const localAccountsTests = async (testClient: TestClient) => {
  let userAccount: PublicKey;
  let recipient = Keypair.generate();
  const options: ConfirmOptions = {
    commitment: "confirmed",
  };
  // {mint => account}
  let tokensAccounts: any = {};
  const [eventAuthority] = anchor.web3.PublicKey.findProgramAddressSync(
    [testClient.eventAuthoritySeed],
    testClient.asset_forwarder_program.programId
  );

  it("init testClient.asset_forwarder_program", async () => {
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      recipient.publicKey,
      1000000000
    );
  });

  it("create user account", async () => {
    [userAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [
        anchor.utils.bytes.utf8.encode("UA_"),
        testClient.deployer.publicKey.toBuffer(),
      ],
      testClient.asset_forwarder_program.programId
    );
    await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(
        await testClient.asset_forwarder_program.methods
          .createUserAccount()
          .accounts({
            user: testClient.deployer.publicKey,
            userAccount,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [testClient.deployer],
      options
    );
  });

  it("user account recreaton should fail", async () => {
    try {
      const sig = await sendAndConfirmTransaction(
        testClient.provider.connection,
        new Transaction().add(
          await testClient.asset_forwarder_program.methods
            .createUserAccount()
            .accounts({
              user: testClient.deployer.publicKey,
              userAccount,
              systemProgram: SystemProgram.programId,
            })
            .instruction()
        ),
        [testClient.deployer],
        options
      );
      assert(false, "user account recreation success");
    } catch (error) {}
  });

  it("withdraw native funds", async () => {
    const amount = 1000000000;
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      userAccount,
      amount
    );
    const beforeUserAccountBalance =
      await testClient.provider.connection.getBalance(userAccount, options);
    const beforeRecipientBalance =
      await testClient.provider.connection.getBalance(
        recipient.publicKey,
        options
      );

    await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(
        await testClient.asset_forwarder_program.methods
          .withdrawLamport(new anchor.BN(amount))
          .accounts({
            user: testClient.deployer.publicKey,
            userAccount,
            recipient: recipient.publicKey,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [testClient.deployer],
      options
    );

    const afterUserAccountBalance =
      await testClient.provider.connection.getBalance(userAccount, options);
    const afterRecipientBalance =
      await testClient.provider.connection.getBalance(
        recipient.publicKey,
        options
      );

    assert(
      beforeRecipientBalance + amount == afterRecipientBalance,
      "mismatch recipient balance"
    );
    assert(
      beforeUserAccountBalance - amount == afterUserAccountBalance,
      "mismatch user account balance"
    );
  });

  it("delete user account", async () => {
    const beforeUserAccountBalance =
      await testClient.provider.connection.getBalance(userAccount, options);
    const beforeRecipientBalance =
      await testClient.provider.connection.getBalance(
        recipient.publicKey,
        options
      );

    await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(
        await testClient.asset_forwarder_program.methods
          .closeUserAccount()
          .accounts({
            user: testClient.deployer.publicKey,
            userAccount,
            recipient: recipient.publicKey,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [testClient.deployer],
      options
    );

    const afterUserAccountBalance =
      await testClient.provider.connection.getBalance(userAccount, options);
    const afterRecipientBalance =
      await testClient.provider.connection.getBalance(
        recipient.publicKey,
        options
      );

    assert(
      beforeRecipientBalance + beforeUserAccountBalance ==
        afterRecipientBalance,
      "mismatch recipient balance"
    );
    assert(
      afterUserAccountBalance == 0,
      "user account balance remains non zero"
    );

    // create again
    await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(
        await testClient.asset_forwarder_program.methods
          .createUserAccount()
          .accounts({
            user: testClient.deployer.publicKey,
            userAccount,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [testClient.deployer],
      options
    );
  });

  it("create user token account", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    tokensAccounts[tokenInfo.mint.toString()] = getAssociatedTokenAddressSync(
      tokenInfo.mint,
      userAccount,
      true,
      TOKEN_2022_PROGRAM_ID
    );
    await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(
        await testClient.asset_forwarder_program.methods
          .createUserTokenAccount()
          .accounts({
            user: testClient.deployer.publicKey,
            userAccount,
            userTokenAccount: tokensAccounts[tokenInfo.mint.toString()],
            mint: tokenInfo.mint,
            tokenProgram: TOKEN_2022_PROGRAM_ID,
            associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [testClient.deployer],
      options
    );
  });

  it("user token account recreation should fail", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    try {
      await sendAndConfirmTransaction(
        testClient.provider.connection,
        new Transaction().add(
          await testClient.asset_forwarder_program.methods
            .createUserTokenAccount()
            .accounts({
              user: testClient.deployer.publicKey,
              userAccount,
              userTokenAccount: tokensAccounts[tokenInfo.mint.toString()],
              mint: tokenInfo.mint,
              tokenProgram: TOKEN_2022_PROGRAM_ID,
              associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
              systemProgram: SystemProgram.programId,
            })
            .instruction()
        ),
        [testClient.deployer],
        options
      );
      assert(false, "account recreated");
    } catch (error) {}
  });

  it("withdraw spl token from user token account", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    let amount = new anchor.BN(1000000);
    await transfer(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.deployerAssociatePda,
      tokensAccounts[tokenInfo.mint.toString()],
      testClient.deployer,
      amount.toNumber(),
      [testClient.deployer],
      { "commitment": "confirmed" },
      TOKEN_2022_PROGRAM_ID
    );
    const beforeBalance = await testClient.tokenBalance(
      tokensAccounts[tokenInfo.mint.toString()]
    );
    const beforeDeployerBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );

    await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(
        await testClient.asset_forwarder_program.methods
          .withdrawSplToken(amount)
          .accounts({
            user: testClient.deployer.publicKey,
            userAccount,
            userTokenAccount: tokensAccounts[tokenInfo.mint.toString()],
            recipientTokenAccount: tokenInfo.deployerAssociatePda,
            mint: tokenInfo.mint,
            tokenProgram: TOKEN_2022_PROGRAM_ID,
            associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [testClient.deployer],
      options
    );

    const affterBalance = await testClient.tokenBalance(
      tokensAccounts[tokenInfo.mint.toString()]
    );
    const affterDeployerBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );

    assert(
      affterBalance.toNumber() + amount.toNumber() == beforeBalance.toNumber()
    );
    assert(
      beforeDeployerBalance.toNumber() + amount.toNumber() ==
        affterDeployerBalance.toNumber()
    );
  });

  it("close user token account", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    let amount = new anchor.BN(1000000);
    await transfer(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.deployerAssociatePda,
      tokensAccounts[tokenInfo.mint.toString()],
      testClient.deployer,
      amount.toNumber(),
      [testClient.deployer],
      { "commitment": "confirmed" },
      TOKEN_2022_PROGRAM_ID
    );
    const beforeBalance = await testClient.tokenBalance(
      tokensAccounts[tokenInfo.mint.toString()]
    );
    const beforeDeployerBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );

    await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(
        await testClient.asset_forwarder_program.methods
          .closeUserTokenAccount()
          .accounts({
            user: testClient.deployer.publicKey,
            userAccount,
            userTokenAccount: tokensAccounts[tokenInfo.mint.toString()],
            recipientTokenAccount: tokenInfo.deployerAssociatePda,
            mint: tokenInfo.mint,
            tokenProgram: TOKEN_2022_PROGRAM_ID,
            associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [testClient.deployer],
      options
    );

    const affterBalance = await testClient.tokenBalance(
      tokensAccounts[tokenInfo.mint.toString()]
    );
    const affterDeployerBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );

    assert(
      affterBalance.eq(new anchor.BN(0)),
      "after user token account balance remains non zero"
    );
    assert(
      affterDeployerBalance.toNumber() ==
        beforeBalance.toNumber() + beforeDeployerBalance.toNumber(),
      "balance unbalance"
    );

    // create again
    await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(
        await testClient.asset_forwarder_program.methods
          .createUserTokenAccount()
          .accounts({
            user: testClient.deployer.publicKey,
            userAccount,
            userTokenAccount: tokensAccounts[tokenInfo.mint.toString()],
            mint: tokenInfo.mint,
            tokenProgram: TOKEN_2022_PROGRAM_ID,
            associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [testClient.deployer],
      options
    );
  });

  it("swap_and_i_deposit", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    let amount = new anchor.BN(193489);
    await transfer(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.deployerAssociatePda,
      tokensAccounts[tokenInfo.mint.toString()],
      testClient.deployer,
      amount.toNumber(),
      [testClient.deployer],
      { "commitment": "confirmed" },
      TOKEN_2022_PROGRAM_ID
    );

    const beforeBalance = await testClient.tokenBalance(
      tokensAccounts[tokenInfo.mint.toString()]
    );
    assert(beforeBalance.eq(amount));
    const depositData = {
      partnerId: new anchor.BN(1),
      amount: amount,
      destAmount: new anchor.BN(10),
      refundRecipient: testClient.deployer.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      decimals: null,
    };
    const signature = await testClient.asset_forwarder_program.methods
      .swapAndIDeposit(
        depositData,
        new anchor.BN(0),
        Buffer.from("dst_token"),
        Buffer.from("recipient")
      )
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorLocalAccount: userAccount,
        depositorLocalAssociateToken: tokensAccounts[tokenInfo.mint.toString()],
        assetForwarderAssociateToken: tokenInfo.assetForwarderAssociatePda,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const fundDepositedEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsDeposited"
    );

    console.log(fundDepositedEvent);
    assert(fundDepositedEvent.amount.toNumber() == amount.toNumber());
    assert(
      fundDepositedEvent.srcToken.toString() ==
        [
          ...TOKEN_2022_PROGRAM_ID.toBytes(),
          ...tokenInfo.mint.toBytes(),
        ].toString()
    );
    assert(
      fundDepositedEvent.destAmount.toString() ==
        depositData.destAmount.toString()
    );

    const afterBalance = await testClient.tokenBalance(
      tokensAccounts[tokenInfo.mint.toString()]
    );
    assert(afterBalance.toNumber() == 0);
  });

  it("swap_and_i_relay", async () => {
    const recipient = anchor.web3.Keypair.generate();
    const tokenInfo = testClient.tokens["USDT"];
    const relayData = {
      amount: new anchor.BN(10),
      srcChainId: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      unwrap: false,
      depositId: new anchor.BN(123190),
      decimals: null,
    };

    await transfer(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.deployerAssociatePda,
      tokensAccounts[tokenInfo.mint.toString()],
      testClient.deployer,
      relayData.amount.toNumber(),
      [testClient.deployer],
      { "commitment": "confirmed" },
      TOKEN_2022_PROGRAM_ID
    );

    const beforeDepositorBalance = await testClient.tokenBalance(
      tokensAccounts[tokenInfo.mint.toString()]
    );
    const srcChainId = Array.from(
      ethers.getBytes(
        "0x3500000000000000000000000000000000000000000000000000000000000000"
      )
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
    const beforeRecipientBalance = await testClient.tokenBalance(
      recipientAssociateAccount.address
    );
    const msg_hash = getIRelayMsgHash(
      relayData.amount.toNumber(),
      Uint8Array.from(srcChainId),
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
      .swapAndIRelay(msg_hash, relayData, new anchor.BN(0), forwarderEvmAddress)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        msgHashAccount,
        depositor: testClient.deployer.publicKey,
        depositorLocalAccount: userAccount,
        depositorLocalAssociateToken: tokensAccounts[tokenInfo.mint.toString()],
        recipient: recipient.publicKey,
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
      tokensAccounts[tokenInfo.mint.toString()]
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

  it("swap_and_i_relay_unwrapped_native", async () => {
    const recipient = anchor.web3.Keypair.generate();
    const deployerWrappedAtaAccountAddress = getAssociatedTokenAddressSync(
      NATIVE_MINT,
      testClient.deployer.publicKey
    );
    const relayData = {
      amount: new anchor.BN(1000000),
      srcChainId: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      unwrap: true,
      depositId: new anchor.BN(123190),
      decimals: null,
    };
    await wrapSol(testClient.provider, testClient.deployer, relayData.amount);

    const wrappedUserAccountAta = getAssociatedTokenAddressSync(
      NATIVE_MINT,
      userAccount,
      true
    );
    const recipientAssociateAccountAddress = getAssociatedTokenAddressSync(
      NATIVE_MINT,
      recipient.publicKey,
      true
    );

    const beforeRecipientBalance =
      await testClient.provider.connection.getBalance(recipient.publicKey, {
        commitment: "confirmed",
      });

    const msg_hash = getIRelayMsgHash(
      relayData.amount.toNumber(),
      Uint8Array.from(relayData.srcChainId),
      relayData.depositId,
      new PublicKey(0),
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

    let ixs = [
      await testClient.asset_forwarder_program.methods
        .createUserTokenAccount()
        .accounts({
          user: testClient.deployer.publicKey,
          userAccount,
          userTokenAccount: wrappedUserAccountAta,
          mint: NATIVE_MINT,
          tokenProgram: TOKEN_PROGRAM_ID,
          associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
          systemProgram: SystemProgram.programId,
        })
        .instruction(),
      // kind a swap
      createTransferInstruction(
        deployerWrappedAtaAccountAddress,
        wrappedUserAccountAta,
        testClient.deployer.publicKey,
        relayData.amount.toNumber(),
        []
      ),
      await testClient.asset_forwarder_program.methods
        .swapAndIRelay(
          msg_hash,
          relayData,
          new anchor.BN(0),
          forwarderEvmAddress
        )
        .accounts({
          assetForwarderAccount: testClient.assetForwarderAccount,
          msgHashAccount,
          depositor: testClient.deployer.publicKey,
          depositorLocalAccount: userAccount,
          depositorLocalAssociateToken: wrappedUserAccountAta,
          recipient: recipient.publicKey,
          recipientAssociateToken: recipientAssociateAccountAddress,
          mint: NATIVE_MINT,
          tokenProgram: TOKEN_PROGRAM_ID,
          associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
          systemProgram: SystemProgram.programId,
        })
        .instruction(),
    ];
    const signature = await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(...ixs),
      [testClient.deployer],
      {
        commitment: "confirmed",
      }
    );

    const iRelayEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsPaid"
    );
    console.log(iRelayEvent);
    const afterRecipientBalance =
      await testClient.provider.connection.getBalance(recipient.publicKey, {
        commitment: "confirmed",
      });

    assert(
      beforeRecipientBalance + relayData.amount.toNumber() ==
        afterRecipientBalance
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
