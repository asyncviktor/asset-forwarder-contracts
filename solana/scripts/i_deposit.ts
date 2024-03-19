import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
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
import { getDepositForBurnPdas, transferSOL } from "../utils/utils";

(async () => {
  const provider = anchor.AnchorProvider.local("https://api.devnet.solana.com");
  anchor.setProvider(provider);

  const partner_id = new anchor.BN(1);
  const mintRecipient = new PublicKey(
    Array.from(
      ethers.getBytes(
        ethers.zeroPadValue("0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639", 32)
      )
    )
  );

  const src_amount = new BN(100);
  const destinationDomain = 0;
  const USDC_Decimals = 6;

  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;

  const eventAuthority = new PublicKey(
    "CNfZLeeL4RUxwfPnjA3tLiQt4y43jp4V7bMpga673jf9"
  );
  const assetForwarderAccount = "9khHLf4wmMA93h9qJcfEVxkVrHzpupJq96sizeU9iaJd";
  const messageTransmitterProgramId = new PublicKey(
    "CCTPmbSD7gX1bxKPAmg77w8oFzNFpaQiQUWD43TKaecd"
  );
  const tokenMessengerMinterProgramId = new PublicKey(
    "CCTPiPYPc6AsJuwueEnWgSgucamXDZwBd53dQ11YiKX3"
  );
  const [gatewayAuthority] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode("authority")],
    af_program.programId
  );
  const mintPubKey = new PublicKey(
    "4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU"
  );
  const pdas = getDepositForBurnPdas(
    new PublicKey(messageTransmitterProgramId),
    new PublicKey(tokenMessengerMinterProgramId),
    new PublicKey(mintPubKey),
    destinationDomain
  );

  const signer = Keypair.fromSecretKey(
    Uint8Array.from([
      169, 109, 186, 109, 255, 73, 157, 223, 151, 232, 74, 44, 117, 113, 148,
      249, 58, 48, 50, 0, 125, 121, 132, 202, 243, 103, 40, 184, 33, 21, 161,
      228, 229, 87, 40, 141, 185, 153, 98, 182, 237, 50, 196, 204, 42, 224, 70,
      138, 142, 15, 190, 99, 244, 16, 63, 81, 195, 241, 100, 14, 45, 139, 214,
      136,
    ])
  );
  console.log("signer: ", signer.publicKey.toBase58());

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
  const signerATAPubKey = signerATA.address;

  const afATA = await getOrCreateAssociatedTokenAccount(
    provider.connection,
    signer,
    mintPubKey,
    gatewayAuthority,
    true,
    "confirmed",
    {
      commitment: "confirmed",
      skipPreflight: true,
    },
    TOKEN_PROGRAM_ID
  );
  const authorityATAPubKey = afATA.address;

  const [messageSentEventDataPubKey] =
    anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode("message_sent_event_data")],
      af_program.programId
    );

  console.log({
    assetForwarderAccount,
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
    eventAuthority,
    messageSentEventData: messageSentEventDataPubKey,

    ccctpPrgram: tokenMessengerMinterProgramId, // both are same from https://explorer.solana.com/tx/wavJpreF7nGUFrXUukdP3k2et9HRj65M7K6CLyJ4WxJPb7c9ozuhgZfabf5c1D3i8oEH69AZBueCSnUq9aStVqF?cluster=devnet
    messageTransmitterProgram: messageTransmitterProgramId,
    tokenMessengerMinterProgram: tokenMessengerMinterProgramId,
    associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
    tokenProgram: TOKEN_PROGRAM_ID,
    systemProgram: SystemProgram.programId,
  });

  const atx = await approveChecked(
    provider.connection,
    signer,
    mintPubKey,
    signerATAPubKey,
    gatewayAuthority,
    signer.publicKey,
    BigInt(src_amount.toString()),
    USDC_Decimals,
    [signer],
    { commitment: "confirmed" },
    TOKEN_PROGRAM_ID
  ).catch(console.log);
  console.log("Approved AF: ", atx);

  const tx = await af_program.methods
    .iDepositUsdc(partner_id, destinationDomain, mintRecipient, src_amount)
    .accounts({
      assetForwarderAccount,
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
      eventAuthority,
      messageSentEventData: messageSentEventDataPubKey,

      ccctpPrgram: tokenMessengerMinterProgramId, // both are same from https://explorer.solana.com/tx/wavJpreF7nGUFrXUukdP3k2et9HRj65M7K6CLyJ4WxJPb7c9ozuhgZfabf5c1D3i8oEH69AZBueCSnUq9aStVqF?cluster=devnet
      messageTransmitterProgram: messageTransmitterProgramId,
      tokenMessengerMinterProgram: tokenMessengerMinterProgramId,
      associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
      tokenProgram: TOKEN_PROGRAM_ID,
      program: tokenMessengerMinterProgramId,
      systemProgram: SystemProgram.programId,
    })
    .signers([signer])
    .rpc({
      commitment: "confirmed",
      skipPreflight: true,
    })
    .catch(console.log);
  console.log(tx);
})();
