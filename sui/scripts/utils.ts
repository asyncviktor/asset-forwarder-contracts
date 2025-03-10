import { ethers } from "ethers";
import fse from "fs-extra";
import { bech32 } from "bech32";
import * as readline from "readline";

export function toPure(hexString: string) {
  return String.fromCharCode(...ethers.getBytes(hexString));
}

export async function sleep(ms: number = 5000): Promise<void> {
  return new Promise((resolve, reject) => {
    setTimeout(() => {
      resolve();
    }, ms);
  });
}
export function parseCommandLineArgs(): any {
  const parsedArgs: any = {};

  const args: string[] = process.argv;
  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg.startsWith("--")) parsedArgs[arg.slice(2)] = args[i + 1];
  }
  return parsedArgs;
}

export type Environment = "alpha" | "testnet";

export class DeploymentStore {
  storePath: string = `deployment/deployments.json`;

  constructor(storePath?: string) {
    if (storePath) this.storePath = storePath;
    (async () => {
      try {
        const fileExists = await fse.pathExists(this.storePath);
        if (!fileExists) {
          await fse.ensureDir("deployment");
          await fse.writeJSON(this.storePath, {}, { spaces: 2 });
        }
      } catch (error) {
        console.error("Error creating file:", error);
      }
    })();
  }

  async getStore() {
    return await fse.readJSON(this.storePath);
  }

  async pGetInfo(pkey: string) {
    const info = await this.getStore();
    return info[pkey] ? info[pkey] : {};
  }

  async psGetInfo(pkey: string, skey: string) {
    const pinfo = await this.pGetInfo(pkey);
    return pinfo[skey] ? pinfo[skey] : {};
  }

  async pskGetInfo(pkey: string, skey: string, tkey: string) {
    const psinfo = await this.psGetInfo(pkey, skey);
    return psinfo[tkey] ? psinfo[tkey] : {};
  }

  async store(
    pkey: string, //primary key
    skey: string, //secondary key
    kname: string, //key name
    proxyAddr: string,
    implementationAddr: string,
    data?: Object
  ) {
    let deploymentData = await JSON.parse(
      fs.readFileSync(this.storePath, "utf-8")
    );
    if (pkey && !deploymentData[pkey]) deploymentData[pkey] = {};
    if (skey && !deploymentData[pkey][skey]) deploymentData[pkey][skey] = {};

    if (pkey && skey && kname)
      deploymentData[pkey][skey][kname] = data
        ? data
        : {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };
    else if (pkey && skey)
      deploymentData[pkey][skey] = data
        ? data
        : {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };
    else if (pkey)
      deploymentData[pkey] = data
        ? data
        : {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };
    else
      deploymentData = data
        ? data
        : {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };

    fs.writeFileSync(this.storePath, JSON.stringify(deploymentData));
  }
}

//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
///
//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

const tmp = require("tmp");
const { execSync } = require("child_process");
const { Ed25519Keypair } = require("@mysten/sui/keypairs/ed25519");
import {
  Transaction,
  TransactionObjectArgument,
} from "@mysten/sui/transactions";
import { SuiClient } from "@mysten/sui/client";
const fs = require("fs");

export async function upgradePackage(
  packagePath: string,
  client: SuiClient,
  keypair: typeof Ed25519Keypair,
  oldPackageId: string,
  upgradeCapId: string
) {
  // remove all controlled temporary objects on process exit
  const address = keypair.getPublicKey().toSuiAddress();
  tmp.setGracefulCleanup();
  const tmpobj = tmp.dirSync({ unsafeCleanup: true });
  await updateMoveToml(packagePath, "0x0");
  const { modules, dependencies } = JSON.parse(
    execSync(
      `sui move build --dump-bytecode-as-base64 --path ${packagePath} --install-dir ${tmpobj.name}`,
      {
        encoding: "utf-8",
        stdio: "pipe", // silent the output
      }
    )
  );
  const tx = new Transaction();
  const cap = tx.upgrade({
    modules,
    dependencies,
    package: oldPackageId,
    ticket: upgradeCapId,
  });
  // Transfer the upgrade capability to the sender so they can upgrade the package later if they want.
  tx.transferObjects([cap], tx.pure.address(address));
  const publishTxn = await client.signAndExecuteTransaction({
    transaction: tx,
    signer: keypair,
    options: {
      showEffects: true,
      showObjectChanges: true,
      showBalanceChanges: true,
      showEvents: true,
      showRawInput: true,
      showInput: true,
    },
  });
  if (publishTxn.effects?.status.status != "success")
    throw new Error("Publish Tx failed");
  const packageId = (publishTxn.objectChanges?.filter(
    (a) => a.type === "published"
    // @ts-ignore
  ) ?? [])[0].packageId.replace(/^(0x)(0+)/, "0x");
  await updateMoveToml(packagePath, packageId);
  return { packageId, publishTxn };
}

