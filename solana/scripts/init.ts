require("dotenv").config();
import { ethers } from "ethers";
import {
  DeploymentStore,
  Environment,
  parseCommandLineArgs,
} from "../utils/utils";
import { Client } from "../utils/client";
import { Keypair, PublicKey } from "@solana/web3.js";
import * as anchor from "@coral-xyz/anchor";
import { getClustorConfig } from "../utils/network.config";

// ts-node ./scripts/init --network solana-devnet --env alpha --type token --args "USDT,USDT,6,usdt.io"
// ts-node ./scripts/init --network solana-devnet --env alpha --type "lp-token" --args "USDT,USDT,6,usdt.io"
// ts-node ./scripts/init --network solana-devnet --env alpha --type "asset-forwarder" --program_id 3VGd2bi7Z5tT8aCbEmFoaTV9FQt71fiUXvwVsN4PbBXr  --args "solana-devnet,router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt,6nvgt32bQLaKmQV5b8CiqA8r53wQVnomdjCNVn7MW42M"
// ts-node ./scripts/init --network solana-devnet --env alpha --type "message-handler" --program_id 54VywinfTJGUKvGr2ejt8w8VSQNrLjELVUbT1Ryf2HFJ

// ts-node ./scripts/init --network solana-devnet --env alpha --type "asset-forwarder" --program_id 76jog9u7JDioEThuwbRubro5hkWerr7ccxwJpSzjSbFL  --args "solana-devnet,router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt,3yhVL36aFcssZsbKCMMU6i8vFkkUu1gV3JVZHng4krLu"
(async () => {
  let { private_key, network, type, env } = parseCommandLineArgs();
  if (!type)
    throw new Error(
      "Please provide type --type ...type, can be `dapp, route_token, gateway`"
    );

  private_key = private_key ? private_key : process.env.PRIVATE_KEY;
  if (!private_key) throw new Error("provide private key");
  if (!env) env = "alpha";

  const store = new DeploymentStore();
  if (!network) throw new Error("network undefined, pass as --net");
  if (!env) env = "solana-testnet";
  if (!type)
    throw new Error(
      "Please provide type --type ...type, can be `irelay, ireceive, isend`"
    );
  const privateKey = process.env.PRIVATE_KEY;
  if (!privateKey) throw new Error("provide PRIVATE_KEY in .env");
  const deployer = privateKey.startsWith("[")
    ? Keypair.fromSecretKey(
        Uint8Array.from(JSON.parse(privateKey.replace(/\s+/g, "")))
      )
    : Keypair.fromSecretKey(
        ethers.getBytes(
          privateKey.startsWith("0x") ? privateKey : `0x${privateKey}`
        )
      );
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(clustorConfig.url);
  const client = new Client(provider, deployer);

  switch (type) {
    case "asset-forwarder":
      await deployAssetForwarder(client, env, store);
      break;
    case "message-handler":
      await deployMessageHandler(client, env, store);
      break;
    case "lp-token":
      await deployLpToken(client, env, store);
      break;
    case "token":
      await deployToken(client, env, store);
      break;
    default:
      throw new Error(
        "Invalid Type, provide --type ...type, can be `asset-forwarder, message-handler, lp-token, token`"
      );
  }
})();

async function deployToken(
  client: Client,
  env: Environment,
  store: DeploymentStore
) {
  const { network, args } = parseCommandLineArgs();
  const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];
  if (cargs.length < 3)
    throw new Error(
      `Pass contract args as --args "symbol,name,decimal,uri, where uri is option"`
    );
  console.log("Initializing Token, Pls Wait!!");
  const { mintKeyPair, signature } = await client.initNonMintableToken(
    cargs[0],
    cargs[1],
    cargs[2],
    new anchor.BN("1000000000"),
    client.deployer.publicKey,
    cargs.length >= 4 ? cargs[3] : ""
  );
  console.log(`[Token Initialized] Signature: ${signature}`);
  let tokens = await store.pskGetInfo(env, network, "token");
  tokens = !Object.keys(tokens).length || !Array.isArray(tokens) ? [] : tokens;
  tokens = [
    ...tokens,
    {
      "mint_to": client.deployer.publicKey.toString(),
      "signature": signature,
      "mint_pub_key": mintKeyPair.publicKey.toString(),
      "min_secret_key": Array.from(mintKeyPair.secretKey),
      "symbol": cargs[0],
      "name": cargs[1],
      "decimal": cargs[2],
      "uri": cargs.length >= 4 ? cargs[3] : "",
    },
  ];
  await store.store(env, network, "token", "", "", tokens);
}

async function deployLpToken(
  client: Client,
  env: Environment,
  store: DeploymentStore
) {
  const { network, args } = parseCommandLineArgs();
  const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];
  if (cargs.length != 3)
    throw new Error(`Pass contract args as --args "name,symbol,decimal"`);
  console.log("Publishing LpToken, Pls Wait!!");
  const { mintKeyPair, signature } = await client.initMintableToken(
    cargs[0],
    cargs[1],
    cargs[2],
    cargs.length >= 4 ? cargs[3] : ""
  );
  console.log(`[Lp Token Initialized] Signature: ${signature}`);
  let lpTokens = await store.pskGetInfo(env, network, "lp_token");
  lpTokens =
    !Object.keys(lpTokens).length || !Array.isArray(lpTokens) ? [] : lpTokens;
  lpTokens = [
    ...lpTokens,
    {
      "signature": signature,
      "mint_pub_key": mintKeyPair.publicKey.toString(),
      "min_secret_key": Array.from(mintKeyPair.secretKey),
      "symbol": cargs[0],
      "name": cargs[1],
      "decimal": cargs[2],
      "uri": length >= 4 ? cargs[3] : "",
    },
  ];
  await store.store(env, network, "lp_token", "", "", lpTokens);
}

async function deployMessageHandler(
  client: Client,
  env: Environment,
  store: DeploymentStore
) {
  const { network, program_id } = parseCommandLineArgs();
  client = client.connect({
    messageHandlerProgramId: program_id,
  });
  console.log("Initializing Message Handler, Pls Wait!!");
  const signature = await client.initMessageHandler();
  console.log(`[Message Handler Initialized] Signature: ${signature}`);
  await store.store(env, network, "message_handler", "", "", {
    "signature": signature,
    "program_id": client.messageHandlerInstance.programId.toString(),
  });
}

async function deployAssetForwarder(
  client: Client,
  env: Environment,
  store: DeploymentStore
) {
  let { args, network, program_id } = parseCommandLineArgs();
  client = client.connect({
    assetForwarderProgramId: program_id,
  });
  const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];
  if (cargs.length != 3)
    throw new Error(
      `Pass contract args as --args "chain_id, router_middleware_base, gateway"`
    );
  console.log("Initializing Asset Forwarder, Please Wait!!");
  const signature = await client.initAssetForwarder(
    cargs[0],
    cargs[1],
    new PublicKey(cargs[2])
  );
  console.log(`[Asset Forwarder Initialized] Signature: ${signature} `);
  const txReciept = await client.getTranactionReceipt(signature);
  await store.store(env, network, "asset_forwarder", "", "", {
    "program_id": program_id,
    "signature": signature,
    "slot": txReciept.slot,
  });
  // sig = await grantRole(signer, provider, signer.publicKey, RESOURCE_SETTER);
  // console.log("RESOURCE_SETTER role granted to signer with sig: ", sig);
  // sig = await grantRole(signer, provider, signer.publicKey, PAUSER);
  // console.log("PAUSER role granted to signer with sig: ", sig);
}
