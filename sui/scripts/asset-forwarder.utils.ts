const ethers = require("ethers");
const { Ed25519Keypair } = require("@mysten/sui.js/keypairs/ed25519");
import { SuiClient } from "@mysten/sui.js/client";
import afArgs from "./config/asset-forwarder.json";
import { parseCommandLineArgs, signAndSendTx } from "./utils";
const { BCS, getSuiMoveConfig } = require("@mysten/bcs");
import { TransactionBlock } from "@mysten/sui.js/transactions";

export async function i_deposit(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {
  let {
    af_module_address,
    af_object_id,
    mh_module_address,
    mh_object_id,
    coin_type,
  } = parseCommandLineArgs();

  const args = afArgs["i_deposit"];

  coin_type = coin_type ? coin_type : args.coin_type;
  const coins = await client.getCoins({
    coinType: coin_type,
    owner: signer.getPublicKey().toSuiAddress(),
  });
  const txb = new TransactionBlock();
  txb.moveCall({
    target: `${
      mh_module_address ? mh_module_address : gatewayArgs.mh_module_address
    }::message_handler::i_deposit`,
    arguments: [
      txb.object(mh_object_id ? mh_object_id : gatewayArgs.mh_object_id),
      txb.object(af_object_id ? af_object_id : gatewayArgs.af_object_id),

      // new
      txb.pure(bcs.ser("vector<vector<u8>>", nvalidators).toBytes()),
      txb.pure(bcs.ser("vector<u64>", npowers).toBytes()),
      txb.pure.u256(nvalsetNonce),
      //current valset nonce
      txb.pure(bcs.ser("vector<vector<u8>>", cvalidators).toBytes()),
      txb.pure(bcs.ser("vector<u64>", cpowers).toBytes()),
      txb.pure.u256(cvalsetNonce),
      //sigs
      txb.pure(
        bcs
          .ser(
            "vector<vector<u8>>",
            args.sigs.map((sig: string) =>
              Array.from(
                ethers.getBytes(sig.startsWith("0x") ? sig : `0x${sig}`)
              )
            )
          )
          .toBytes()
      ),
    ],
  });
  const result = await signAndSendTx(client, txb, signer);
  console.log("UpdateValset Completed With Digest: ", result.digest);
  console.log("UpdateValsetEvent: ", result.events[0].parsedJson);
}

export async function i_deposit_message(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {}

export async function i_relay(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {}

export async function i_relay_message(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {}

// UTILS