export async function publishPackage(
  packagePath: string,
  client: SuiClient,
  keypair: typeof Ed25519Keypair,
  withUnPublishedDependencies: boolean = false
) {
  // remove all controlled temporary objects on process exit
  const address = keypair.getPublicKey().toSuiAddress();
  tmp.setGracefulCleanup();
  const tmpobj = tmp.dirSync({ unsafeCleanup: true });
  await updateMoveToml(packagePath, "0x0");

  const { modules, dependencies } = JSON.parse(
    execSync(
      `sui move build --dump-bytecode-as-base64 --path ${packagePath} --install-dir ${
        tmpobj.name
      } ${
        withUnPublishedDependencies ? "--with-unpublished-dependencies" : ""
      }`,
      {
        encoding: "utf-8",
        stdio: "pipe", // silent the output
      }
    )
  );
  const tx = new Transaction();
  const cap = tx.publish({
    modules,
    dependencies,
  });
  // Transfer the upgrade capability to the sender so they can upgrade the package later if they want.
  tx.transferObjects([cap], tx.pure.address(address));
  const publishTxn = await client.signAndExecuteTransaction({
    transaction: tx,
    signer: keypair,
    options: {
      showEffects: true,
      showObjectChanges: true,
      showBalanceChanges: true,
      showEvents: true,
      showRawInput: true,
      showInput: true,
    },
  });
  if (publishTxn.effects?.status.status != "success")
    throw new Error("Publish Tx failed");
  let packageId = (publishTxn.objectChanges?.filter(
    (a) => a.type === "published"
    // @ts-ignore
  ) ?? [])[0].packageId.replace(/^(0x)(0+)/, "0x");
  await updateMoveToml(packagePath, packageId);
  packageId = packageId.replace("0x", "");
  while (packageId.length < 64) packageId = "0" + packageId;
  return { packageId: "0x" + packageId, publishTxn };
}

export async function updateMoveToml(packagePath: string, packageId: string) {
  const path = `${packagePath}/Move.toml`;
  const toml = fs.readFileSync(path, "utf8");
  fs.writeFileSync(
    path,
    fillAddresses(insertPublishedAt(toml, packageId), packageId)
  );
}

export function insertPublishedAt(toml: string, packageId: string) {
  const lines = toml.split("\n");
  let packageLineIndex = lines.findIndex((line) =>
    line.startsWith("published-at")
  );
  if (packageLineIndex == -1) {
    // [package]
    let indexOfPackage = lines.findIndex((line) =>
      line.startsWith("[package]")
    );
    indexOfPackage++;
    while (true) {
      if (lines[indexOfPackage] == "" || lines[indexOfPackage].startsWith("["))
        break;
      indexOfPackage++;
    }
    if (lines[indexOfPackage] == "") packageLineIndex = indexOfPackage;
    else {
      lines.splice(indexOfPackage - 1, 0, "");
      packageLineIndex = indexOfPackage - 1;
    }
  }
  lines[packageLineIndex] = `published-at = "${packageId}"`;
  return lines.join("\n");
}

