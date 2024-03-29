import * as anchor from "@coral-xyz/anchor";
import { PublicKey } from "@metaplex-foundation/js";
import {
  Connection,
  Signer,
  SystemProgram,
  Transaction,
  sendAndConfirmTransaction,
} from "@solana/web3.js";

export interface FindProgramAddressResponse {
  publicKey: anchor.web3.PublicKey;
  bump: number;
}

export const getDepositForBurnPdas = (
  messageTransmitterProgramId: PublicKey,
  tokenMessengerMinterProgramId: PublicKey,
  usdcAddress: PublicKey,
  destinationDomain: Number
) => {
  const messageTransmitterAccount = findProgramAddress(
    "message_transmitter",
    messageTransmitterProgramId
  );
  const tokenMessengerAccount = findProgramAddress(
    "token_messenger",
    tokenMessengerMinterProgramId
  );
  const tokenMinterAccount = findProgramAddress(
    "token_minter",
    tokenMessengerMinterProgramId
  );
  const localToken = findProgramAddress(
    "local_token",
    tokenMessengerMinterProgramId,
    [usdcAddress]
  );
  const remoteTokenMessengerKey = findProgramAddress(
    "remote_token_messenger",
    tokenMessengerMinterProgramId,
    [destinationDomain.toString()]
  );
  const authorityPda = findProgramAddress(
    "sender_authority",
    tokenMessengerMinterProgramId
  );

  return {
    messageTransmitterAccount,
    tokenMessengerAccount,
    tokenMinterAccount,
    localToken,
    remoteTokenMessengerKey,
    authorityPda,
  };
};

// Convenience wrapper for PublicKey.findProgramAddressSync
export const findProgramAddress = (
  label: string,
  programId: PublicKey,
  extraSeeds: (string | number[] | Buffer | PublicKey)[] = null
): FindProgramAddressResponse => {
  const seeds = [Buffer.from(anchor.utils.bytes.utf8.encode(label))];
  if (extraSeeds) {
    for (const extraSeed of extraSeeds) {
      if (typeof extraSeed === "string") {
        seeds.push(Buffer.from(anchor.utils.bytes.utf8.encode(extraSeed)));
      } else if (Array.isArray(extraSeed)) {
        seeds.push(Buffer.from(extraSeed as number[]));
      } else if (Buffer.isBuffer(extraSeed)) {
        seeds.push(extraSeed);
      } else {
        seeds.push(extraSeed.toBuffer());
      }
    }
  }
  const res = PublicKey.findProgramAddressSync(seeds, programId);
  return { publicKey: res[0], bump: res[1] };
};

export async function transferSOL(
  provider: anchor.Provider,
  signer: Signer,
  toPublicKey: PublicKey, // Public key of the recipient account
  amount: number // Amount of SOL to transfer (in lamports)
): Promise<string> {
  const transaction = new Transaction().add(
    // Add a system instruction to transfer SOL tokens
    SystemProgram.transfer({
      fromPubkey: signer.publicKey,
      toPubkey: toPublicKey,
      lamports: amount,
    })
  );
  // return await sendAndConfirmTransaction(
  //   provider.connection,
  //   transaction,
  //   [signer]
  // );

  return await provider.sendAndConfirm(transaction, [signer], {});
  // // Sign the transaction with the sender's private key
  // transaction.sign(signer);
  // // Send and confirm the transaction
  // await sendAndConfirmTransaction(provider.connection, transaction, [signer]);
}

/// Roles
export const ADMIN: string = "ADMIN";
export const PAUSER: string = "PAUSER";
export const RESOURCE_SETTER: string = "RESOURCE_SETTER";
export const MINTER: string = "MINTER";

export function parseCommandLineArgs(): any {
  const parsedArgs: any = {};

  const args: string[] = process.argv;
  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg.startsWith("--")) parsedArgs[arg.slice(2)] = args[i + 1];
  }
  return parsedArgs;
}

export const getAssetForwarderPda = (
  assetForwarderProgramId: PublicKey
): PublicKey => {
  const [assetForwarderPdaPubKey] =
    anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode("asset_forwarder")],
      assetForwarderProgramId
    );
  return assetForwarderPdaPubKey;
};
