import * as anchor from "@coral-xyz/anchor";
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
  TOKEN_PROGRAM_ID,
  getAssociatedTokenAddress,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";

export const iDepositInfoTests = async (testClient: TestClient) => {
  it("i_deposit_info_with_withdraw", async () => {
    let deposit_id = new anchor.BN(1);
    const signature = await testClient.asset_forwarder_program.methods
      .iDepositInfo(new anchor.BN(0), deposit_id, true)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: null,
        assetForwarderAssociateToken: null,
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

  it("i_deposit_info_with_spl_token_as_fee", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    const beforeDeployerBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const beforeVaultBalance = await testClient.tokenBalance(
      tokenInfo.assetForwarderAssociatePda
    );
    let deposit_id = new anchor.BN(1);
    let fee_amount = new anchor.BN(1000);
    await testClient.approveChecked(
      tokenInfo.mint,
      "USDT",
      fee_amount,
      testClient.assetForwarderAccount
    );
    const signature = await testClient.asset_forwarder_program.methods
      .iDepositInfo(fee_amount, deposit_id, false)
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
      tokenInfo.assetForwarderAssociatePda
    );
    assert(beforeDeployerBalance.sub(fee_amount).eq(afterDeployerBalance));
    assert(beforeVaultBalance.add(fee_amount).eq(afterVaultBalance));
  });

  it("i_deposit_info_with_native_fee", async () => {
    let deposit_id = new anchor.BN(1);
    let fee_amount = new anchor.BN(1000);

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
    if (wrappedAtaAccount.amount < fee_amount.toNumber()) {
      ixs.push(
        SystemProgram.transfer({
          fromPubkey: testClient.deployer.publicKey,
          toPubkey: wrappedAtaAccount.address,
          lamports: fee_amount.toNumber() - Number(wrappedAtaAccount.amount),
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
        .iDepositInfo(fee_amount, deposit_id, false)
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
    const iDepositInfoEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "DepositInfoUpdate"
    );
    console.log(iDepositInfoEvent);
    const afterAssetForwarderBalance = await testClient.tokenBalance(
      assetForwarderAssociateToken,
      TOKEN_PROGRAM_ID
    );
    assert(
      beforeAssetForwarderBalance
        .add(new anchor.BN(fee_amount))
        .eq(afterAssetForwarderBalance)
    );
  });
};
