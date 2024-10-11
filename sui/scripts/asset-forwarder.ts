import dotenv from "dotenv";
import { parseCommandLineArgs } from "./utils";
import {
  i_deposit,
  i_deposit_info,
  i_deposit_message,
  i_receive,
  i_relay,
  i_relay_message,
  rescue,
  withdraw_funds,
} from "./asset-forwarder.utils";
const { Ed25519Keypair } = require("@mysten/sui.js/keypairs/ed25519");
import { getFullnodeUrl, SuiClient } from "@mysten/sui.js/client";
// import { Keypair, Signer } from "@mysten/sui.js/dist/cjs/cryptography";
import {
  TransactionBlock,
  TransactionObjectArgument,
} from "@mysten/sui.js/transactions";
require("dotenv").config();
import { ethers } from "ethers";
const { BCS, getSuiMoveConfig } = require("@mysten/bcs");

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

    const rpcUrl = getFullnodeUrl(net);
    // create a client connected to devnet
    const client = new SuiClient({ url: rpcUrl });

    const keypair = Ed25519Keypair.fromSecretKey(
      Uint8Array.from(
        ethers.getBytes(
          private_key.startsWith("0x") ? private_key : `0x${private_key}`
        )
      )
    );

    switch (type) {
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_deposit" --net testnet
      case "i_deposit":
        await i_deposit(keypair, client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_deposit_message" --net testnet
      case "i_deposit_message":
        await i_deposit_message(keypair, client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_relay" --net testnet
      case "i_relay":
        await i_relay(keypair, client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_relay_message" --net testnet
      case "i_relay_message":
        await i_relay_message(keypair, client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_deposit_info" --net testnet
      case "i_deposit_info":
        await i_deposit_info(keypair, client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "withdraw_funds" --net testnet --coin_types "0xaac436889102934ce0f8b6477d2c9f3dfec295824fbf0a9a344a5e50f6eb2061::usdt::USDT" --amounts "10"
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "withdraw_funds" --net testnet
      case "withdraw_funds":
        await withdraw_funds(keypair, client);
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "rescue" --net testnet
      case "rescue":
        await rescue(keypair, client);
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_receive" --net testnet
      case "i_receive":
        await i_receive(keypair, client);
        break;
    }
  } catch (e) {
    console.log(e);
  }
  process.exit(1);
}

ifn().catch(console.log);

async function sleep(ms = 5000): Promise<any> {
  new Promise((resolve, reject) => {
    setTimeout(() => {
      resolve(true);
    }, ms);
  });
}