export function fillAddresses(toml: string, address: string) {
  const lines = toml.split("\n");
  const nameIdx = lines.findIndex((line: string) => line.startsWith("name"));
  const packageName = lines[nameIdx].match(/"([^"]+)"/)[1];
  const addressesIndex = lines.findIndex(
    (line) => line.slice(0, 11) === "[addresses]"
  );
  for (let i = addressesIndex + 1; i < lines.length; i++) {
    if (lines[i].startsWith(packageName))
      lines[i] = `${packageName} = "${address}"`;
  }
  return lines.join("\n");
}

export async function signAndSendTx(
  client: SuiClient,
  txb: Transaction | Uint8Array,
  signer: typeof Ed25519Keypair
) {
  return await client.signAndExecuteTransaction({
    transaction: txb,
    signer,
    requestType: "WaitForLocalExecution",
    options: {
      showEffects: true,
      showEvents: true,
      showRawInput: true,
      showInput: true,
      showBalanceChanges: true,
      showObjectChanges: true,
    },
  });
}

export function findObjectId(
  objectChanges: any[],
  type: string,
  objectType: string
): string {
  return objectChanges.find(
    (obj) => obj.type == type && obj.objectType == objectType
  ).objectId;
}

export function getBoolean(str: string): boolean {
  if (!str) return false;
  const s = str.trim().toLowerCase();
  if (s === "false" || s === "0" || s === "no" || s === "n" || s === "f")
    return false;
  return true;
}

export function bech32PrivateKeyToHex(pk: string): string {
  try {
    const decodedResult = bech32.decode(pk);
    const decodedAddress = bech32.fromWords(decodedResult.words);
    const hexAddress = Buffer.from(decodedAddress).toString("hex");
    return "0x" + hexAddress.slice(2);
  } catch (error) {
    console.error("Error decoding Bech32 address:", error);
  }
}

export function getUsdcConfig(net: string) {
  switch (net) {
    case "testnet":
      return {
        iris_api: "https://iris-api-sandbox.circle.com",
        usdc: "0xa1ec7fc00a6f40db9693ad1415d0c193ad3906494428cf252621037bd7117e29",
        stableCoin:
          "0x346e3233f61eb0055713417bfaddda7dc3bf26816faad1f7606994a368b92917",
        message_transmitter_id:
          "0x4931e06dce648b3931f890035bd196920770e913e43e45990b383f6486fdd0a5",
        message_transmitter_state:
          "0x98234bd0fa9ac12cc0a20a144a22e36d6a32f7e0a97baaeaf9c76cdc6d122d2e",
        token_messenger_minter_id:
          "0x31cc14d80c175ae39777c0238f20594c6d4869cfab199f40b69f3319956b8beb",
        token_messenger_minter_state:
          "0x5252abd1137094ed1db3e0d75bc36abcd287aee4bc310f8e047727ef5682e7c2",
        domainId: 8,
        treasury:
          "0x7170137d4a6431bf83351ac025baf462909bffe2877d87716374fb42b9629ebe",
      };
    case "mainnet":
      return {
        iris_api: " https://iris-api.circle.com",
        usdc: "0xdba34672e30cb065b1f93e3ab55318768fd6fef66c15942c9f7cb846e2f900e7",
        stableCoin:
          "0xecf47609d7da919ea98e7fd04f6e0648a0a79b337aaad373fa37aac8febf19c8",
        message_transmitter_id:
          "0x08d87d37ba49e785dde270a83f8e979605b03dc552b5548f26fdf2f49bf7ed1b",
        message_transmitter_state:
          "0xf68268c3d9b1df3215f2439400c1c4ea08ac4ef4bb7d6f3ca6a2a239e17510af",
        token_messenger_minter_id:
          "0x2aa6c5d56376c371f88a6cc42e852824994993cb9bab8d3e6450cbe3cb32b94e",
        token_messenger_minter_state:
          "0x45993eecc0382f37419864992c12faee2238f5cfe22b98ad3bf455baf65c8a2f",
        domainId: 8,
        treasury:
          "0x57d6725e7a8b49a7b2a612f6bd66ab5f39fc95332ca48be421c3229d514a6de7",
      };
  }
  throw "wrong net";
}

