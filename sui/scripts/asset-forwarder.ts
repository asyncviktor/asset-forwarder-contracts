import dotenv from "dotenv";
import { bech32PrivateKeyToHex, parseCommandLineArgs } from "./utils";
import {
  grant_role,
  i_deposit,
  i_deposit_info,
  i_deposit_message,
  i_receive,
  i_relay,
  i_relay_message,
  pause_or_unpause,
  renounce_role,
  rescue,
  withdraw_funds,
} from "./asset-forwarder.utils";
const { Ed25519Keypair } = require("@mysten/sui/keypairs/ed25519");
import { getFullnodeUrl, SuiClient } from "@mysten/sui/client";
require("dotenv").config();
import { ethers } from "ethers";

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

    if (private_key.startsWith("suiprivkey"))
      private_key = bech32PrivateKeyToHex(private_key);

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
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "rescue" --net testnet
      case "rescue":
        await rescue(keypair, client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "i_receive" --net testnet
      case "i_receive":
        await i_receive(keypair, client);
        break;
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "pause_or_unpause" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --state_id 0x13234060f77f247856a2a06d12a3ccccea40b972e1b4edc8e3e114a45168fad3 --pause true
      case "pause_or_unpause":
        await pause_or_unpause(client, keypair);
        break;
      //NOTE: 0 - Admin , 1 - ResourceSetterCap, 2 - PauseCap
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "grant_role" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --role_type 2 --grant_to 0x3d76bb7b372f6a42102f4c71de89ab2ae96f4933b9a8cfd31325cae70d53cbd4
      case "grant_role":
        await grant_role(client, keypair);
        break;
      //NOTE: 0 - Admin , 1 - ResourceSetterCap, 2 - PauseCap
      //NOTE: ts-node ./scripts/asset-forwarder.ts --type "renounce_role" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --role_type 2
      case "renounce_role":
        await renounce_role(client, keypair);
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
