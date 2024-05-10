import { SystemProgram } from "@solana/web3.js";
import { TestClient } from "./test-utils/test_client";
import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import { transferSOL } from "../utils/utils";
import assert from "assert";
import {
  ASSOCIATED_TOKEN_PROGRAM_ID,
  TOKEN_2022_PROGRAM_ID,
  getOrCreateAssociatedTokenAccount,
  transfer,
} from "@solana/spl-token";

export const iReceiveTests = async (testClient: TestClient) => {
  type TokenType = {
    isNative: boolean;
    amount: number;
    decimals?: number;
  };

  function getIReceivePayload(tokens: TokenType[]): Uint8Array {
    let size = 0;
    for (let idx = 0; idx < tokens.length; idx++) {
      if (tokens[idx].isNative) size += 9; // 1 + 8
      else size += 10; // 1 + 8 + 1
    }
    const data = new Uint8Array(size);
    let offset = 0;
    for (let idx = 0; idx < tokens.length; idx++) {
      data.set(tokens[idx].isNative ? [1] : [0], offset);
      offset += 1;
      data.set(
        ethers.getBytes(
          ethers.zeroPadBytes(
            ethers
              .getBytes(ethers.toBeHex(tokens[idx].amount.toString()))
              .reverse(),
            8
          )
        ),
        offset
      );
      offset += 8;
      if (!tokens[idx].isNative) {
        data.set(
          ethers.getBytes(
            ethers.zeroPadBytes(ethers.toBeHex(tokens[idx].decimals), 1)
          ),
          offset
        );
        offset += 1;
      }
    }
    return data;
  }

  it("i_receive_native_withdrawal", async () => {
    const native = {
      isNative: true,
      amount: 100,
      decimals: null,
    };
    const payload = getIReceivePayload([native]);
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      testClient.recipient.publicKey,
      1000000000
    );
    await transferSOL(
      testClient.provider,
      testClient.deployer,
      testClient.assetForwarderVaultAccount,
      100
    );
    const beforeBalance = await testClient.provider.connection.getBalance(
      testClient.recipient.publicKey,
      { "commitment": "confirmed" }
    );
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(
        Buffer.from(Array.from(payload))
      );
    const tx = await testClient.asset_forwarder_program.methods
      .iReceive(testClient.routerMiddlewareBase, "router_9625-1")
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        packetAccount,
        gatewayAuthority: testClient.deployer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .remainingAccounts([
        {
          pubkey: testClient.assetForwarderVaultAccount,
          isSigner: false,
          isWritable: true,
        },
        {
          pubkey: testClient.recipient.publicKey,
          isSigner: false,
          isWritable: true,
        },
      ])
      .rpc({
        "commitment": "confirmed",
      });
    const afterBalance = await testClient.provider.connection.getBalance(
      testClient.recipient.publicKey,
      { "commitment": "confirmed" }
    );
    assert(beforeBalance + native.amount == afterBalance);
  });

  it("i_receive_spl_withdrawal", async () => {
    const tokenInfo = testClient.tokens["USDT"];
    const splToken = {
      isNative: false,
      amount: 1234589109190,
      decimals: tokenInfo.decimal,
    };
    const payload = getIReceivePayload([splToken]);
    const recipientAssociateAccount = await getOrCreateAssociatedTokenAccount(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.mint,
      testClient.recipient.publicKey,
      true,
      "confirmed",
      {
        "commitment": "confirmed",
      },
      TOKEN_2022_PROGRAM_ID,
      ASSOCIATED_TOKEN_PROGRAM_ID
    );
    await transfer(
      testClient.provider.connection,
      testClient.deployer,
      tokenInfo.deployerAssociatePda,
      tokenInfo.vaultAssociatePda,
      testClient.deployer,
      splToken.amount,
      [testClient.deployer],
      { "commitment": "confirmed" },
      TOKEN_2022_PROGRAM_ID
    );
    const beforeBalance = await testClient.tokenBalance(
      recipientAssociateAccount.address
    );
    const { packetAccount, packetSeed } =
      await testClient.createAssetForwarderPacketAccount(
        Buffer.from(Array.from(payload))
      );
    const tx = await testClient.asset_forwarder_program.methods
      .iReceive(testClient.routerMiddlewareBase, "router_9625-1")
      .accounts({
        assetForwarderAccount: testClient.assetForwarderAccount,
        packetAccount,
        gatewayAuthority: testClient.deployer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .signers([testClient.deployer])
      .remainingAccounts([
        {
          pubkey: testClient.assetForwarderVaultAccount,
          isSigner: false,
          isWritable: true,
        },
        {
          pubkey: recipientAssociateAccount.address,
          isSigner: false,
          isWritable: true,
        },
        {
          pubkey: TOKEN_2022_PROGRAM_ID,
          isSigner: false,
          isWritable: true,
        },
        {
          pubkey: tokenInfo.vaultAssociatePda,
          isSigner: false,
          isWritable: true,
        },
        {
          pubkey: tokenInfo.mint,
          isSigner: false,
          isWritable: true,
        },
      ])
      .rpc({
        "commitment": "confirmed",
      })
      .catch(console.log);
    const afterBalance = await testClient.tokenBalance(
      recipientAssociateAccount.address
    );
    assert(beforeBalance.add(new anchor.BN(splToken.amount)).eq(afterBalance));
  });
};
