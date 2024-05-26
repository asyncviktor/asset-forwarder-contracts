import * as anchor from "@coral-xyz/anchor";
import { SystemProgram, PublicKey } from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  ASSOCIATED_TOKEN_PROGRAM_ID,
} from "@solana/spl-token";
import { BN, min } from "bn.js";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";

export const iDepositInfoTests = async (testClient: TestClient) => {
  it("i_deposit_info_with_withdraw", async () => {
    let deposit_id = new anchor.BN(1);
    const signature = await testClient.asset_forwarder_program.methods
      .iDepositInfo(new PublicKey(0), new anchor.BN(0), deposit_id, true, null)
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

  it("i_deposit_info_with_native_fee", async () => {
    const beforeBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderAccount,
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
    const afterBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderAccount,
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
};
