/* eslint-disable @typescript-eslint/no-unsafe-assignment */
/* eslint-disable @typescript-eslint/no-unsafe-member-access */
/* eslint-disable @typescript-eslint/no-unsafe-return */

import os from "os";
import fs from "mz/fs";
import path from "path";
import yaml from "yaml";
import {
  Connection,
  Keypair,
  sendAndConfirmTransaction,
  SystemProgram,
  Transaction,
} from "@solana/web3.js";
import { assert } from "chai";
import * as anchor from "@coral-xyz/anchor";
import {
  createAssociatedTokenAccountInstruction,
  createSyncNativeInstruction,
  getAccount,
  getAssociatedTokenAddressSync,
  NATIVE_MINT,
  TOKEN_PROGRAM_ID,
} from "@solana/spl-token";

/**
 * @private
 */
async function getConfig(): Promise<any> {
  // Path to Solana CLI config file
  const CONFIG_FILE_PATH = path.resolve(
    os.homedir(),
    ".config",
    "solana",
    "cli",
    "config.yml"
  );
  const configYml = await fs.readFile(CONFIG_FILE_PATH, { encoding: "utf8" });
  return yaml.parse(configYml);
}

/**
 * Load and parse the Solana CLI config file to determine which RPC url to use
 */
export async function getRpcUrl(): Promise<string> {
  try {
    const config = await getConfig();
    if (!config.json_rpc_url) throw new Error("Missing RPC URL");
    return config.json_rpc_url;
  } catch (err) {
    console.warn(
      "Failed to read RPC url from CLI config file, falling back to localhost"
    );
    return "http://127.0.0.1:8899";
  }
}

/**
 * Load and parse the Solana CLI config file to determine which payer to use
 */
export async function getPayer(): Promise<Keypair> {
  try {
    const config = await getConfig();
    if (!config.keypair_path) throw new Error("Missing keypair path");
    return await createKeypairFromFile(config.keypair_path);
  } catch (err) {
    console.warn(
      "Failed to create keypair from CLI config file, falling back to new random keypair"
    );
    return Keypair.generate();
  }
}

/**
 * Create a Keypair from a secret key stored in file as bytes' array
 */
export async function createKeypairFromFile(
  filePath: string
): Promise<Keypair> {
  const secretKeyString = await fs.readFile(filePath, { encoding: "utf8" });
  const secretKey = Uint8Array.from(JSON.parse(secretKeyString));
  return Keypair.fromSecretKey(secretKey);
}

export async function expectErrorCode(fn: any, code: any) {
  try {
    await fn;
  } catch (err) {
    // console.log(err);
    assert(
      err.error.errorCode.code == code,
      `${err.error.errorCode.code} != ${code}`
    );
  }
}

/// Roles
export const ADMIN: string = "ADMIN";
export const PAUSER: string = "PAUSER";
export const RESOURCE_SETTER: string = "RESOURCE_SETTER";
export const MINTER: string = "MINTER";
export const ACCCOUNT_MANAGER: string = "ACCOUNT_MANAGER";

/////////////
export async function readEvents(
  connection: Connection,
  txSignature: string,
  programs
) {
  const config = { commitment: "confirmed" } as const;
  const txResult = await connection.getTransaction(txSignature, config);
  let eventAuthorities = new Map();
  for (const program of programs) {
    eventAuthorities.set(
      program.programId.toString(),
      anchor.web3.PublicKey.findProgramAddressSync(
        [anchor.utils.bytes.utf8.encode("__event_authority")],
        program.programId
      )[0]
    );
  }
  let events = [];
  for (const ixBlock of txResult.meta.innerInstructions) {
    for (const ix of ixBlock.instructions) {
      for (const program of programs) {
        const programStr = program.programId.toString();
        if (
          ix.accounts.length === 1 &&
          txResult.transaction.message.accountKeys[
            ix.programIdIndex
          ].toString() === programStr &&
          txResult.transaction.message.accountKeys[
            ix.accounts[0]
          ].toString() === eventAuthorities.get(programStr).toString()
        ) {
          const ixData = anchor.utils.bytes.bs58.decode(ix.data);
          const eventData = anchor.utils.bytes.base64.encode(ixData.slice(8));
          const event = program.coder.events.decode(eventData);
          events.push({
            program: program.programId,
            data: event.data,
            name: event.name,
          });
        }
      }
    }
  }
  return events;
}

export function getEvent(
  events: any[],
  program: anchor.web3.PublicKey,
  eventName: string
) {
  for (const event of events) {
    if (
      event.name === eventName &&
      program.toString() === event.program.toString()
    ) {
      return event.data;
    }
  }
  throw new Error("Event " + eventName + " not found");
}

export async function wrapSol(
  provider: anchor.Provider,
  signer: Keypair,
  amount: anchor.BN
) {
  const ata = getAssociatedTokenAddressSync(NATIVE_MINT, signer.publicKey);
  const ixs = [];
  try {
    await getAccount(provider.connection, ata, "confirmed");
  } catch (err) {
    ixs.push(
      createAssociatedTokenAccountInstruction(
        signer.publicKey,
        ata,
        signer.publicKey,
        NATIVE_MINT
      )
    );
  }
  await sendAndConfirmTransaction(
    provider.connection,
    new Transaction().add(
      ...[
        ...ixs,
        SystemProgram.transfer({
          fromPubkey: signer.publicKey,
          toPubkey: ata,
          lamports: amount.toNumber(),
        }),
        createSyncNativeInstruction(ata, TOKEN_PROGRAM_ID),
      ]
    ),
    [signer],
    {
      commitment: "confirmed",
    }
  ).catch(console.log);
}
