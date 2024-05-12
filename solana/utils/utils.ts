import * as anchor from "@coral-xyz/anchor";
import { PublicKey } from "@metaplex-foundation/js";
import {
  Connection,
  Signer,
  SystemProgram,
  Transaction,
  sendAndConfirmTransaction,
} from "@solana/web3.js";
import fse from "fs-extra";
import fs from "fs";
import { ethers } from "ethers";

export type Environment = "alpha" | "testnet";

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
  return await sendAndConfirmTransaction(
    provider.connection,
    transaction,
    [signer],
    {
      "commitment": "confirmed",
    }
  );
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

export async function sleep(ms: number = 1000) {
  await new Promise((resolve, reject) => {
    setTimeout(() => {
      resolve(1);
    }, ms);
  });
}

export const AdminSeed = anchor.utils.bytes.utf8.encode("ADMIN");
export const ResourceSetterSeed = anchor.utils.bytes.utf8.encode("PAUSER");
export const PauserSeed = anchor.utils.bytes.utf8.encode("RESOURCE_SETTER");
export const AssetForwarderAccountSeed =
  anchor.utils.bytes.utf8.encode("asset_forwarder");
export const AuthoritySeed = anchor.utils.bytes.utf8.encode("authority");
export const EventAuthoritySeed =
  anchor.utils.bytes.utf8.encode("__event_authority");
export const AssetForwarderVaultSeed = anchor.utils.bytes.utf8.encode("vault");
export const MessageHandlerSeed =
  anchor.utils.bytes.utf8.encode("message_handler");

type PDA = {
  account: PublicKey;
  bump: number;
};

export type RoleAccountPdas = {
  resourceSetter: PDA;
  pauser: PDA;
  admin: PDA;
};

export type AssetForwarderPdas = {
  assetForwarderAccount: PDA;
  assetForwarderAuthority: PDA;
  eventAuthority: PDA;
  assetForwarderVaultAccount: PDA;
};

export type MessageHandlerPdas = {
  messageHandlerAccount: PDA;
  messageHandlerAuthority: PDA;
  eventAuthority: PDA;
};

export function getMessageHandlerPdas(
  program: anchor.Program
): MessageHandlerPdas {
  //@ts-ignore
  const pdas: MessageHandlerPdas = {};
  const messageHandlerAccount = anchor.web3.PublicKey.findProgramAddressSync(
    [MessageHandlerSeed],
    program.programId
  );
  const messageHandlerAuthority = anchor.web3.PublicKey.findProgramAddressSync(
    [AuthoritySeed],
    program.programId
  );
  const eventAuthority = anchor.web3.PublicKey.findProgramAddressSync(
    [EventAuthoritySeed],
    program.programId
  );
  return {
    messageHandlerAccount: {
      account: messageHandlerAccount[0],
      bump: messageHandlerAccount[1],
    },
    messageHandlerAuthority: {
      account: messageHandlerAuthority[0],
      bump: messageHandlerAuthority[1],
    },
    eventAuthority: {
      account: eventAuthority[0],
      bump: eventAuthority[1],
    },
  };
}

export function getAssetForwarderPdas(
  program: anchor.Program
): AssetForwarderPdas {
  //@ts-ignore
  const pdas: AssetForwarderPdas = {};
  const assetForwarderAccount = anchor.web3.PublicKey.findProgramAddressSync(
    [AssetForwarderAccountSeed],
    program.programId
  );
  const assetForwarderAuthority = anchor.web3.PublicKey.findProgramAddressSync(
    [AuthoritySeed],
    program.programId
  );
  const eventAuthority = anchor.web3.PublicKey.findProgramAddressSync(
    [EventAuthoritySeed],
    program.programId
  );
  const assetForwarderVaultAccount =
    anchor.web3.PublicKey.findProgramAddressSync(
      [AssetForwarderVaultSeed],
      program.programId
    );
  return {
    assetForwarderAccount: {
      account: assetForwarderAccount[0],
      bump: assetForwarderAccount[1],
    },
    assetForwarderAuthority: {
      account: assetForwarderAuthority[0],
      bump: assetForwarderAuthority[1],
    },
    eventAuthority: {
      account: eventAuthority[0],
      bump: eventAuthority[1],
    },
    assetForwarderVaultAccount: {
      account: assetForwarderVaultAccount[0],
      bump: assetForwarderVaultAccount[1],
    },
  };
}

