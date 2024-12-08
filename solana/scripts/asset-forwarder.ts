import dotenv from "dotenv";
import {
  grantRole,
  i_deposit,
  i_deposit_info,
  i_deposit_message,
  i_relay,
  i_relay_message,
  pauseOrUnpause,
  rescue,
  revokeRole,
} from "./asset-forwarder.utils";
import * as anchor from "@coral-xyz/anchor";
require("dotenv").config();
import { ethers } from "ethers";
import { parseCommandLineArgs } from "../utils/utils";
import { Keypair } from "@solana/web3.js";
import { getClustorConfig } from "../utils/network.config";
import { Client } from "../utils/client";

dotenv.config();

export async function ifn() {
  try {
    let { net, env, type, private_key } = parseCommandLineArgs();
    if (!net) throw new Error("network undefined, pass as --net");
    if (!type)
      throw new Error(
        "Please provide type --type ...type, can be `irelay, ireceive, isend`"
      );
    if (!private_key) {
      private_key = process.env.PRIVATE_KEY;
      if (!private_key) throw new Error("provide private key");
    }
    const deployer = private_key.startsWith("[")
      ? Keypair.fromSecretKey(
          Uint8Array.from(JSON.parse(private_key.replace(/\s+/g, "")))
        )
      : Keypair.fromSecretKey(
          ethers.getBytes(
            private_key.startsWith("0x") ? private_key : `0x${private_key}`
          )
        );
    console.log(ethers.hexlify(deployer.secretKey));

    return;
    const clustorConfig = getClustorConfig(net);
    const provider = anchor.AnchorProvider.local(clustorConfig.url);
    const client = new Client(provider, deployer);

    switch (type) {
      // 11111111111111111111111111111111 - 28kM9abGaQtkJqrT8EGEArc3DVzooFMTsEBTAJjmHTxU
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_deposit" --net solana-devnet
      case "i_deposit":
        await i_deposit(client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_deposit_message" --net solana-devnet
      case "i_deposit_message":
        await i_deposit_message(client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_relay" --net solana-devnet
      case "i_relay":
        await i_relay(client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_relay_message" --net solana-devnet
      case "i_relay_message":
        await i_relay_message(client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_deposit_info" --net solana-devnet
      case "i_deposit_info":
        await i_deposit_info(client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "grant_role" --net solana-devnet --role "ACCOUNT_MANAGER" --admin true --grantee_pub_key AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "grant_role" --net solana-devnet --role "ACCOUNT_MANAGER" --admin false --grantee_pub_key AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N
      case "grant_role":
        await grantRole(client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "revoke_role" --net solana-devnet --role "ACCOUNT_MANAGER" --admin true --grantee_pub_key AcSZ7ECK7yQk9TedzsjkT8dzhyuxi7TzXNhwuGADD9N
      case "revoke_role":
        await revokeRole(client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "rescue" --net solana-devnet
      case "rescue":
        await rescue(client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "pause_or_unpause" --net solana-devnet --pause true
      case "pause_or_unpause":
        await pauseOrUnpause(client);
        break;
    }
    process.exit(1);
  } catch (e) {
    console.log(e);
  }
}

ifn().catch(console.log);
