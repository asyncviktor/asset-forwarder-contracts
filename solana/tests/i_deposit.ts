import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import {
  SystemProgram,
  sendAndConfirmTransaction,
  Transaction,
} from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  getOrCreateAssociatedTokenAccount,
  NATIVE_MINT,
  createSyncNativeInstruction,
  getAssociatedTokenAddress,
  TOKEN_PROGRAM_ID,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";

export const iDepositTests = async (testClient: TestClient) => {
  it("i_deposit_from_asset_forwarder", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    const beforeBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(10),
      destAmount: new anchor.BN(10),
      refundRecipient: testClient.deployer.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      decimals: tokenInfo.decimal,
    };
    const dst_token = Buffer.from("dst_token");
    const recipient = Buffer.from("recipient");
    const signature = await testClient.asset_forwarder_program.methods
      .iDeposit(depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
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
      tokenInfo.deployerAssociatePda
    );
    assert(
      beforeBalance.sub(new anchor.BN(depositData.amount)).eq(afterBalance)
    );
  });

  it("i_deposit_native_from_asset_forwarder", async () => {
    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(10),
      destAmount: new anchor.BN(10),
      refundRecipient: testClient.deployer.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      decimals: 9,
    };
    const dst_token = Buffer.from("dst_token");
    const recipient = Buffer.from("recipient");

    // wrap sol
    const wrappedAtaAccount = await getOrCreateAssociatedTokenAccount(
      testClient.provider.connection,
      testClient.deployer,
      NATIVE_MINT,
      testClient.deployer.publicKey,
      true,
      "confirmed",
      {
        commitment: "confirmed",
      }
    );
    const ixs = [];
    if (wrappedAtaAccount.amount < depositData.amount.toNumber()) {
      ixs.push(
        SystemProgram.transfer({
          fromPubkey: testClient.deployer.publicKey,
          toPubkey: wrappedAtaAccount.address,
          lamports:
            depositData.amount.toNumber() - Number(wrappedAtaAccount.amount),
        })
      );
      ixs.push(createSyncNativeInstruction(wrappedAtaAccount.address));
    }
    const assetForwarderAssociateToken = await getAssociatedTokenAddress(
      NATIVE_MINT,
      testClient.assetForwarderAccount,
      true
    );
    const beforeAssetForwarderBalance = await testClient.tokenBalance(
      assetForwarderAssociateToken,
      TOKEN_PROGRAM_ID
    );
    ixs.push(
      await testClient.asset_forwarder_program.methods
        .iDeposit(depositData, dst_token, recipient)
        .accounts({
          assetForwarderAccount: testClient.assetForwarderAccount,
          depositor: testClient.deployer.publicKey,
          depositorAssociateToken: wrappedAtaAccount.address,
          assetForwarderAssociateToken,
          mint: NATIVE_MINT,
          tokenProgram: TOKEN_PROGRAM_ID,
          associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
          systemProgram: SystemProgram.programId,
        })
        .instruction()
    );
    const signature = await sendAndConfirmTransaction(
      testClient.provider.connection,
      new Transaction().add(...ixs),
      [testClient.deployer],
      {
        commitment: "confirmed",
      }
    );
    const fundDepositedEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsDeposited"
    );
    console.log(fundDepositedEvent);
    assert(
      fundDepositedEvent.srcToken.toString() ==
        [...TOKEN_PROGRAM_ID.toBytes(), ...NATIVE_MINT.toBytes()].toString()
    );
    assert(
      fundDepositedEvent.destAmount.toString() ==
        depositData.destAmount.toString()
    );
    const afterAssetForwarderBalance = await testClient.tokenBalance(
      assetForwarderAssociateToken,
      TOKEN_PROGRAM_ID
    );
    assert(
      beforeAssetForwarderBalance
        .add(new anchor.BN(depositData.amount))
        .eq(afterAssetForwarderBalance)
    );
  });
};
