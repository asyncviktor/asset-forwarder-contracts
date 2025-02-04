import {
  set_dest_details,
  unset_dest_details,
  publish_or_upgrade,
  pause_or_unpause,
  i_deposit_usdc,
  receive_message,
  rescue_fee,
} from "./external-bridge.utils";
import { parseCommandLineArgs } from "../utils/utils";
import {
  Account,
  Aptos,
  AptosConfig,
  Ed25519PrivateKey,
} from "@aptos-labs/ts-sdk";
require("dotenv").config();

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

    const client = new Aptos(new AptosConfig({ network: net }));
    const keypair = Account.fromPrivateKey({
      privateKey: new Ed25519PrivateKey(private_key),
    });

    //  0xc8d81185173a25ccb47aff5bab9eb3e2f5236fe971210a2b5c7bf4e02c9180a4

    switch (type) {
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "publish_or_upgrade" --net testnet
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "publish_or_upgrade" --net testnet --upgrade true --package_id 0xa355ad64162189e0c90351117c9496f050489dcbb22698455be5d5171d519952
      case "publish_or_upgrade": {
        await publish_or_upgrade(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "set_dest_details" --net testnet --package_id 0xa355ad64162189e0c90351117c9496f050489dcbb22698455be5d5171d519952 --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000 --domain_id 1 --base_fee 100 --ata_creation_fee 0
      case "set_dest_details": {
        await set_dest_details(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "unset_dest_details" --net testnet --package_id 0xa355ad64162189e0c90351117c9496f050489dcbb22698455be5d5171d519952 --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000
      case "unset_dest_details": {
        await unset_dest_details(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "pause_or_unpause" --net testnet --package_id 0xa355ad64162189e0c90351117c9496f050489dcbb22698455be5d5171d519952 --pause true
      case "pause_or_unpause": {
        await pause_or_unpause(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "i_deposit_usdc" --net testnet --package_id 0xa355ad64162189e0c90351117c9496f050489dcbb22698455be5d5171d519952 --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000 --recipient 0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639 --amount 1 --tx_type 0 --partner_id 999
      case "i_deposit_usdc": {
        await i_deposit_usdc(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "receive_message" --net testnet --src_domain 1 --tx_hash 0x0205222fb0560e2d2081bdae0a1b616f7ee2947d2b50c32247e2fbfab06ba760
      case "receive_message": {
        await receive_message(client, keypair, net);
        break;
      }
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "rescue_fee" --net testnet --package_id 0xa355ad64162189e0c90351117c9496f050489dcbb22698455be5d5171d519952 --amount 1 --recipient
      case "rescue_fee":
        await rescue_fee(client, keypair);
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
