import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { ethers } from "ethers";
import {
  Keypair,
  SystemProgram,
  PublicKey,
  sendAndConfirmTransaction,
  Transaction,
} from "@solana/web3.js";
import {
  ASSOCIATED_TOKEN_PROGRAM_ID,
  TOKEN_PROGRAM_ID,
  getAssociatedTokenAddressSync,
  createAssociatedTokenAccountInstruction,
} from "@solana/spl-token";
import { getReceiveMessagePdas, parseCommandLineArgs } from "../../utils/utils";
import { getClustorConfig } from "../../utils/network.config";
import { MessageTransmitter } from "../../target/types/message_transmitter";
import { decodeEventNonceFromMessage } from "./utils";
import { ExternalBridge } from "../../target/types/external_bridge";
import { getEvent, readEvents } from "../../tests/test-utils/utils";

require("dotenv").config();

// ts-node ./scripts/external-bridge/receive_message.ts --network "solana-devnet"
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

  const external_bridge_program = anchor.workspace
    .ExternalBridge as Program<ExternalBridge>;
  const messageTransmitterProgram = anchor.workspace
    .MessageTransmitter as Program<MessageTransmitter>;

  const messageTransmitterProgramId = new PublicKey(
    "CCTPmbSD7gX1bxKPAmg77w8oFzNFpaQiQUWD43TKaecd"
  );
  const tokenMessengerMinterProgramId = new PublicKey(
    "CCTPiPYPc6AsJuwueEnWgSgucamXDZwBd53dQ11YiKX3"
  );

  const mintPubKey = new PublicKey(
    "4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU"
  );
  const srcUsdcToken = "0x5425890298aed601595a70ab815c96711a31bc65";
  // one tx when creation not required: 4WexyVCmEV9fktEYRJPJBTkboyppDTDCRjxrMTwXCxJjwh3Gt6T2hzpr29PHdK5BWrwurkZBeVr5DUdJ9H47eAb3
  // when required:
  const messageHex =
    "0x000000000000000100000005000000000004ab73000000000000000000000000eb08f243e5d3fcff26a9e38ae5520a669f4019d0a65fc943419a5ad590042fd67c9791fd015acf53a54cc823edb8ff81b9ed722e0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000005425890298aed601595a70ab815c96711a31bc65e6b2e58e96c32b57568085dbbaf3271c6083517c460ec9fd7726f07e02870e260000000000000000000000000000000000000000000000000000000000000001000000000000000000000000ca141dce189fafc75e456b25b61f89bbe1206599";
  const messageHash = Buffer.from(ethers.getBytes(messageHex));
  const attestation = Buffer.from(
    ethers.getBytes(
      "0x4db4fdc552a7559c15bec2d217cbe88583d52b54b757d7eb97b4fd5472163dce238f6eae32ca43ca7586f5dc7316fea06703970bde1e2002e03bc76104a390fe1b8314c9abd87912c07fcfca8b86b7182b4d2458a396bae9992dd5583a92398c1b56fb00dc184423611bfca13ab0a6e579546d5147d297ac6134b9d7d41db2d51d1c"
    )
  );
  let recipientTokenAccountExist = true;
  const nonce = decodeEventNonceFromMessage(messageHex);
  const srcDomain = "1";
  const pdas = await getReceiveMessagePdas(
    new PublicKey(messageTransmitterProgramId),
    new PublicKey(tokenMessengerMinterProgramId),
    mintPubKey,
    srcUsdcToken,
    srcDomain
  );

  const usedNonces = await messageTransmitterProgram.methods
    .getNoncePda({
      nonce: new anchor.BN(nonce),
      sourceDomain: Number(srcDomain),
    })
    .accounts({
      messageTransmitter: pdas.messageTransmitterAccount.publicKey,
    })
    .view();

  //   const dstRecipient = new anchor.web3.PublicKey(
  //     "AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N"
  //   );
  const dstRecipient = new anchor.web3.PublicKey(
    "ooxDcn297iePuL5pHEaw8Mu35jABhLUF9i6jgHXkpL4" // AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N
  );

  const dstRecipientTokenAddress = getAssociatedTokenAddressSync(
    mintPubKey,
    dstRecipient,
    false,
    TOKEN_PROGRAM_ID
  );

  // accountMetas list to pass to remainingAccounts
  const accountMetas: any[] = [];
  accountMetas.push({
    isSigner: false,
    isWritable: false,
    pubkey: pdas.tokenMessengerAccount.publicKey,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: false,
    pubkey: pdas.remoteTokenMessengerKey.publicKey,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: true,
    pubkey: pdas.tokenMinterAccount.publicKey,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: true,
    pubkey: pdas.localToken.publicKey,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: false,
    pubkey: pdas.tokenPair.publicKey,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: true,
    pubkey: dstRecipientTokenAddress,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: true,
    pubkey: pdas.custodyTokenAccount.publicKey,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: false,
    pubkey: TOKEN_PROGRAM_ID,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: false,
    pubkey: pdas.tokenMessengerEventAuthority.publicKey,
  });
  accountMetas.push({
    isSigner: false,
    isWritable: false,
    pubkey: tokenMessengerMinterProgramId,
  });
  const instructions: anchor.web3.TransactionInstruction[] = [];

  if (
    !(await provider.connection.getAccountInfo(
      dstRecipientTokenAddress,
      "confirmed"
    ))
  )
    instructions.push(
      createAssociatedTokenAccountInstruction(
        signer.publicKey,
        dstRecipientTokenAddress,
        dstRecipient,
        mintPubKey,
        TOKEN_PROGRAM_ID,
        ASSOCIATED_TOKEN_PROGRAM_ID
      )
    );
  instructions.push(
    await messageTransmitterProgram.methods
      .receiveMessage({
        message: messageHash,
        attestation,
      })
      .accounts({
        payer: signer.publicKey,
        caller: signer.publicKey,
        authorityPda: pdas.authorityPda,
        messageTransmitter: pdas.messageTransmitterAccount.publicKey,
        usedNonces: usedNonces,
        receiver: tokenMessengerMinterProgramId,
        systemProgram: SystemProgram.programId,
      })
      .signers([signer])
      .remainingAccounts(accountMetas)
      .instruction()
  );
  const sig = await sendAndConfirmTransaction(
    provider.connection,
    new Transaction().add(...instructions),
    [signer],
    { "commitment": "confirmed" }
  );

  console.log("FundsReceivedUSDC: ", sig);
  const events = await readEvents(provider.connection, sig, [
    messageTransmitterProgram,
  ]);
  const messageReceivedEvent = getEvent(
    events,
    messageTransmitterProgram.programId,
    "MessageReceived"
  );
  console.log("MessageReceived: ", messageReceivedEvent);
})();
