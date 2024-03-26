import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { Keypair, PublicKey, SystemProgram } from "@solana/web3.js";
import { ADMIN, RESOURCE_SETTER, PAUSER } from "../utils/utils";
import { parseCommandLineArgs } from "../utils/utils";
import { ethers } from "ethers";
import { getClustorConfig } from "../utils/network.config";
import { grantRole, revokeRole } from "./utils";
require("dotenv").config();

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

  // ts-node ./scripts/access-control.ts --network devnet --role "RESOURCE_SETTER" --grant_to "GSFSsnAbkMs2B7i99BPeF9uP81QNb24Bk4wdxYexEPtB" --type "grant-role"
  let { network, role, grant_to, type } = parseCommandLineArgs();
  if (role != RESOURCE_SETTER && role != ADMIN && role != PAUSER)
    throw new Error("Invalid Role!!");
  if (!grant_to) throw new Error("grant_to undefined!!");
  if (!type) type = "grant-role";

  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(clustorConfig.url);
  anchor.setProvider(provider);

  let sig: string;
  switch (type) {
    case "grant-role":
      sig = await grantRole(signer, provider, grant_to, role);
      console.log("grantRole: ", sig);
    case "revoke-role":
      sig = await revokeRole(signer, provider, grant_to, role);
      console.log("grantRole: ", sig);
    default:
      throw new Error("Invalid Type!!");
  }
})();
