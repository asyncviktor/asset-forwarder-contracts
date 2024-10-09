import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { ethers } from "ethers";
import {
  Keypair,
  SystemProgram,
  PublicKey,
  sendAndConfirmTransaction,
  Transaction,
  TransactionInstruction,
} from "@solana/web3.js";
import {
  getOrCreateAssociatedTokenAccount,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  TOKEN_PROGRAM_ID,
  transfer,
  getAssociatedTokenAddressSync,
} from "@solana/spl-token";
import { BorshCoder, EventParser } from "@coral-xyz/anchor";
import { BN } from "bn.js";
import {
  getDepositForBurnPdas,
  getSigner,
  parseCommandLineArgs,
  toLeBytes,
} from "../../utils/utils";
import { getClustorConfig } from "../../utils/network.config";
import { getDepositForBurnMessageInfo } from "../../utils/utils";
import { getExternalBridgePda } from "./utils";
import { IDL } from "../../target/types/external_bridge";
import { getEvent, readEvents } from "../../tests/test-utils/utils";
import { discriminator } from "@coral-xyz/anchor/dist/cjs/coder/borsh/discriminator";

require("dotenv").config();

// ts-node ./scripts/external-bridge/i_deposit_usdc.ts --network "solana" --program_id 8e3K8Bn44gvGVGakA9pHWFpaQqvAh3EsXykZqXY3zLTT --dst_domain 7 --dst_chain_id_bytes --mint_recipient 0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639 --src_amount 100
(async () => {
  const signer = await getSigner();
  let {
    network,
    url,
    dst_domain,
    program_id,
    dst_chain_id_bytes,
    mint_recipient,
    src_amount,
  } = parseCommandLineArgs();
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(url ? url : clustorConfig.url);
  anchor.setProvider(provider);

  const partner_id = new anchor.BN(1);
  const mintRecipient = new PublicKey(
    Array.from(ethers.getBytes(ethers.zeroPadValue(mint_recipient, 32)))
  );

  const srcAmount = new BN(src_amount);
  const dstChainIdBytes = Array.from(ethers.getBytes(dst_chain_id_bytes));
  const externalBridgeProgram = new Program(
    IDL,
    new PublicKey(program_id),
    provider
  );

  const eventAuthority = new PublicKey(
    "CNfZLeeL4RUxwfPnjA3tLiQt4y43jp4V7bMpga673jf9"
  );
  const externalBridgeAccount = getExternalBridgePda(
    externalBridgeProgram.programId
  );
  const messageTransmitterProgramId = new PublicKey(
    "CCTPmbSD7gX1bxKPAmg77w8oFzNFpaQiQUWD43TKaecd"
  );
  const tokenMessengerMinterProgramId = new PublicKey(
    "CCTPiPYPc6AsJuwueEnWgSgucamXDZwBd53dQ11YiKX3"
  );
  const [dstDetails] = anchor.web3.PublicKey.findProgramAddressSync(
    [Uint8Array.from(dstChainIdBytes)],
    externalBridgeProgram.programId
  );

  const mintPubKey = new PublicKey(
    network == "solana-devnet"
      ? "4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU"
      : network == "solana-testnet"
      ? ""
      : "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"
  );
  const pdas = getDepositForBurnPdas(
    new PublicKey(messageTransmitterProgramId),
    new PublicKey(tokenMessengerMinterProgramId),
    new PublicKey(mintPubKey),
    Number(dst_domain)
  );

  const signerATAPubKey = getAssociatedTokenAddressSync(
    mintPubKey,
    signer.publicKey,
    false,
    TOKEN_PROGRAM_ID
  );
  const messageSentEventAccountKeypair = Keypair.generate();

  const ix = await externalBridgeProgram.methods
    .iDepositUsdc(
      partner_id,
      new PublicKey(dstChainIdBytes),
      mintRecipient,
      srcAmount
    )
    .accounts({
      externalBridgeAccount: externalBridgeAccount,
      dstDetails,
      depositor: signer.publicKey,
      depositorAta: signerATAPubKey,

      mint: mintPubKey,
      cctpMessageSentEventData: messageSentEventAccountKeypair.publicKey,

      cctpLocalToken: pdas.localToken.publicKey,
      cctpMessageTransmitter: pdas.messageTransmitterAccount.publicKey,
      cctpTokenMessenger: pdas.tokenMessengerAccount.publicKey,
      cctpRemoteTokenMessenger: pdas.remoteTokenMessengerKey.publicKey,
      cctpTokenMinter: pdas.tokenMinterAccount.publicKey,
      cctpSenderAuthorityPda: pdas.authorityPda.publicKey,
      // // taken from here https://explorer.solana.com/tx/wavJpreF7nGUFrXUukdP3k2et9HRj65M7K6CLyJ4WxJPb7c9ozuhgZfabf5c1D3i8oEH69AZBueCSnUq9aStVqF?cluster=devnet
      cctpEventAuthority: eventAuthority,
      cctpMessageTransmitterProgram: messageTransmitterProgramId,
      cctpTokenMessengerMinterProgram: tokenMessengerMinterProgramId,

      cctpProgram: tokenMessengerMinterProgramId,
      tokenProgram: TOKEN_PROGRAM_ID,
      associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
      systemProgram: SystemProgram.programId,
    })
    .instruction();

  const sig = await sendAndConfirmTransaction(
    provider.connection,
    new Transaction().add(ix),
    [signer, messageSentEventAccountKeypair],
    {
      "commitment": "confirmed",
    }
  );
  console.log("iDepositUSDC: ", sig);
  // const txReceipt = await provider.connection.getTransaction(sig, {
  //   commitment: "confirmed",
  // });
  // const eventParser = new EventParser(
  //   external_bridge_program.programId,
  //   new BorshCoder(external_bridge_program.idl)
  // );
  const events = await readEvents(provider.connection, sig, [
    externalBridgeProgram,
  ]);
  const usdcEvent = getEvent(
    events,
    externalBridgeProgram.programId,
    "FundsDepositedUSDC"
  );
  console.log("FundsDepositedUSDC: ", usdcEvent);

  // Fetch message and attestation
  const response = await getDepositForBurnMessageInfo(sig, network);
  console.log("depositForBurn message information:", response.messages[0]);
  console.log(
    "message and attestation can be used to receive the message on destination chain with domain",
    dstChainIdBytes
  );
  const { attestation: attestationHex } = response.messages[0];
  console.log("AttestationHex: ", attestationHex);

  // Now, you can call receiveMessage on an EVM chain, see public quickstart for more information:
  // https://developers.circle.com/stablecoin/docs/cctp-usdc-transfer-quickstart

  // Example of reclaiming the rent from the MessageSent event account:
  const attestationBytes = ethers.getBytes(attestationHex);
  const data = new Uint8Array(8 + 4 + attestationBytes.length);
  // descriminator
  data.set(Uint8Array.from(discriminator("global:reclaim_event_account")), 0);
  data.set(toLeBytes(attestationBytes.length, 4), 8);
  data.set(attestationBytes, 12);

  const reclaimEventAccountIx = new TransactionInstruction({
    programId: messageTransmitterProgramId,
    keys: [
      // payee
      {
        pubkey: signer.publicKey,
        isSigner: true,
        isWritable: true,
      },
      // message_transmitter
      {
        pubkey: pdas.messageTransmitterAccount.publicKey,
        isSigner: false,
        isWritable: true,
      },
      // message_sent_event_data
      {
        pubkey: messageSentEventAccountKeypair.publicKey,
        isSigner: false,
        isWritable: true,
      },
    ],
    data: Buffer.from(data),
  });
  const reclaimEventAccountTx = await sendAndConfirmTransaction(
    provider.connection,
    new Transaction().add(reclaimEventAccountIx),
    [signer],
    { "commitment": "confirmed" }
  );
  console.log("\n\nreclaimEventAccount txHash: ", reclaimEventAccountTx);
  console.log(
    "Event account has been reclaimed and SOL paid for rent returned to payee."
  );
})();
