import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { ExternalBridge } from "../../target/types/external_bridge";
import { ethers } from "ethers";
import { Keypair, PublicKey, SystemProgram } from "@solana/web3.js";
import { parseCommandLineArgs } from "../../utils/utils";
import { getClustorConfig } from "../../utils/network.config";
import { getExternalBridgePda } from "./utils";
require("dotenv").config();

// export ANCHOR_WALLET="/Users/priyanshu/.config/solana/id.json"
// ts-node ./scripts/external-bridge/init.ts --program_id 2AYHJNvc6gwpwJt4i3YQ6gEBrmvJuazCg3L2ZYo2B6Az --network "solana-devnet" --args "4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU,CCTPiPYPc6AsJuwueEnWgSgucamXDZwBd53dQ11YiKX3,AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N"
(async () => {
  const privateKey = process.env.PRIVATE_KEY;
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
  let { network, args, program_id } = parseCommandLineArgs();
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(clustorConfig.url);
  anchor.setProvider(provider);

  const cargs = args.split(",");
  if (cargs.length != 3) throw new Error("wrong args passed");

  const externalBridgeProgram: Program<ExternalBridge> = new Program(
    anchor.workspace.ExternalBridge.idl,
    new PublicKey(program_id),
    provider
  );

  let sig = await externalBridgeProgram.methods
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
    .signers([signer])
    .rpc({
      commitment: "confirmed",
    });
  console.log(
    "Program With Id: ",
    externalBridgeProgram.programId,
    ", Initiated With Sig: ",
    sig
  );
})();
