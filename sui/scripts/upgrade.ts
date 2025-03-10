import {
  bech32PrivateKeyToHex,
  DeploymentStore,
  Environment,
  findObjectId,
  parseCommandLineArgs,
  upgradePackage,
} from "./utils";
const { Ed25519Keypair } = require("@mysten/sui/keypairs/ed25519");
import { getFullnodeUrl, SuiClient } from "@mysten/sui/client";
require("dotenv").config();
import { ethers } from "ethers";

async function upgrade() {
  let {
    private_key,
    route_token_treasury_cap_id,
    network,
    type,
    env,
    package_id,
  } = parseCommandLineArgs();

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
    // case "asset-forwarder":
    //   await deployAssetForwarder(client, env, keypair, store);
    //   break;
    // ts-node ./scripts/upgrade.ts --type "message-handler" --network testnet --env alpha
    case "message-handler":
      await upgradeMessageHandler(
        client,
        env,
        network,
        keypair,
        store,
        package_id
      );
      break;
    default:
      throw new Error(
        "Invalid Type, provide --type ...type, can be `asset-forwarder, message-handler, lp-token, token`"
      );
  }
}

upgrade().catch(console.log);

async function upgradeMessageHandler(
  client: SuiClient,
  env: Environment,
  network: string,
  deployer: typeof Ed25519Keypair,
  store: DeploymentStore,
  package_id?: string,
  oupgradeCapId?: string
) {
  console.log("Upgrading Message Handler, Pls Wait!!");
  const lastDeployment = await store.pskGetInfo(
    env,
    network,
    "message_handler"
  );
  //@ts-ignore
  package_id = package_id ? package_id : lastDeployment.package_id;
  //@ts-ignore
  oupgradeCapId = oupgradeCapId ? oupgradeCapId : lastDeployment.upgrade_cap_id;
  const { packageId, publishTxn } = await upgradePackage(
    `${__dirname}/../contracts/message-handler`,
    client,
    deployer,
    package_id,
    oupgradeCapId
  );
  console.log(
    `Message Handler Upgraded] Digest Id: ${publishTxn.digest}, Package Id: ${packageId}`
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

// // Get the package bytecode
// const { modules, dependencies, digest } = JSON.parse(
//   execSync(
//     `${SUI} move build --dump-bytecode-as-base64 --path ${packagePath}`,
//     { encoding: "utf-8" }
//   )
// );
// const UPGRADE_CAP = "0x123"; // replace with actual
// const oldPackageId = "1x234"; // replace with actual

// const tx = new TransactionBlock();

// const cap = tx.object(UPGRADE_CAP);

// // Issue a ticket authorizing an upgrade to a particular new bytecode
// const ticket = tx.moveCall({
//   target: "0x2::package::authorize_upgrade",
//   arguments: [cap, tx.pure(UpgradePolicy.COMPATIBLE), tx.pure(digest)],
// });

// const receipt = tx.upgrade({
//   modules: modules,
//   dependencies: dependencies,
//   packageId: oldPackageId,
//   ticket: ticket,
// });

// // Consume an `UpgradeReceipt` to update its `UpgradeCap`, finalizing the upgrade
// tx.moveCall({
//   target: "0x2::package::commit_upgrade",
//   arguments: [cap, receipt],
// });

// // The rest as usual..
// const publishTxn = await suiClient.signAndExecuteTransactionBlock({....})
