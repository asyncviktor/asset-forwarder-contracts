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
  rescue_fee,
  revoke_role,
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
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "set_dest_details" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --state_id 0x13234060f77f247856a2a06d12a3ccccea40b972e1b4edc8e3e114a45168fad3 --resource_setter_cap 0x1f8ae7d384a32a29ac4ab70f89d3784da2a715aefd6a62da6d763c3253bfcc9d --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000 --domain_id 1 --base_fee 0 --ata_creation_fee 0
      case "set_dest_details":
        await set_dest_details(client, keypair);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "unset_dest_details" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --state_id 0x13234060f77f247856a2a06d12a3ccccea40b972e1b4edc8e3e114a45168fad3 --resource_setter_cap 0x1f8ae7d384a32a29ac4ab70f89d3784da2a715aefd6a62da6d763c3253bfcc9d --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000
      case "unset_dest_details":
        await unset_dest_details(client, keypair);
        break;
      //NOTE[DIRECT]: ts-node ./scripts/external-bridge/external-bridge.ts --type "i_deposit_usdc" --net testnet --amount 12 --direct true --recipient 0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "i_deposit_usdc" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --state_id 0x13234060f77f247856a2a06d12a3ccccea40b972e1b4edc8e3e114a45168fad3 --dest_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000 --recipient 0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639 --amount 1
      case "i_deposit_usdc":
        await i_deposit_usdc(client, keypair, net);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "receive_message" --net testnet --src_domain 1 --tx_hash 0x807050b63a50f50b4e6280601b99bac74f43aa9f1e0dce33126ab043ecbbebdd
      case "receive_message":
        await receive_message(client, keypair, net);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "rescue_fee" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --state_id 0x13234060f77f247856a2a06d12a3ccccea40b972e1b4edc8e3e114a45168fad3 --admin_cap 0x9b42a19258066ccd19c68a9657b99d4187dfed081c788d240bd2a46d7f100d11 --amount --recipient
      case "rescue_fee":
        await rescue_fee(client, keypair);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "pause_or_unpause" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --state_id 0x13234060f77f247856a2a06d12a3ccccea40b972e1b4edc8e3e114a45168fad3 --pauser_cap 0xccc85ac036d18f0c01197de06c39843bb37b753cb5fe4066182d75688e766960 --pause true
      case "pause_or_unpause":
        await pause_or_unpause(client, keypair);
        break;
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "pause_or_unpause" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --state_id 0x13234060f77f247856a2a06d12a3ccccea40b972e1b4edc8e3e114a45168fad3 --pauser_cap 0xccc85ac036d18f0c01197de06c39843bb37b753cb5fe4066182d75688e766960 --pause true
      case "pause_or_unpause":
        await pause_or_unpause(client, keypair);
        break;
      //NOTE: 0 - Admin , 1 - ResourceSetterCap, 2 - PauseCap
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "grant_role" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --admin_cap 0x9b42a19258066ccd19c68a9657b99d4187dfed081c788d240bd2a46d7f100d11 --role_type 2 --grant_to 0x3d76bb7b372f6a42102f4c71de89ab2ae96f4933b9a8cfd31325cae70d53cbd4
      case "grant_role":
        await grant_role(client, keypair);
        break;
      //NOTE: 0 - Admin , 1 - ResourceSetterCap, 2 - PauseCap
      //NOTE: ts-node ./scripts/external-bridge/external-bridge.ts --type "revoke_role" --net testnet --package_id 0xa6425d7720662b9ecc475d6ea87aa6bee72d595e5d954a98017a8f47dfbd5e28 --admin_cap 0x9b42a19258066ccd19c68a9657b99d4187dfed081c788d240bd2a46d7f100d11 --role_type 2 --revoke_from 0x3d76bb7b372f6a42102f4c71de89ab2ae96f4933b9a8cfd31325cae70d53cbd4
      case "revoke_role":
        await revoke_role(client, keypair);
        break;
    }
  } catch (e) {
    console.log(e);
  }
  process.exit(1);
}

ifn().catch(console.log);