export function getRoleAccountPdas(
  program: any,
  account: PublicKey
): RoleAccountPdas {
  const adminAccount = anchor.web3.PublicKey.findProgramAddressSync(
    [AdminSeed, account.toBuffer()],
    program.programId
  );
  const resourceSetterAccount = anchor.web3.PublicKey.findProgramAddressSync(
    [ResourceSetterSeed, account.toBuffer()],
    program.programId
  );
  const pauserAccount = anchor.web3.PublicKey.findProgramAddressSync(
    [ResourceSetterSeed, account.toBuffer()],
    program.programId
  );
  return {
    admin: {
      account: adminAccount[0],
      bump: adminAccount[1],
    },
    resourceSetter: {
      account: resourceSetterAccount[0],
      bump: resourceSetterAccount[1],
    },
    pauser: {
      account: pauserAccount[0],
      bump: pauserAccount[1],
    },
  };
}

export class DeploymentStore {
  storePath: string = `deployment/deployments.json`;

  constructor(storePath?: string) {
    if (storePath) this.storePath = storePath;
    (async () => {
      try {
        const fileExists = await fse.pathExists(this.storePath);
        if (!fileExists) {
          await fse.ensureDir("deployment");
          await fse.writeJSON(this.storePath, {}, { spaces: 2 });
        }
      } catch (error) {
        console.error("Error creating file:", error);
      }
    })();
  }

  async getStore() {
    return await fse.readJSON(this.storePath);
  }

  async pGetInfo(pkey: string) {
    const info = await this.getStore();
    return info[pkey] ? info[pkey] : {};
  }

  async psGetInfo(pkey: string, skey: string) {
    const pinfo = await this.pGetInfo(pkey);
    return pinfo[skey] ? pinfo[skey] : {};
  }

  async pskGetInfo(pkey: string, skey: string, tkey: string) {
    const psinfo = await this.psGetInfo(pkey, skey);
    return psinfo[tkey] ? psinfo[tkey] : {};
  }

  async store(
    pkey: string, //primary key
    skey: string, //secondary key
    kname: string, //key name
    proxyAddr: string,
    implementationAddr: string,
    data?: Object
  ) {
    let deploymentData = await JSON.parse(
      fs.readFileSync(this.storePath, "utf-8")
    );
    if (pkey && !deploymentData[pkey]) deploymentData[pkey] = {};
    if (skey && !deploymentData[pkey][skey]) deploymentData[pkey][skey] = {};

    if (pkey && skey && kname)
      deploymentData[pkey][skey][kname] = data
        ? data
        : {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };
    else if (pkey && skey)
      deploymentData[pkey][skey] = data
        ? data
        : {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };
    else if (pkey)
      deploymentData[pkey] = data
        ? data
        : {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };
    else
      deploymentData = data
        ? data
        : {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };

    fs.writeFileSync(this.storePath, JSON.stringify(deploymentData));
  }
}

export const IRIS_API_URL =
  process.env.IRIS_API_URL ?? "https://iris-api-sandbox.circle.com";
export const SOLANA_SRC_DOMAIN_ID = 5;

// Fetches attestation from attestation service given the txHash
export const getDepositForBurnMessageInfo = async (txHash: string) => {
  console.log("Fetching messages for tx...", txHash);
  let attestationResponse: any = {};
  while (
    attestationResponse.error ||
    !attestationResponse.messages ||
    attestationResponse.messages?.[0]?.attestation === "PENDING"
  ) {
    const response = await fetch(
      `${IRIS_API_URL}/messages/${SOLANA_SRC_DOMAIN_ID}/${txHash}`
    );
    attestationResponse = await response.json();
    // Wait 2 seconds to avoid getting rate limited
    if (
      attestationResponse.error ||
      !attestationResponse.messages ||
      attestationResponse.messages?.[0]?.attestation === "PENDING"
    ) {
      await new Promise((r) => setTimeout(r, 2000));
    }
  }
  return attestationResponse;
};

export function toLeBytes(
  from: number | anchor.BN | string,
  length: number
): Uint8Array {
  return ethers.getBytes(
    ethers.zeroPadBytes(
      Uint8Array.from(new anchor.BN(from).toArray().reverse()),
      length
    )
  );
}

