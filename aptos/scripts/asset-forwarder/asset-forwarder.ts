import {
  i_deposit,
  i_deposit_info,
  i_receive,
  i_relay,
  initialize,
  publish_or_upgrade,
} from "./asset-forwarder.utils";
import { moveBuildScripts, parseCommandLineArgs } from "../utils/utils";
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
    // return;
    switch (type) {
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "publish_or_upgrade"  --package_name asset_forwarder --net testnet --router_protocol 0xeb5255c6f0b6f14341e810ca6b5b82ea61da6283e99ffeb07653faab227c00ea --gateway 0xc295de8a1652ed446a317829858f672948a193644cdf57ac5d507352d55702ab
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "publish_or_upgrade"  --package_name message_handler --net testnet --asset_forwarder 0xf11f67075a144b08017fc479ea1556cc8920286d3a897201551b939a64e8335c --router_protocol 0xeb5255c6f0b6f14341e810ca6b5b82ea61da6283e99ffeb07653faab227c00ea --gateway 0xc295de8a1652ed446a317829858f672948a193644cdf57ac5d507352d55702ab
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "publish_or_upgrade"  --package_name asset_forwarder --net testnet --upgrade true package_id 0x5b9435d992c47f18d2c59aeefa96f9ce672b0c6420152dee6161002f53a5d517 --router_protocol 0xeb5255c6f0b6f14341e810ca6b5b82ea61da6283e99ffeb07653faab227c00ea --gateway 0xc295de8a1652ed446a317829858f672948a193644cdf57ac5d507352d55702ab
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "publish_or_upgrade"  --package_name message_handler --net testnet --upgrade true package_id  --asset_forwarder 0x5b9435d992c47f18d2c59aeefa96f9ce672b0c6420152dee6161002f53a5d517 --router_protocol 0xeb5255c6f0b6f14341e810ca6b5b82ea61da6283e99ffeb07653faab227c00ea --gateway 0xc295de8a1652ed446a317829858f672948a193644cdf57ac5d507352d55702ab
      case "publish_or_upgrade": {
        await publish_or_upgrade(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "initialize" --net testnet --package_id 0xf11f67075a144b08017fc479ea1556cc8920286d3a897201551b939a64e8335c --package_name asset_forwarder --router_middleware_base router14hj2tavq8fpesdwxxcu44rty3hh90vhujrvcmstl4zr3txmfvw9s00ztvk
      case "initialize": {
        await initialize(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "i_deposit_info" --net testnet --package_id 0x68b8a0d95f59ca2631b59c2751331b196083bbab92f795301ab77a58c3029cc6
      case "i_deposit_info": {
        await i_deposit_info(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "i_deposit" --net testnet --package_id 0x68b8a0d95f59ca2631b59c2751331b196083bbab92f795301ab77a58c3029cc6
      case "i_deposit": {
        await i_deposit(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "i_deposit_messsage" --net testnet --package_id 0x68b8a0d95f59ca2631b59c2751331b196083bbab92f795301ab77a58c3029cc6
      case "i_deposit_messsage": {
        await i_deposit(client, keypair, true);
        break;
      }
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "i_relay" --net testnet --package_id 0x68b8a0d95f59ca2631b59c2751331b196083bbab92f795301ab77a58c3029cc6
      case "i_relay": {
        await i_relay(client, keypair);
        break;
      }
      //NOTE: ts-node ./scripts/asset-forwarder/asset-forwarder.ts --type "i_receive" --net testnet --package_id 0x68b8a0d95f59ca2631b59c2751331b196083bbab92f795301ab77a58c3029cc6 --tokens 0xa --amounts 100000000 --recipient 0x0c30fb66e6a67fef5bfc6518943ae5c985d9ccae3a619f764f5aa08280b1610a
      case "i_receive": {
        await i_receive(client, keypair);
        break;
      }
      default:
        console.log(`${type}: invalid type`);
    }
  } catch (e) {
    console.log(e);
  }
  process.exit(1);
}

ifn().catch(console.log);