export async function fetchMessageAndAssettation(
  net: string,
  txHash: string,
  domainId: number
): Promise<any> {
  let attestationResponse: any = {};
  while (
    attestationResponse.error ||
    !attestationResponse.messages ||
    attestationResponse.messages?.[0]?.attestation === "PENDING"
  ) {
    const response = await fetch(
      `${getUsdcConfig(net).iris_api}/messages/${domainId}/${txHash}`
    );
    attestationResponse = await response.json();
    if (
      attestationResponse.error ||
      !attestationResponse.messages ||
      attestationResponse.messages?.[0]?.attestation === "PENDING"
    ) {
      await new Promise((r) => setTimeout(r, 2000));
    }
  }
  return attestationResponse.messages[0];
}

//NOTE: note optimized
export async function getAmountCoin(
  client: SuiClient,
  txb: Transaction,
  owner: string,
  amount: number,
  coinType?: string,
  exact: boolean = true // if true will split else will merge till >= amount
): Promise<[Transaction, any]> {
  const coins = (
    await client.getCoins({
      owner: owner,
      coinType,
    })
  ).data;
  const totalBalance = coins.reduce((p, c) => Number(p) + Number(c.balance), 0);
  coins.sort((a, b) => Number(b.balance) - Number(a.balance));
  if (totalBalance < amount) {
    throw new Error("Insufficient tokens in wallet to initiate transfer.");
  }
  let currentBalance = 0;
  let finalCoin: any;
  const mergeCoins = [];
  let split = false;
  for (let idx = 0; idx < coins.length; idx++) {
    const coin = coins[idx];
    currentBalance += Number(coin.balance);
    if (idx == 0) finalCoin = coin;
    else mergeCoins.push(coin.coinObjectId);
    if (currentBalance == amount) break;
    if (currentBalance > amount) {
      if (exact) split = true;
      break;
    }
  }
  if (currentBalance < amount) throw new Error("Insufficient Error!");
  if (mergeCoins.length > 0)
    [finalCoin] = txb.mergeCoins(finalCoin, mergeCoins);
  if (split) [finalCoin] = txb.splitCoins(finalCoin.coinObjectId, [amount]);
  return [txb, finalCoin];
}

export function getRoleName(role_type: number): string {
  if (role_type > 2 || role_type < 0)
    throw new Error(`${role_type}: invalid role`);
  return role_type == 0
    ? "AdminCap"
    : role_type == 1
    ? "ResourceSetterCap"
    : "PauseCap";
}

export async function getRoleObject(
  client: SuiClient,
  owner: string,
  module: {
    package_id: string;
    module_name: string;
  },
  role_type: number
): Promise<any> {
  const roleName = getRoleName(role_type);
  const objects = (
    await client.getOwnedObjects({
      owner,
      filter: {
        MoveModule: {
          package: module.package_id,
          module: module.module_name,
        },
      },
      options: {
        showContent: true,
      },
    })
  ).data;
  const obj = objects.filter(
    ({ data }) =>
      //@ts-ignore
      data.content.type ==
      `${module.package_id}::${module.module_name}::${roleName}`
  );
  return obj.length ? obj[0].data : null;
}

export async function confirmOnceAgain(question: string): Promise<void> {
  const rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout,
  });
  const value = await new Promise((resolve) => {
    rl.question(`${question} (y/n): `, (answer) => {
      rl.close();
      resolve(answer.toLowerCase() === "y");
    });
  });
  if (value) return;
  process.exit(1);
}

export async function getDestDetailsObject(
  client: SuiClient,
  id: string,
  dstChainIdBytes: Uint8Array | string
) {
  const externalBridgeState = (
    await client.getObject({
      id,
      options: {
        showContent: true,
      },
    })
  ).data.content;
  //@ts-ignore
  const dstDetailsMp = externalBridgeState.fields.dst_details;
  const object = await client.getDynamicFieldObject({
    parentId: dstDetailsMp.fields.id.id,
    name: {
      type: "vector\u003cu8\u003e",
      value: [...ethers.getBytes(dstChainIdBytes).map(Number)], // userKey(coinType, user),
    },
  });
  if (object.error)
    throw new Error(`${object.error.code}: dst mapping not exist`);
  //@ts-ignore
  return object.data.content.fields.value.fields;
}
