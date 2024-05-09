import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import { SystemProgram, PublicKey } from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  ASSOCIATED_TOKEN_PROGRAM_ID,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";

export const iDepositMessageTests = async (testClient: TestClient) => {
  it("i_deposit_message_from_asset_forwarder", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    const beforeBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(10),
      destAmount: new anchor.BN(10),
      srcToken: tokenInfo.mint,
      refundRecipient: testClient.deployer.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      decimals: tokenInfo.decimal,
    };
    await testClient.approveChecked(
      tokenInfo.mint,
      "USDT",
      depositData.amount,
      testClient.assetForwarderVaultAccount
    );
    const dst_token = Buffer.from("dst_token");
    const recipient = Buffer.from("recipient");
    const packet = Buffer.from([]);
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(packet);

    const signature = await testClient.asset_forwarder_program.methods
      .iDepositMessage(packetSeed, depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
        vault: testClient.assetForwarderVaultAccount,
        vaultAssociateToken: tokenInfo.vaultAssociatePda,
        packetAccount,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const fundDepositedMessageEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsDepositedWithMessage"
    );
    console.log(fundDepositedMessageEvent);
    const afterBalance = await testClient.tokenBalance(
      tokenInfo.deployerAssociatePda
    );
    assert(
      beforeBalance.sub(new anchor.BN(depositData.amount)).eq(afterBalance)
    );
  });

  it("i_deposit_message_native_from_asset_forwarder", async () => {
    const beforeBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderVaultAccount,
      { "commitment": "confirmed" }
    );
    const packet = Buffer.from([]);
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(packet);
    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(10),
      destAmount: new anchor.BN(10),
      srcToken: new PublicKey(0),
      refundRecipient: testClient.deployer.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      decimals: null,
    };
    const dst_token = Buffer.from("0x4A7239751857bCc1Cd75485FdE66B07224C448Bf");
    const recipient = Buffer.from("0x4A7239751857bCc1Cd75485FdE66B07224C448Bf");
    const signature = await testClient.asset_forwarder_program.methods
      .iDepositMessage(packetSeed, depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: null,
        vault: testClient.assetForwarderVaultAccount,
        vaultAssociateToken: null,
        packetAccount,
        mint: null,
        tokenProgram: null,
        associatedTokenProgram: null,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
    const fundDepositedMessageEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsDepositedWithMessage"
    );
    console.log(fundDepositedMessageEvent);
    const afterBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderVaultAccount,
      { "commitment": "confirmed" }
    );
    assert(beforeBalance + depositData.amount.toNumber() == afterBalance);
  });
};
