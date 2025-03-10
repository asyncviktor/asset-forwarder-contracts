import { getFullnodeUrl, SuiClient } from "@mysten/sui/client";
// import { Keypair, Signer } from "@mysten/sui/dist/cjs/cryptography";
const { Ed25519Keypair } = require("@mysten/sui/keypairs/ed25519");
import { Transaction } from "@mysten/sui/transactions";
require("dotenv").config();
import { ethers } from "ethers";
import {
  parseCommandLineArgs,
  publishPackage,
  updateMoveToml,
  DeploymentStore,
  signAndSendTx,
  findObjectId,
  Environment,
  sleep,
  getBoolean,
  bech32PrivateKeyToHex,
} from "./utils";

// ts-node ./scripts/publish --network testnet --env alpha --type token
// ts-node ./scripts/publish --network testnet --env alpha --type external_bridge
// ts-node ./scripts/publish --network testnet --env alpha --type "lp-token"
// ts-node ./scripts/publish --network testnet --env alpha --type "asset-forwarder" --args "sui-testnet,router1rhccjrqwa7zjehdnny5p6jnuxl4tz7cha72k2wdemj58wsj0kxxqh0v5j3"
// ts-node ./scripts/publish --network testnet --env alpha --type "message-handler"
(async () => {
  let { private_key, network, type, env } = parseCommandLineArgs();

  if (!type)
    throw new Error(
      "Please provide type --type ...type, can be `dapp, route_token, gateway`"
    );

  // env: stands for router chain net
  // network stands for sui

  private_key = private_key ? private_key : process.env.PRIVATE_KEY;
  if (!private_key) throw new Error("provide private key");
  if (!env) env = "alpha";

  if (private_key.startsWith("suiprivkey"))
    private_key = bech32PrivateKeyToHex(private_key);

  const rpcUrl = getFullnodeUrl(network);
  // create a client connected to devnet
  const client = new SuiClient({ url: rpcUrl });
  const keypair = Ed25519Keypair.fromSecretKey(
    Uint8Array.from(
      ethers.getBytes(
        private_key.startsWith("0x") ? private_key : `0x${private_key}`
      )
    )
  );
  const store = new DeploymentStore();

  switch (type) {
    case "asset-forwarder":
      await deployAssetForwarder(client, env, keypair, store);
      break;
    case "message-handler":
      await deployMessageHandler(client, env, keypair, store);
      break;
    case "lp-token":
      await deployLpToken(client, env, keypair, store);
      break;
    case "token":
      await deployToken(client, env, keypair, store);
      break;
    case "external_bridge":
      await deployExternalBridge(client, env, keypair, store);
      break;
    default:
      throw new Error(
        "Invalid Type, provide --type ...type, can be `asset-forwarder, message-handler, lp-token, token`"
      );
  }
})();

async function deployToken(
  client: SuiClient,
  env: Environment,
  deployer: typeof Ed25519Keypair,
  store: DeploymentStore
) {
  const { network } = parseCommandLineArgs();
  console.log("Publishing Token, Pls Wait!!");
  const { packageId, publishTxn } = await publishPackage(
    `${__dirname}/../contracts/token`,
    client,
    deployer
  );
  console.log(
    `Token Published] Digest Id: ${publishTxn.digest}, Package Id: ${packageId}`
  );
  const cointType = `${packageId}::usdt::USDT`;
  const upgradeCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    "0x2::package::UpgradeCap"
  );
  const treasuryCap = findObjectId(
    publishTxn.objectChanges,
    "created",
    `0x2::coin::TreasuryCap<${cointType}>`
  );
  const coinMetadata = findObjectId(
    publishTxn.objectChanges,
    "created",
    `0x2::coin::CoinMetadata<${cointType}>`
  );
  let tokens = await store.pskGetInfo(env, network, "token");
  tokens = !Object.keys(tokens).length || !Array.isArray(tokens) ? [] : tokens;
  tokens = [
    ...tokens,
    {
      "package_id": packageId,
      "treasury_cap": treasuryCap,
      "coin_metadata": coinMetadata,
      "upgrade_cap_id": upgradeCapId,
      "coin_type": cointType,
    },
  ];
  await store.store(env, network, "token", "", "", tokens);
}

async function deployLpToken(
  client: SuiClient,
  env: Environment,
  deployer: typeof Ed25519Keypair,
  store: DeploymentStore
) {
  const { network } = parseCommandLineArgs();
  console.log("Publishing LpToken, Pls Wait!!");
  const { packageId, publishTxn } = await publishPackage(
    `${__dirname}/../contracts/lp-token`,
    client,
    deployer
  );
  console.log(
    `LpToken Published] Digest Id: ${publishTxn.digest}, Package Id: ${packageId}`
  );
  const upgradeCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    "0x2::package::UpgradeCap"
  );
  const cointType = `${packageId}::usdc::USDC`;
  const treasuryCap = findObjectId(
    publishTxn.objectChanges,
    "created",
    `0x2::coin::TreasuryCap<${cointType}>`
  );
  const coinMetadata = findObjectId(
    publishTxn.objectChanges,
    "created",
    `0x2::coin::CoinMetadata<${cointType}>`
  );
  let lpTokens = await store.pskGetInfo(env, network, "lp_token");
  lpTokens =
    !Object.keys(lpTokens).length || !Array.isArray(lpTokens) ? [] : lpTokens;
  lpTokens = [
    ...lpTokens,
    {
      "package_id": packageId,
      "treasury_cap": treasuryCap,
      "coin_metadata": coinMetadata,
      "upgrade_cap_id": upgradeCapId,
      "coin_type": cointType,
    },
  ];
  await store.store(env, network, "token", "", "", lpTokens);
}

