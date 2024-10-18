import { ethers } from "ethers";
import fse from "fs-extra";
import { bech32 } from "bech32";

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
import { Transaction } from "@mysten/sui/transactions";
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
  const packageId = (publishTxn.objectChanges?.filter(
    (a) => a.type === "published"
    // @ts-ignore
  ) ?? [])[0].packageId.replace(/^(0x)(0+)/, "0x");
  await updateMoveToml(packagePath, packageId);
  return { packageId, publishTxn };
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
