import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { MessageHandler } from "../target/types/message_handler";
import { ADMIN, PAUSER, RESOURCE_SETTER, getPayer } from "./utils";
import { ethers } from "ethers";
import { SystemProgram, PublicKey } from "@solana/web3.js";
import {
  TOKEN_2022_PROGRAM_ID,
  ASSOCIATED_TOKEN_PROGRAM_ID,
} from "@solana/spl-token";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";

const CHAIN_ID = "CHAIN_ID";
const ROUTER_MIDDLEWARE_ADDR = "ROUTER_MIDDLEWARE_ADDR";
const MAX_APPROVAL = new anchor.BN("100000000000000000000000000000");
const USDC_DATA_FEE = new anchor.BN(10000000);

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
    await testClient.approveChecked(
      tokenInfo.mint,
      "USDT",
      depositData.amount,
      testClient.assetForwarderAccount
    );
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
    const beforeBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderAccount,
      { "commitment": "confirmed" }
    );
    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(1000),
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
    const signature = await testClient.asset_forwarder_program.methods
      .iDeposit(depositData, dst_token, recipient)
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
    const fundDepositedEvent = await testClient.getEvent(
      signature,
      [testClient.asset_forwarder_program],
      "FundsDeposited"
    );
    console.log(fundDepositedEvent);
    assert(
      fundDepositedEvent.srcToken.toString() ==
        [
          ...new PublicKey(0).toBytes(),
          ...new PublicKey(0).toBytes(),
        ].toString()
    );
    const afterBalance = await testClient.provider.connection.getBalance(
      testClient.assetForwarderAccount,
      { "commitment": "confirmed" }
    );
    assert(beforeBalance + depositData.amount.toNumber() == afterBalance);
  });
};
