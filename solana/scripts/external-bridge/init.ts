import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { ExternalBridge } from "../../target/types/external_bridge";
import { ethers } from "ethers";
import {
  Keypair,
  PublicKey,
  sendAndConfirmTransaction,
  SystemProgram,
  Transaction,
} from "@solana/web3.js";
import { parseCommandLineArgs } from "../../utils/utils";
import { getClustorConfig } from "../../utils/network.config";
import { getExternalBridgePda } from "./utils";
import * as fse from "fs-extra";
require("dotenv").config();

// export ANCHOR_WALLET="/Users/priyanshu/.config/solana/id.json"
// ts-node ./scripts/external-bridge/init.ts --program_id 2AYHJNvc6gwpwJt4i3YQ6gEBrmvJuazCg3L2ZYo2B6Az --network "solana-devnet" --args "4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU,CCTPiPYPc6AsJuwueEnWgSgucamXDZwBd53dQ11YiKX3,AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N"
(async () => {
  let privateKey = process.env.PRIVATE_KEY;
  let { network, args, program_id, keypair, url } = parseCommandLineArgs();
  if (keypair)
    privateKey = ethers.hexlify(Uint8Array.from(await fse.readJson(keypair)));
  if (!privateKey) throw new Error("provide PRIVATE_KEY in .env");
  const signer = privateKey.startsWith("[")
    ? Keypair.fromSecretKey(
        Uint8Array.from(JSON.parse(privateKey.replace(/\s+/g, "")))
      )
    : Keypair.fromSecretKey(
        ethers.getBytes(
          privateKey.startsWith("0x") ? privateKey : `0x${privateKey}`
        )
      );

  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(url ? url : clustorConfig.url);
  anchor.setProvider(provider);

  const cargs = args.split(",");
  if (cargs.length != 3) throw new Error("wrong args passed");

  const externalBridgeProgram: Program<ExternalBridge> = new Program(
    anchor.workspace.ExternalBridge.idl,
    new PublicKey(program_id),
    provider
  );
  const ix = await externalBridgeProgram.methods
    .initialize(
      new PublicKey(cargs[0]),
      new PublicKey(cargs[1]),
      new PublicKey(cargs[2])
    )
    .accounts({
      externalBridge: getExternalBridgePda(externalBridgeProgram.programId),
      signer: signer.publicKey,
      systemProgram: SystemProgram.programId,
    })
    .instruction();
  const sig = await sendAndConfirmTransaction(
    provider.connection,
    new Transaction().add(ix),
    [signer],
    { "commitment": "confirmed" }
  );
  console.log(
    "Program With Id: ",
    externalBridgeProgram.programId.toString(),
    ", Initiated With Sig: ",
    sig
  );
})();
