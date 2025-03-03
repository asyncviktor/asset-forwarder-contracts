import { ethers } from "ethers";
import fse from "fs-extra";
import path from "path";

export function getBoolean(str: string): boolean {
  if (!str) return false;
  const s = str.trim().toLowerCase();
  if (s === "false" || s === "0" || s === "no" || s === "n" || s === "f")
    return false;
  return true;
}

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
      fse.readFileSync(this.storePath, "utf-8")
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

    fse.writeFileSync(this.storePath, JSON.stringify(deploymentData));
  }
}

export async function moveBuildScripts(
  package_name: string,
  env: string = "testnet"
) {
  const srcDir = path.join(
    __dirname,
    `../../contracts/${package_name}/build/${package_name}/bytecode_scripts`
  );
  const destDir = path.join(
    __dirname,
    `../../precompiled-move-scripts/${env}/${package_name}`
  );
  if (!fse.existsSync(destDir)) {
    fse.mkdirSync(destDir, { recursive: true });
  }
  fse.readdir(srcDir, (err, files) => {
    if (err) {
      console.error("Error reading source directory:", err);
      return;
    }
    files.forEach((file) => {
      const oldPath = path.join(srcDir, file);
      const newFileName = file.replace(/_(\d+)(\.[^.]+)$/, "$2");
      const newPath = path.join(destDir, newFileName);

      fse.copyFile(oldPath, newPath, (err) => {
        if (err) {
          console.error(`Error moving file ${file}:`, err);
        } else {
          console.log(`Moved: ${file} -> ${newFileName}`);
        }
      });
    });
  });
}
