import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import {
  ADMIN,
  PAUSER,
  RESOURCE_SETTER,
  getDepositForBurnPdas,
  getPayer,
  getPrograms,
} from "./utils";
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
  TOKEN_PROGRAM_ID,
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
  let messageSentEventDataPubKey: anchor.web3.PublicKey;
  let assetForwarderPdaPubKey: anchor.web3.PublicKey;

  const provider = anchor.AnchorProvider.local();
  anchor.setProvider(provider);

  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  const dapp_account = anchor.web3.Keypair.generate();

  const gateway_account = anchor.web3.Keypair.generate();

  let signer: Keypair;
  const mint = Keypair.generate();

  let signerATAPubKey: PublicKey;
  let mintPubKey: PublicKey;
  let authorityATAPubKey: PublicKey;

  const USDC_Decimals = 6;
  beforeEach(async () => {
    signer = await getPayer();
  });

  it("init", async () => {
    [assetForwarderPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode("asset_forwarder")],
      af_program.programId
    );
  });

  it("initialize usdc token", async () => {
    // https://github.dev/solana-labs/solana-program-library/tree/master/token/program

    const tx = await createMint(
      provider.connection,
      signer,
      signer.publicKey,
      null,
      USDC_Decimals,
      mint,
      {
        commitment: "confirmed",
      },
      TOKEN_PROGRAM_ID
    );
    mintPubKey = mint.publicKey;
    const mintInfo = await getMint(
      provider.connection,
      mint.publicKey,
      "confirmed",
      TOKEN_PROGRAM_ID
    );
    assert(tx.toBase58() == mintInfo.address.toBase58());
    assert(mintInfo.decimals == USDC_Decimals);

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
      TOKEN_PROGRAM_ID
    );
    signerATAPubKey = signerATA.address;

    const account = await getAccount(
      provider.connection,
      signerATAPubKey,
      "confirmed",
      TOKEN_PROGRAM_ID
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
      TOKEN_PROGRAM_ID
    ).catch(console.log);
    console.log("mint tx:", signature);
    const account = await getAccount(
      provider.connection,
      signerATAPubKey,
      "confirmed",
      TOKEN_PROGRAM_ID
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
    [messageSentEventDataPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode("message_sent_event_data")],
      af_program.programId
    );

    await af_program.methods
      .initialize(CHAIN_ID, ROUTER_MIDDLEWARE_ADDR, gateway_account.publicKey)
      .accounts({
        assetForwarderAccount: assetForwarderPdaPubKey,
        signer: signer.publicKey,
        authority: gatewayAuthority,
        adminPdaAccount: adminPdaPubKey,
      })
      .signers([signer])
      .rpc({
        commitment: "confirmed",
      })
      .catch(console.log);

    const account = await af_program.account.assetForwarderAccount.fetch(
      assetForwarderPdaPubKey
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
      TOKEN_PROGRAM_ID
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
      TOKEN_PROGRAM_ID
    ).catch(console.log);

    const a = await getAccount(
      provider.connection,
      signerATAPubKey,
      "confirmed",
      TOKEN_PROGRAM_ID
    );
    console.log(a.delegatedAmount.toString());
    assert(a.delegate.toBase58() == gatewayAuthority.toBase58());
  });

  it("i_deposit_usdc", async () => {
    // const beforeBalance = new anchor.BN(
    //   (
    //     await getAccount(
    //       provider.connection,
    //       authorityATAPubKey,
    //       "confirmed",
    //       TOKEN_PROGRAM_ID
    //     )
    //   ).amount.toString()
    // );

    // Generate a new keypair for the MessageSent event account.
    const messageSentEventAccountKeypair = Keypair.generate();

    const { messageTransmitterProgram, tokenMessengerMinterProgram } =
      getPrograms(provider);
    const destinationDomain = 0;
    const pdas = getDepositForBurnPdas(
      { messageTransmitterProgram, tokenMessengerMinterProgram },
      mintPubKey,
      destinationDomain
    );

    const recipient = Array.from(
      ethers.getBytes(
        "0x3500000000000000000000000000000000000000000000000000000000000000"
      )
    );

    const src_amount = new BN(100);

    const [dstDetails] = anchor.web3.PublicKey.findProgramAddressSync(
      [new anchor.BN(destinationDomain).toBuffer()],
      af_program.programId
    );

    const tx = await af_program.methods
      .iDepositUsdc(new anchor.BN(1), destinationDomain, recipient, src_amount)
      .accounts({
        assetForwarderAccount: assetForwarderPdaPubKey,
        dstDetails,
        depositor: signer.publicKey,
        from: signerATAPubKey,
        to: gatewayAuthority,
        toAta: authorityATAPubKey,
        mint: mintPubKey,

        localToken: pdas.localToken.publicKey,
        messageTransmitter: pdas.messageTransmitterAccount.publicKey,
        tokenMessenger: pdas.tokenMessengerAccount.publicKey,
        remoteTokenMessenger: pdas.remoteTokenMessengerKey.publicKey,
        tokenMinter: pdas.tokenMinterAccount.publicKey,
        senderAuthorityPda: pdas.authorityPda.publicKey,

        // // taken from here https://explorer.solana.com/tx/wavJpreF7nGUFrXUukdP3k2et9HRj65M7K6CLyJ4WxJPb7c9ozuhgZfabf5c1D3i8oEH69AZBueCSnUq9aStVqF?cluster=devnet
        eventAuthority: "CNfZLeeL4RUxwfPnjA3tLiQt4y43jp4V7bMpga673jf9", // need to figure out how it is generated
        messageSentEventData: messageSentEventDataPubKey,

        ccctpPrgram: tokenMessengerMinterProgram.programId, // both are same from https://explorer.solana.com/tx/wavJpreF7nGUFrXUukdP3k2et9HRj65M7K6CLyJ4WxJPb7c9ozuhgZfabf5c1D3i8oEH69AZBueCSnUq9aStVqF?cluster=devnet
        messageTransmitterProgram: messageTransmitterProgram.programId,
        tokenMessengerMinterProgram: tokenMessengerMinterProgram.programId,
        associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
        tokenProgram: TOKEN_PROGRAM_ID,
        program: tokenMessengerMinterProgram.programId,
        systemProgram: SystemProgram.programId,
      })
      .signers([signer])
      .rpc({
        commitment: "confirmed",
      })
      .catch(console.log);

    // const txReceipt = await provider.connection.getTransaction(tx, {
    //   commitment: "confirmed",
    // });
    // const eventParser = new EventParser(
    //   af_program.programId,
    //   new BorshCoder(af_program.idl)
    // );
    // const [fundDepositedUSDCEvent] = eventParser.parseLogs(
    //   txReceipt.meta.logMessages
    // );
    // console.log(fundDepositedUSDCEvent);

    // const afterBalance = new anchor.BN(
    //   (
    //     await getAccount(
    //       provider.connection,
    //       authorityATAPubKey,
    //       "confirmed",
    //       TOKEN_PROGRAM_ID
    //     )
    //   ).amount.toString()
    // );

    // assert(
    //   beforeBalance.add(new anchor.BN(depositData.amount)).eq(afterBalance)
    // );
  });
});

export function getHexAddress(pubKey: PublicKey): string {
  return "0x" + Buffer.from(pubKey.toBytes()).toString("hex");
}
