import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import {
  AccountMeta,
  Keypair,
  PublicKey,
  SystemProgram,
  Transaction,
  TransactionMessage,
  VersionedTransaction,
  sendAndConfirmRawTransaction,
} from "@solana/web3.js";
import assert from "assert";
import { TestClient } from "./test-utils/test_client";
import {
  CLAIM_MSG_HASH_SEED_PREFIX,
  MulticallInstruction,
  getIRelayMsgHash,
  toLeBytes,
} from "../utils/utils";
import {
  ExtensionType,
  createInitializeMintInstruction,
  createInitializePermanentDelegateInstruction,
  mintTo,
  createAccount,
  getMintLen,
  TOKEN_2022_PROGRAM_ID,
  createMint,
  getAccount,
  createAssociatedTokenAccount,
  TYPE_SIZE,
  LENGTH_SIZE,
  createInitializeMetadataPointerInstruction,
  createAssociatedTokenAccountInstruction,
  getTokenMetadata,
  getOrCreateAssociatedTokenAccount,
  getMint,
  getAssociatedTokenAddressSync,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  approve,
  approveChecked,
  setAuthority,
  getMintCloseAuthority,
  AuthorityType,
  getAssociatedTokenAddress,
  Account,
  createMintToInstruction,
  createRevokeInstruction,
  createInitializeInstruction,
} from "@solana/spl-token";
import type { TokenMetadata } from "@solana/spl-token-metadata";
import { pack } from "@solana/spl-token-metadata";
import { Multicall } from "../target/types/multicall";

export const multiCallTests = async (testClient: TestClient) => {
  const recipient = anchor.web3.Keypair.generate();

  it("multi call", async () => {
    const mintKeyPair = anchor.web3.Keypair.generate();
    const amount = new anchor.BN(10000);
    const decimal = 9;
    const supply = BigInt(
      amount.mul(new anchor.BN(10).pow(new anchor.BN(decimal))).toString()
    );
    const name = "MultiCall";
    const symbol = "MCL";
    const uri = "mlc.io";
    const mintTo = testClient.deployer.publicKey;

    // https://github.dev/solana-labs/solana-program-library/tree/master/token/program
    const metadata: TokenMetadata = {
      mint: mintKeyPair.publicKey,
      name: name,
      symbol: symbol,
      uri,
      additionalMetadata: [], //["new-field", "new-value"]
    };
    const mintLen = getMintLen([ExtensionType.MetadataPointer]);
    const metadataLen = TYPE_SIZE + LENGTH_SIZE + pack(metadata).length;
    const mintLamports =
      await testClient.provider.connection.getMinimumBalanceForRentExemption(
        mintLen + metadataLen
      );

    const associatedTokenAddress = getAssociatedTokenAddressSync(
      mintKeyPair.publicKey,
      mintTo,
      false,
      TOKEN_2022_PROGRAM_ID,
      ASSOCIATED_TOKEN_PROGRAM_ID
    );
    // https://solana.stackexchange.com/questions/9407/solana-token2022-metadata/9412#9412

    const instructions = [
      SystemProgram.createAccount({
        fromPubkey: testClient.deployer.publicKey,
        newAccountPubkey: mintKeyPair.publicKey,
        space: mintLen,
        lamports: mintLamports,
        programId: TOKEN_2022_PROGRAM_ID,
      }),
      createInitializeMetadataPointerInstruction(
        mintKeyPair.publicKey,
        testClient.deployer.publicKey,
        mintKeyPair.publicKey,
        TOKEN_2022_PROGRAM_ID
      ),
      createInitializeMintInstruction(
        mintKeyPair.publicKey,
        decimal,
        testClient.deployer.publicKey,
        null,
        TOKEN_2022_PROGRAM_ID
      ),
      createInitializeInstruction({
        programId: TOKEN_2022_PROGRAM_ID,
        mint: mintKeyPair.publicKey,
        metadata: mintKeyPair.publicKey,
        name: metadata.name,
        symbol: metadata.symbol,
        uri: metadata.uri,
        mintAuthority: testClient.deployer.publicKey,
        updateAuthority: testClient.deployer.publicKey,
      }),
      createAssociatedTokenAccountInstruction(
        testClient.deployer.publicKey,
        associatedTokenAddress,
        testClient.deployer.publicKey,
        mintKeyPair.publicKey,
        TOKEN_2022_PROGRAM_ID,
        ASSOCIATED_TOKEN_PROGRAM_ID
      ),
      createMintToInstruction(
        mintKeyPair.publicKey,
        associatedTokenAddress,
        testClient.deployer.publicKey,
        supply,
        [testClient.deployer],
        TOKEN_2022_PROGRAM_ID
      ),
      createRevokeInstruction(
        associatedTokenAddress,
        testClient.deployer.publicKey,
        [testClient.deployer],
        TOKEN_2022_PROGRAM_ID
      ),
    ];
    const remainingAccounts = [];
    const ainstructions = [];
    let to = 0;
    for (const ix of instructions) {
      to += ix.keys.length + 1;
      ainstructions.push({
        programId: ix.programId,
        to,
        data: ix.data,
      });
      remainingAccounts.push(...ix.keys);
      remainingAccounts.push({
        pubkey: ix.programId,
        isSigner: false,
        isWritable: true,
      });
    }

    // const tx = await multicall(testClient, ainstructions, remainingAccounts, [
    //   mintKeyPair,
    // ]);
    const multiCallProgram = anchor.workspace
      .Multicall as anchor.Program<Multicall>;
    const tx = await multiCallProgram.methods
      .multicall(ainstructions)
      .remainingAccounts(remainingAccounts)
      .signers([testClient.deployer, mintKeyPair])
      .rpc({
        "commitment": "confirmed",
      });
    console.log(
      await testClient.provider.connection.getTransaction(tx, {
        commitment: "confirmed",
      })
    );

    // deploy a token
    // mint some
    // transfer
    // do i deposit
    // do i relay
  });
};

async function multicall(
  testClient: TestClient,
  ainstructions: MulticallInstruction[],
  remainingAccounts: AccountMeta[],
  signers?: Keypair[]
): Promise<string> {
  const multiCallProgram = anchor.workspace
    .Multicall as anchor.Program<Multicall>;

  const message = new TransactionMessage({
    payerKey: testClient.deployer.publicKey,
    recentBlockhash: (await testClient.provider.connection.getLatestBlockhash())
      .blockhash,
    instructions: [
      await multiCallProgram.methods
        .multicall(ainstructions)
        .remainingAccounts(remainingAccounts)
        .instruction(),
    ],
  }).compileToV0Message();
  const versionedTx = new VersionedTransaction(message);
  versionedTx.sign([testClient.deployer, ...(signers || [])]);

  return await sendAndConfirmRawTransaction(
    testClient.provider.connection,
    Buffer.from(versionedTx.serialize()),
    {
      commitment: "confirmed",
    }
  );
}