async function deployMessageHandler(
  client: SuiClient,
  env: Environment,
  deployer: typeof Ed25519Keypair,
  store: DeploymentStore
) {
  const { network } = parseCommandLineArgs();
  console.log("Publishing Message Handler, Pls Wait!!");
  const { packageId, publishTxn } = await publishPackage(
    `${__dirname}/../contracts/message-handler`,
    client,
    deployer
  );
  console.log(
    `Message Handler Published] Digest Id: ${publishTxn.digest}, Package Id: ${packageId}`
  );
  const messageHandlerId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::message_handler::MessageHandler`
  );
  const upgradeCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    "0x2::package::UpgradeCap"
  );
  await store.store(env, network, "message_handler", "", "", {
    "package_id": packageId,
    "message_handler_id": messageHandlerId,
    "upgrade_cap_id": upgradeCapId,
  });
}

async function deployAssetForwarder(
  client: SuiClient,
  env: Environment,
  deployer: typeof Ed25519Keypair,
  store: DeploymentStore
) {
  let { args, network, with_route } = parseCommandLineArgs();
  const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];
  if (cargs.length < 2)
    throw new Error(
      `Pass contract args as --args "chain_id,router_middleware_base,gateway"`
    );
  if (cargs.length == 2) cargs.push("18446744073709551615");
  console.log("Publishing Asset Forwarder, Please Wait!!");
  const { packageId, publishTxn } = await publishPackage(
    `${__dirname}/../contracts/asset-forwarder`,
    client,
    deployer,
    !getBoolean(with_route)
  );
  console.log(
    `[Asset Forwarder Published] Digest: ${publishTxn.digest}, Package Id: `,
    packageId
  );
  const assetForwarderObjectId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::asset_forwarder::AssetForwarder`
  );
  const adminCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::asset_forwarder::AdminCap`
  );
  const resourceSetterCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::asset_forwarder::ResourceSetterCap`
  );
  const upgradeCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `0x2::package::UpgradeCap`
  );
  const pauseCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::asset_forwarder::PauseCap`
  );
  await store.store(env, network, "asset_forwarder", "", "", {
    "package_id": packageId,
    "asset_forwarder_id": assetForwarderObjectId,
    "admin_cap_id": adminCapId,
    "resource_setter_cap_id": resourceSetterCapId,
    "pause_cap_id": pauseCapId,
    "upgrade_cap_id": upgradeCapId,
  });
  await sleep(10000);
  const block = await client.getTransactionBlock({ digest: publishTxn.digest });
  console.log(
    "[For LCD] Contract Address: ",
    packageId + assetForwarderObjectId.replace("0x", ""),
    " BlockHeight: ",
    block.timestampMs
  );

  // Initialize
  console.log("Initializing Asset Forwarder, Pls Wait!!");
  const txb = new Transaction();
  txb.moveCall({
    target: `${packageId}::asset_forwarder::initialize`,
    arguments: [
      txb.object(assetForwarderObjectId),
      txb.object(adminCapId),
      txb.pure.string(cargs[0]),
      txb.pure.string(cargs[1]),
      txb.pure.u64(cargs[2]),
    ],
  });
  const result = await signAndSendTx(client, txb, deployer);
  console.log("Asset Forwarder Initialized With Digest: ", result.digest);
}

async function deployExternalBridge(
  client: SuiClient,
  env: Environment,
  deployer: typeof Ed25519Keypair,
  store: DeploymentStore
) {
  const { network } = parseCommandLineArgs();
  console.log("Publishing External Bridge, Pls Wait!!");
  const { packageId, publishTxn } = await publishPackage(
    `${__dirname}/../contracts/external-bridge`,
    client,
    deployer
  );

  console.log(
    `External Bridge Published] Digest Id: ${publishTxn.digest}, Package Id: ${packageId}`
  );
  const externalBridgeObjectId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::external_bridge::ExternalBridge`
  );
  const upgradeCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    "0x2::package::UpgradeCap"
  );
  const adminCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::external_bridge::AdminCap`
  );
  const resourceSetterCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::external_bridge::ResourceSetterCap`
  );
  const pauseCapId = findObjectId(
    publishTxn.objectChanges,
    "created",
    `${packageId}::external_bridge::PauseCap`
  );

  await store.store(env, network, "external_bridge", "", "", {
    "package_id": packageId,
    "external_bridge_id": externalBridgeObjectId,
    "upgrade_cap_id": upgradeCapId,
    "admin_cap_id": adminCapId,
    "resource_setter_cap_id": resourceSetterCapId,
    "pause_cap_id": pauseCapId,
  });
}
