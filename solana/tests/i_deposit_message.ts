import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import {
  SystemProgram,
  PublicKey,
  Keypair,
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
  transferChecked,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";
import { transferSOL } from "../utils/utils";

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
    const packet = Buffer.from([]);
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(packet);

    const signature = await testClient.asset_forwarder_program.methods
      .iDepositMessage(packetSeed, depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: testClient.deployer.publicKey,
        depositorAssociateToken: tokenInfo.deployerAssociatePda,
        assetForwarderAssociateToken: tokenInfo.assetForwarderAssociatePda,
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
    const packet = Buffer.from([]);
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
      decimals: null,
    };
    const dst_token = Buffer.from("0x4A7239751857bCc1Cd75485FdE66B07224C448Bf");
    const recipient = Buffer.from("0x4A7239751857bCc1Cd75485FdE66B07224C448Bf");

    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(packet);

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
        .iDepositMessage(packetSeed, depositData, dst_token, recipient)
        .accounts({
          assetForwarderAccount: testClient.assetForwarderAccount,
          depositor: testClient.deployer.publicKey,
          depositorAssociateToken: wrappedAtaAccount.address,
          assetForwarderAssociateToken,
          packetAccount,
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
    const fundDepositedMessageEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsDepositedWithMessage"
    );
    console.log(fundDepositedMessageEvent);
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

  it("only account manager can delete it", async () => {
    const depositor = new Keypair();
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      depositor.publicKey,
      2000000000
    );

    const packet = Buffer.from([]);
    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(10),
      destAmount: new anchor.BN(10),
      refundRecipient: depositor.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
      decimals: null,
    };
    const dst_token = Buffer.from("0x4A7239751857bCc1Cd75485FdE66B07224C448Bf");
    const recipient = Buffer.from("0x4A7239751857bCc1Cd75485FdE66B07224C448Bf");

    const tokenInfo = testClient.tokens["USDT"];
    const depositorAssociateToken = await getOrCreateAssociatedTokenAccount(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.mint,
      depositor.publicKey,
      true,
      "confirmed",
      {
        commitment: "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    );

    await transferChecked(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.deployerAssociatePda,
      tokenInfo.mint,
      depositorAssociateToken.address,
      testClient.deployer.publicKey,
      depositData.amount.toNumber(),
      tokenInfo.decimal,
      [],
      {
        "commitment": "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    );

    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(packet, depositor);
    const signature = await testClient.asset_forwarder_program.methods
      .iDepositMessage(packetSeed, depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        depositor: depositor.publicKey,
        depositorAssociateToken: depositorAssociateToken.address,
        assetForwarderAssociateToken: tokenInfo.assetForwarderAssociatePda,
        packetAccount,
        mint: tokenInfo.mint,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([depositor])
      .rpc({
        commitment: "confirmed",
      });
    const fundDepositedMessageEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsDepositedWithMessage"
    );
    console.log(fundDepositedMessageEvent);
    // try deleting by depositor;
    try {
      await testClient.asset_forwarder_program.methods
        .deletePacketAccount(packetSeed)
        .accounts({
          accountManager: null,
          packetAccount,
          creator: depositor.publicKey,
          signer: depositor.publicKey,
        })
        .signers([depositor])
        .rpc({
          commitment: "confirmed",
        });
      assert(false);
    } catch (error) {}

    const [deployerAccountManagerRolePubKey] =
      anchor.web3.PublicKey.findProgramAddressSync(
        [
          anchor.utils.bytes.utf8.encode("ACCOUNT_MANAGER"),
          testClient.deployer.publicKey.toBuffer(),
        ],
        testClient.asset_forwarder_program.programId
      );
    await testClient.asset_forwarder_program.methods
      .deletePacketAccount(packetSeed)
      .accounts({
        accountManager: deployerAccountManagerRolePubKey,
        packetAccount,
        creator: depositor.publicKey,
        signer: testClient.deployer.publicKey,
      })
      .signers([testClient.deployer])
      .rpc({
        commitment: "confirmed",
      });
  });
};
