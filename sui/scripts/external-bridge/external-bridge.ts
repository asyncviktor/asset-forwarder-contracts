import dotenv from "dotenv";
const { Ed25519Keypair } = require("@mysten/sui/keypairs/ed25519");
import { getFullnodeUrl, SuiClient } from "@mysten/sui/client";
require("dotenv").config();
import { ethers } from "ethers";
import {
  grant_role,
  i_deposit_usdc,
  pause_or_unpause,
  receive_message,
  renounce_role,
  rescue_fee,
  set_dest_details,
  unset_dest_details,
} from "./external-bridge.utils";
import { bech32PrivateKeyToHex, parseCommandLineArgs } from "../utils";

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
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "set_dest_details" --net testnet --package_id 0x3f32891764cab2c5d040ba52e0a1b2641ef1dce18469b4d38a0e9cc3ffe400cd --state_id 0x602ae20c1d7ae6679f09487b1b825742a43f94349264c1c975c4abfcfa22d7d6 --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000 --domain_id 1 --base_fee 0 --ata_creation_fee 0
      case "set_dest_details":
        await set_dest_details(client, keypair);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "unset_dest_details" --net testnet --package_id 0x3f32891764cab2c5d040ba52e0a1b2641ef1dce18469b4d38a0e9cc3ffe400cd --state_id 0x602ae20c1d7ae6679f09487b1b825742a43f94349264c1c975c4abfcfa22d7d6 --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000
      case "unset_dest_details":
        await unset_dest_details(client, keypair);
        break;
      //NOTE[DIRECT]: ts-node ./scripts/external-bridge/external-bridge.ts --type "i_deposit_usdc" --net testnet --amount 12 --direct true --recipient 0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "i_deposit_usdc" --net testnet --package_id 0x3f32891764cab2c5d040ba52e0a1b2641ef1dce18469b4d38a0e9cc3ffe400cd --state_id 0x602ae20c1d7ae6679f09487b1b825742a43f94349264c1c975c4abfcfa22d7d6 --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000 --recipient 0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639 --amount 1
      case "i_deposit_usdc":
        await i_deposit_usdc(client, keypair, net);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "receive_message" --net testnet --src_domain 1 --tx_hash 0x807050b63a50f50b4e6280601b99bac74f43aa9f1e0dce33126ab043ecbbebdd
      case "receive_message":
        await receive_message(client, keypair, net);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "rescue_fee" --net testnet --package_id 0x3f32891764cab2c5d040ba52e0a1b2641ef1dce18469b4d38a0e9cc3ffe400cd --state_id 0x602ae20c1d7ae6679f09487b1b825742a43f94349264c1c975c4abfcfa22d7d6 --amount --recipient
      case "rescue_fee":
        await rescue_fee(client, keypair);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "pause_or_unpause" --net testnet --package_id 0x3f32891764cab2c5d040ba52e0a1b2641ef1dce18469b4d38a0e9cc3ffe400cd --state_id 0x602ae20c1d7ae6679f09487b1b825742a43f94349264c1c975c4abfcfa22d7d6 --pause true
      case "pause_or_unpause":
        await pause_or_unpause(client, keypair);
        break;
      //NOTE: 0 - Admin , 1 - ResourceSetterCap, 2 - PauseCap
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "grant_role" --net testnet --package_id 0x3f32891764cab2c5d040ba52e0a1b2641ef1dce18469b4d38a0e9cc3ffe400cd --role_type 2 --grant_to 0x3d76bb7b372f6a42102f4c71de89ab2ae96f4933b9a8cfd31325cae70d53cbd4
      case "grant_role":
        await grant_role(client, keypair);
        break;
      //NOTE: 0 - Admin , 1 - ResourceSetterCap, 2 - PauseCap
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "renounce_role" --net testnet --package_id 0x3f32891764cab2c5d040ba52e0a1b2641ef1dce18469b4d38a0e9cc3ffe400cd --role_type 2
      case "renounce_role":
        await renounce_role(client, keypair);
        break;
      default:
        console.log(`${type}: invalid type`);
    }
  } catch (e) {
    console.log(e);
  }
  process.exit(1);
}

ifn().catch(console.log);
