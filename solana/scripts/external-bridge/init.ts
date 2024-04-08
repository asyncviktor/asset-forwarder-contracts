import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { ExternalBridge } from "../../target/types/external_bridge";
import { ethers } from "ethers";
import { Keypair, PublicKey } from "@solana/web3.js";
import {
  ADMIN,
  PAUSER,
  RESOURCE_SETTER,
  parseCommandLineArgs,
} from "../../utils/utils";
import { getClustorConfig } from "../../utils/network.config";
import { grantRole } from "./access-control/utils";
import { getExternalBridgePda } from "./utils";
require("dotenv").config();

// export ANCHOR_WALLET="/Users/priyanshu/.config/solana/id.json"
// ts-node ./scripts/external-bridge/init.ts --network "devnet" --args "4zMMC9srt5Ri5X14GAgXhaHii3GnPAEERYPJgZJDncDU,CCTPiPYPc6AsJuwueEnWgSgucamXDZwBd53dQ11YiKX3"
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
  let { network, args } = parseCommandLineArgs();
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(clustorConfig.url);
  anchor.setProvider(provider);

  const cargs = args.split(",");
  if (cargs.length != 2) throw new Error("wrong args passed");

  const external_bridge_program = anchor.workspace
    .ExternalBridge as Program<ExternalBridge>;
  const [contractAuthority] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode("authority")],
    external_bridge_program.programId
  );
  const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
    external_bridge_program.programId
  );

  let sig = await external_bridge_program.methods
    .initialize(new PublicKey(cargs[0]), new PublicKey(cargs[1]))
    .accounts({
      externalBridge: getExternalBridgePda(external_bridge_program.programId),
      signer: signer.publicKey,
      authority: contractAuthority,
      adminPdaAccount: adminPdaPubKey,
    })
    .signers([signer])
    .rpc({
      commitment: "confirmed",
    });
  console.log(
    "Program With Id: ",
    external_bridge_program.programId,
    ", Initiated With Sig: ",
    sig
  );
  sig = await grantRole(signer, provider, signer.publicKey, RESOURCE_SETTER);
  console.log("RESOURCE_SETTER role granted to signer with sig: ", sig);

  sig = await grantRole(signer, provider, signer.publicKey, PAUSER);
  console.log("PAUSER role granted to signer with sig: ", sig);
})();
