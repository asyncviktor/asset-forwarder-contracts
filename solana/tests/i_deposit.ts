import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { ADMIN, PAUSER, RESOURCE_SETTER, getPayer } from "./utils";
import { ethers } from "ethers";
import {
  Keypair,
  Transaction,
  LAMPORTS_PER_SOL,
  sendAndConfirmTransaction,
  SystemProgram,
  Account,
  PublicKey,
} from "@solana/web3.js";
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
} from "@solana/spl-token";
import { BorshCoder, EventParser, web3 } from "@coral-xyz/anchor";
import type { TokenMetadata } from "@solana/spl-token-metadata";
import {
  createInitializeInstruction,
  pack,
  createUpdateFieldInstruction,
  createRemoveKeyInstruction,
} from "@solana/spl-token-metadata";
import { BN, min } from "bn.js";
import assert from "assert";

const CHAIN_ID = "CHAIN_ID";
const ROUTER_MIDDLEWARE_ADDR = "ROUTER_MIDDLEWARE_ADDR";
const MAX_APPROVAL = new anchor.BN("100000000000000000000000000000");

describe("asset forwarder", () => {
  let notPauserPdaAccount: anchor.web3.PublicKey;
  let gatewayAuthority: anchor.web3.PublicKey;
  let dappVaultPubKey: anchor.web3.PublicKey;
  let dappPauserPdaAccount: anchor.web3.PublicKey;
  let dappResourceSetterPdaAccount: anchor.web3.PublicKey;
  let dappAdminPdaAccount: anchor.web3.PublicKey;
  let randomGatewayAccount: Keypair;
  let adminPdaPubKey: anchor.web3.PublicKey;

  const provider = anchor.AnchorProvider.local();
  anchor.setProvider(provider);

  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  const af_account = anchor.web3.Keypair.generate();
  const dapp_account = anchor.web3.Keypair.generate();

  const gateway_account = anchor.web3.Keypair.generate();

  let signer: Keypair;
  const mint = Keypair.generate();

  let signerATAPubKey: PublicKey;
  let mintPubKey: PublicKey;
  let authorityATAPubKey: PublicKey;

  const USDC_Decimals = 9;
  beforeEach(async () => {
    signer = await getPayer();
  });

  it("initialize usdc token", async () => {
    // https://github.dev/solana-labs/solana-program-library/tree/master/token/program
    const metadata: TokenMetadata = {
      mint: mint.publicKey,
      name: "USDT",
      symbol: "USDT",
      uri: "usdt.io",
      additionalMetadata: [], //["new-field", "new-value"]
    };
    const mintLen = getMintLen([ExtensionType.MetadataPointer]);
    const metadataLen = TYPE_SIZE + LENGTH_SIZE + pack(metadata).length;

    const mintLamports =
      await provider.connection.getMinimumBalanceForRentExemption(
        mintLen + metadataLen
      );

    // https://solana.stackexchange.com/questions/9407/solana-token2022-metadata/9412#9412
    const mintTransaction = new Transaction().add(
      SystemProgram.createAccount({
        fromPubkey: signer.publicKey,
        newAccountPubkey: mint.publicKey,
        space: mintLen,
        lamports: mintLamports,
        programId: TOKEN_2022_PROGRAM_ID,
      }),
      createInitializeMetadataPointerInstruction(
        mint.publicKey,
        signer.publicKey,
        mint.publicKey,
        TOKEN_2022_PROGRAM_ID
      ),
      createInitializeMintInstruction(
        mint.publicKey,
        USDC_Decimals,
        signer.publicKey,
        null,
        TOKEN_2022_PROGRAM_ID
      ),
      createInitializeInstruction({
        programId: TOKEN_2022_PROGRAM_ID,
        mint: mint.publicKey,
        metadata: mint.publicKey,
        name: metadata.name,
        symbol: metadata.symbol,
        uri: metadata.uri,
        mintAuthority: signer.publicKey,
        updateAuthority: signer.publicKey,
      })
    );
    const sig = await sendAndConfirmTransaction(
      provider.connection,
      mintTransaction,
      [signer, mint],
      {
        commitment: "confirmed",
      }
    );
    console.log("Signature:", sig);
    const mintInfo = await getMint(
      provider.connection,
      mint.publicKey,
      "confirmed",
      TOKEN_2022_PROGRAM_ID
    );
    mintPubKey = mintInfo.address;
    assert(mintInfo.decimals == USDC_Decimals);

    const tokenMetadata = await getTokenMetadata(
      provider.connection,
      mint.publicKey
    );
    assert(tokenMetadata.symbol == "USDT");
    assert(tokenMetadata.name == "USDT");

    let signerATA = await getOrCreateAssociatedTokenAccount(
      provider.connection,
      signer,
      mintPubKey,
      signer.publicKey,
      true,
      "confirmed",
      {
        commitment: "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    );
    signerATAPubKey = signerATA.address;

    const account = await getAccount(
      provider.connection,
      signerATAPubKey,
      "confirmed",
      TOKEN_2022_PROGRAM_ID
    );
    assert(account.amount.toString() == "0");
  });

  it("mint 10^9 token to signerATA", async () => {
    const supply = BigInt(
      new anchor.BN("1000000000")
        .mul(new anchor.BN(10).pow(new anchor.BN(USDC_Decimals)))
        .toString()
    );
    let signature = await mintTo(
      provider.connection,
      signer,
      mintPubKey,
      signerATAPubKey,
      signer.publicKey,
      supply,
      [signer],
      {
        commitment: "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    ).catch(console.log);
    console.log("mint tx:", signature);
    const account = await getAccount(
      provider.connection,
      signerATAPubKey,
      "confirmed",
      TOKEN_2022_PROGRAM_ID
    );
    assert(account.amount.toString() == supply.toString());
  });

  it("initialize asset forwarder", async () => {
    [gatewayAuthority] = anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode("authority")],
      af_program.programId
    );
    [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
      af_program.programId
    );

    await af_program.methods
      .initialize(CHAIN_ID, ROUTER_MIDDLEWARE_ADDR, gateway_account.publicKey)
      .accounts({
        assetForwarderAccount: af_account.publicKey,
        signer: signer.publicKey,
        authority: gatewayAuthority,
        adminPdaAccount: adminPdaPubKey,
      })
      .signers([signer, af_account])
      .rpc({
        commitment: "confirmed",
      })
      .catch(console.log);

    const account = await af_program.account.assetForwarderAccount.fetch(
      af_account.publicKey
    );
    assert(account.chainId == CHAIN_ID);

    //TODO: vailidate account data

    const afATA = await getOrCreateAssociatedTokenAccount(
      provider.connection,
      signer,
      mintPubKey,
      gatewayAuthority,
      true,
      "confirmed",
      {
        commitment: "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    );
    authorityATAPubKey = afATA.address;
  });

  it("approve asset forwarder authority pda", async () => {
    await approveChecked(
      provider.connection,
      signer,
      mintPubKey,
      signerATAPubKey,
      gatewayAuthority,
      signer.publicKey,
      BigInt(MAX_APPROVAL.toString()),
      USDC_Decimals,
      [signer],
      { commitment: "confirmed" },
      TOKEN_2022_PROGRAM_ID
    ).catch(console.log);

    const a = await getAccount(
      provider.connection,
      signerATAPubKey,
      "confirmed",
      TOKEN_2022_PROGRAM_ID
    );
    console.log(a.delegatedAmount.toString());
    assert(a.delegate.toBase58() == gatewayAuthority.toBase58());
  });

  it("i_deposit", async () => {
    const beforeBalance = new anchor.BN(
      (
        await getAccount(
          provider.connection,
          authorityATAPubKey,
          "confirmed",
          TOKEN_2022_PROGRAM_ID
        )
      ).amount.toString()
    );

    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(10),
      destAmount: new anchor.BN(10),
      srcToken: mintPubKey,
      refundRecipient: signer.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
    };

    const dst_token = Buffer.from("dst_token");
    const recipient = Buffer.from("recipient");
    const tx = await af_program.methods
      .iDeposit(depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount: af_account.publicKey,
        depositor: signer.publicKey,
        from: signerATAPubKey,
        to: gatewayAuthority,
        toAta: authorityATAPubKey,
        mint: mintPubKey,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([signer])
      .rpc({
        commitment: "confirmed",
      });

    const txReceipt = await provider.connection.getTransaction(tx, {
      commitment: "confirmed",
    });
    const eventParser = new EventParser(
      af_program.programId,
      new BorshCoder(af_program.idl)
    );
    const [fundDepositedEvent] = eventParser.parseLogs(
      txReceipt.meta.logMessages
    );
    console.log(fundDepositedEvent);
    const afterBalance = new anchor.BN(
      (
        await getAccount(
          provider.connection,
          authorityATAPubKey,
          "confirmed",
          TOKEN_2022_PROGRAM_ID
        )
      ).amount.toString()
    );

    assert(
      beforeBalance.add(new anchor.BN(depositData.amount)).eq(afterBalance)
    );
  });

  it("i_deposit_native", async () => {
    const beforeBalance = new anchor.BN(
      (
        await getAccount(
          provider.connection,
          authorityATAPubKey,
          "confirmed",
          TOKEN_2022_PROGRAM_ID
        )
      ).amount.toString()
    );

    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(10),
      destAmount: new anchor.BN(10),
      srcToken: mintPubKey,
      refundRecipient: signer.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
    };

    const dst_token = Buffer.from("dst_token");
    const recipient = Buffer.from("recipient");
    const tx = await af_program.methods
      .iDeposit(depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount: af_account.publicKey,
        depositor: signer.publicKey,
        from: signerATAPubKey,
        to: gatewayAuthority,
        toAta: authorityATAPubKey,
        mint: mintPubKey,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([signer])
      .rpc({
        commitment: "confirmed",
      });

    const txReceipt = await provider.connection.getTransaction(tx, {
      commitment: "confirmed",
    });
    const eventParser = new EventParser(
      af_program.programId,
      new BorshCoder(af_program.idl)
    );
    const [fundDepositedEvent] = eventParser.parseLogs(
      txReceipt.meta.logMessages
    );
    console.log(fundDepositedEvent);
    const afterBalance = new anchor.BN(
      (
        await getAccount(
          provider.connection,
          authorityATAPubKey,
          "confirmed",
          TOKEN_2022_PROGRAM_ID
        )
      ).amount.toString()
    );

    assert(
      beforeBalance.add(new anchor.BN(depositData.amount)).eq(afterBalance)
    );
  });

  it("i_deposit_usdc", async () => {
    const beforeBalance = new anchor.BN(
      (
        await getAccount(
          provider.connection,
          authorityATAPubKey,
          "confirmed",
          TOKEN_2022_PROGRAM_ID
        )
      ).amount.toString()
    );

    const depositData = {
      partnerId: new anchor.BN(1),
      amount: new anchor.BN(10),
      destAmount: new anchor.BN(10),
      srcToken: mintPubKey,
      refundRecipient: signer.publicKey,
      destChainIdBytes: Array.from(
        ethers.getBytes(
          "0x3500000000000000000000000000000000000000000000000000000000000000"
        )
      ),
    };

    const dst_token = Buffer.from("dst_token");
    const recipient = Buffer.from("recipient");
    const tx = await af_program.methods
      .iDeposit(depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount: af_account.publicKey,
        depositor: signer.publicKey,
        from: signerATAPubKey,
        to: gatewayAuthority,
        toAta: authorityATAPubKey,
        mint: mintPubKey,
        tokenProgram: TOKEN_2022_PROGRAM_ID,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        systemProgram: SystemProgram.programId,
      })
      .signers([signer])
      .rpc({
        commitment: "confirmed",
      });

    const txReceipt = await provider.connection.getTransaction(tx, {
      commitment: "confirmed",
    });
    const eventParser = new EventParser(
      af_program.programId,
      new BorshCoder(af_program.idl)
    );
    const [fundDepositedEvent] = eventParser.parseLogs(
      txReceipt.meta.logMessages
    );
    console.log(fundDepositedEvent);
    const afterBalance = new anchor.BN(
      (
        await getAccount(
          provider.connection,
          authorityATAPubKey,
          "confirmed",
          TOKEN_2022_PROGRAM_ID
        )
      ).amount.toString()
    );

    assert(
      beforeBalance.add(new anchor.BN(depositData.amount)).eq(afterBalance)
    );
  });
});

export function getHexAddress(pubKey: PublicKey): string {
  return "0x" + Buffer.from(pubKey.toBytes()).toString("hex");
}