export function getIRelayMsgHash(
  amount: number, // u64
  src_chain_id: Uint8Array,
  deposit_id: anchor.BN,
  dst_token: PublicKey,
  recipient: PublicKey,
  program_id: PublicKey,
  program_account: PublicKey
): any {
  const data = new Uint8Array(8 + src_chain_id.length + 16 + 4 * 32); // Allocate the correct size for the data
  data.set(toLeBytes(amount, 8), 0); // 8
  let offset = 8;
  data.set(src_chain_id, offset);
  offset += src_chain_id.length;
  data.set(toLeBytes(deposit_id, 8), offset); // 16
  offset += 16;
  data.set(dst_token.toBytes(), offset);
  offset += 32;
  data.set(recipient.toBytes(), offset);
  offset += 32;
  data.set(program_id.toBytes(), offset);
  offset += 32;
  data.set(program_account.toBytes(), offset);
  return ethers.getBytes(ethers.keccak256(data));
}

export function getIRelayMessageMsgHash(
  amount: number, // u64
  src_chain_id: Uint8Array,
  deposit_id: anchor.BN,
  dst_token: PublicKey,
  handler_program: PublicKey,
  handler_account: PublicKey,
  recipient: PublicKey,
  remaining_accounts: PublicKey[],
  program_id: PublicKey,
  program_account: PublicKey,
  packet: any
): any {
  const before = ethers.getBytes(
    getIRelayMessageMsgHashBeforeAttestingPacket(
      amount,
      src_chain_id,
      deposit_id,
      dst_token,
      handler_program,
      handler_account,
      recipient,
      remaining_accounts,
      program_id,
      program_account
    )
  );
  const after = ethers.getBytes(getMsgHashAfterAttestingPacket(before, packet));
  return ethers.getBytes(after);
}

function getIRelayMessageMsgHashBeforeAttestingPacket(
  amount: number, // u64
  src_chain_id: Uint8Array,
  deposit_id: anchor.BN,
  dst_token: PublicKey,
  handler_program: PublicKey,
  handler_account: PublicKey,
  recipient: PublicKey,
  remaining_accounts: PublicKey[],
  program_id: PublicKey,
  program_account: PublicKey
): any {
  const data = new Uint8Array(
    8 +
      src_chain_id.length +
      16 +
      4 * 32 +
      remaining_accounts.length * 32 +
      32 +
      32
  ); // Allocate the correct size for the data
  data.set(toLeBytes(amount, 8), 0); // 8
  let offset = 8;
  data.set(src_chain_id, offset);
  offset += src_chain_id.length;
  data.set(toLeBytes(deposit_id, 8), offset); // 16
  offset += 16;
  data.set(dst_token.toBytes(), offset);
  offset += 32;
  data.set(handler_program.toBytes(), offset);
  offset += 32;
  data.set(handler_account.toBytes(), offset);
  offset += 32;
  data.set(recipient.toBytes(), offset);
  offset += 32;
  // add remaining account
  let len = remaining_accounts.length * 32;
  let remaining_account = [];
  for (let idx = 0; idx < remaining_accounts.length; idx++) {
    remaining_account = [
      ...remaining_account,
      ...remaining_accounts[idx].toBytes(),
    ];
  }
  data.set(remaining_account, offset);
  offset += len;
  data.set(program_id.toBytes(), offset);
  offset += 32;
  data.set(program_account.toBytes(), offset);
  return ethers.keccak256(data);
}

function getMsgHashAfterAttestingPacket(msg_hash: any, packet: any): any {
  const CHUNK_LIMIT = 800;
  let result = msg_hash;
  let times =
    Math.floor(packet.length / CHUNK_LIMIT) +
    (packet.length % CHUNK_LIMIT == 0 ? 0 : 1);
  let copied_till = 0;
  for (let idx = 0; idx < times; idx++) {
    let to = CHUNK_LIMIT + copied_till;
    if (to >= packet.length) to = packet.length;
    const chunkSize = to - copied_till;
    const data = new Uint8Array(32 + chunkSize); // Allocate the correct size for the data
    data.set(result, 0);
    data.set(packet.slice(copied_till, to), 32);
    result = ethers.keccak256(data);
  }
  return result;
}

type TokenType = {
  isNative: boolean;
  amount: number;
  decimals?: number;
};

export function getIReceivePayload(tokens: TokenType[]): Uint8Array {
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
