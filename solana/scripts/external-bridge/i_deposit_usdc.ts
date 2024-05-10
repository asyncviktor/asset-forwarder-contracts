import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { ethers } from "ethers";
import { Keypair, SystemProgram, PublicKey } from "@solana/web3.js";
import {
  getOrCreateAssociatedTokenAccount,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  approveChecked,
  TOKEN_PROGRAM_ID,
} from "@solana/spl-token";
import { BorshCoder, EventParser } from "@coral-xyz/anchor";
import { BN } from "bn.js";
import {
  getAssetForwarderPda,
  getDepositForBurnPdas,
  parseCommandLineArgs,
} from "../../utils/utils";
import { getClustorConfig } from "../../utils/network.config";
import { getDepositForBurnMessageInfo } from "../../utils/utils";
import { MessageTransmitter } from "../../target/types/message_transmitter";
import { getExternalBridgePda } from "./utils";
import { ExternalBridge } from "../../target/types/external_bridge";

require("dotenv").config();

// ts-node ./scripts/external-bridge/i_deposit_usdc.ts --network devnet
(async () => {
  const privateKey = process.env.PRIVATE_KEY;
  if (!privateKey) throw new Error("provide PRIVATE_KEY in .env");
  const signer = process.env.PRIVATE_KEY.startsWith("[")
    ? Keypair.fromSecretKey(
        Uint8Array.from(JSON.parse(privateKey.replace(/\s+/g, "")))
      )
    : Keypair.fromSecretKey(
        ethers.getBytes(
          privateKey.startsWith("0x") ? privateKey : `0x${privateKey}`
        )
      );
  let { network } = parseCommandLineArgs();
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(clustorConfig.url);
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
  const dstChainIdBytes = Array.from(
    ethers.getBytes(
      "0x3433313133000000000000000000000000000000000000000000000000000000"
    )
  );
  const dstDomainId = 1; // corresponding to dst chain id bytes
  const USDC_Decimals = 6;
  const external_bridge_program = anchor.workspace
    .ExternalBridge as Program<ExternalBridge>;
  const eventAuthority = new PublicKey(
    "CNfZLeeL4RUxwfPnjA3tLiQt4y43jp4V7bMpga673jf9"
  );
  const externalBridgeAccount = getExternalBridgePda(
    external_bridge_program.programId
  );
  const messageTransmitterProgramId = new PublicKey(
    "CCTPmbSD7gX1bxKPAmg77w8oFzNFpaQiQUWD43TKaecd"
  );
  const tokenMessengerMinterProgramId = new PublicKey(
    "CCTPiPYPc6AsJuwueEnWgSgucamXDZwBd53dQ11YiKX3"
  );
  const [gatewayAuthority] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode("authority")],
    external_bridge_program.programId
  );
  const [dstDetails] = anchor.web3.PublicKey.findProgramAddressSync(
    [Uint8Array.from(dstChainIdBytes)],
    external_bridge_program.programId
  );

  const mintPubKey = new PublicKey(
    "4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU"
  );
  const pdas = getDepositForBurnPdas(
    new PublicKey(messageTransmitterProgramId),
    new PublicKey(tokenMessengerMinterProgramId),
    new PublicKey(mintPubKey),
    dstDomainId
  );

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
  const messageSentEventAccountKeypair = Keypair.generate();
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

  const sig = await external_bridge_program.methods
    .iDepositUsdc(
      partner_id,
      new PublicKey(dstChainIdBytes),
      mintRecipient,
      src_amount
    )
    .accounts({
      externalBridgeAccount: externalBridgeAccount,
      dstDetails,
      depositor: signer.publicKey,
      from: signerATAPubKey,
      to: gatewayAuthority,
      toAta: authorityATAPubKey,
      mint: mintPubKey,

      cctpLocalToken: pdas.localToken.publicKey,
      cctpMessageTransmitter: pdas.messageTransmitterAccount.publicKey,
      cctpTokenMessenger: pdas.tokenMessengerAccount.publicKey,
      cctpRemoteTokenMessenger: pdas.remoteTokenMessengerKey.publicKey,
      cctpTokenMinter: pdas.tokenMinterAccount.publicKey,
      cctpSenderAuthorityPda: pdas.authorityPda.publicKey,

      // // taken from here https://explorer.solana.com/tx/wavJpreF7nGUFrXUukdP3k2et9HRj65M7K6CLyJ4WxJPb7c9ozuhgZfabf5c1D3i8oEH69AZBueCSnUq9aStVqF?cluster=devnet
      cctpEventAuthority: eventAuthority,
      cctpMessageSentEventData: messageSentEventAccountKeypair.publicKey,

      ccctpPrgram: tokenMessengerMinterProgramId, // both are same from https://explorer.solana.com/tx/wavJpreF7nGUFrXUukdP3k2et9HRj65M7K6CLyJ4WxJPb7c9ozuhgZfabf5c1D3i8oEH69AZBueCSnUq9aStVqF?cluster=devnet
      cctpMessageTransmitterProgram: messageTransmitterProgramId,
      cctpTokenMessengerMinterProgram: tokenMessengerMinterProgramId,
      associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
      tokenProgram: TOKEN_PROGRAM_ID,
      cctpProgram: tokenMessengerMinterProgramId,
      systemProgram: SystemProgram.programId,
    })
    .signers([signer, messageSentEventAccountKeypair])
    .rpc({
      commitment: "confirmed",
      skipPreflight: true,
    });
  console.log("iDepositUSDC: ", sig);
  const txReceipt = await provider.connection.getTransaction(sig, {
    commitment: "confirmed",
  });
  const eventParser = new EventParser(
    external_bridge_program.programId,
    new BorshCoder(external_bridge_program.idl)
  );
  const [usdcEvent] = eventParser.parseLogs(txReceipt.meta.logMessages);
  console.log(usdcEvent);

  // Fetch message and attestation
  const response = await getDepositForBurnMessageInfo(sig);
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
  const messageTransmitterProgram = anchor.workspace
    .MessageTransmitter as anchor.Program<MessageTransmitter>;
  const reclaimEventAccountTx = await messageTransmitterProgram.methods
    .reclaimEventAccount({
      attestation: Buffer.from(attestationHex.replace("0x", ""), "hex"),
    })
    .accounts({
      payee: signer.publicKey,
      messageTransmitter: pdas.messageTransmitterAccount.publicKey,
      messageSentEventData: messageSentEventAccountKeypair.publicKey,
    })
    .signers([signer])
    .rpc();
  console.log("\n\nreclaimEventAccount txHash: ", reclaimEventAccountTx);
  console.log(
    "Event account has been reclaimed and SOL paid for rent returned to payee."
  );
})();
