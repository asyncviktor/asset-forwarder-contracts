import {
  NetworkEndpoints,
  getEndpointsForNetwork,
  Network,
  getChainInfoForNetwork,
  ChainInfo,
  ChainGrpcMultiChainApi,
} from "@routerprotocol/router-chain-sdk-ts";
import dotenv from "dotenv";
import fs from "fs";
import fse from "fs-extra";
import * as nearAPI from "near-api-js";

dotenv.config();

const env = process.env.ROUTER_NETWORK;
let endpoints: NetworkEndpoints;
let chainInfo: ChainInfo;

if (env == "alpha") {
  endpoints = getEndpointsForNetwork(Network.AlphaDevnet);
  chainInfo = getChainInfoForNetwork(Network.AlphaDevnet);
} else if (env == "devnet") {
  endpoints = getEndpointsForNetwork(Network.Devnet);
  chainInfo = getChainInfoForNetwork(Network.Devnet);
} else if (env == "testnet") {
  endpoints = getEndpointsForNetwork(Network.Testnet);
  chainInfo = getChainInfoForNetwork(Network.Testnet);
} else if (env == "mainnet") {
  endpoints = getEndpointsForNetwork(Network.Mainnet);
  chainInfo = getChainInfoForNetwork(Network.Mainnet);
}

let nearChainId = "near-testnet";
if (env == "mainnet") {
  nearChainId = "near";
}

export function getEndpoints() {
  return endpoints;
}

export function getChainInfo() {
  return chainInfo;
}

export async function getGateway(
  chainId: String = nearChainId
): Promise<String> {
  try {
    const grpcEndpoint = endpoints.grpcEndpoint;
    const client = new ChainGrpcMultiChainApi(grpcEndpoint);

    const contractConfigs = await client.fetchAllContractConfig();
    const gateway = contractConfigs.contractconfigList.filter(
      (e) => e.chainid == chainId && e.contracttype == 0
    );

    return gateway[0].contractaddress;
  } catch (e) {
    console.log("Error in getting gateway from grpc: ", e);
    return "";
  }
}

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

  async store(
    pkey: string, //primary key
    skey: string, //secondary key
    kname: string, //key name
    proxyAddr: string,
    implementationAddr: string
  ) {
    let deploymentData = await JSON.parse(
      fs.readFileSync(this.storePath, "utf-8")
    );
    if (pkey && !deploymentData[pkey]) deploymentData[pkey] = {};
    if (skey && !deploymentData[pkey][skey]) deploymentData[pkey][skey] = {};

    if (pkey && skey && kname)
      deploymentData[pkey][skey][kname] = {
        proxy: proxyAddr,
        implementation: [implementationAddr],
        creationTime: Date.now(),
        updatedTime: [Date.now()],
      };
    else if (pkey && skey)
      deploymentData[pkey][skey] = {
        proxy: proxyAddr,
        implementation: [implementationAddr],
        creationTime: Date.now(),
        updatedTime: [Date.now()],
      };
    else if (pkey)
      deploymentData[pkey] = {
        proxy: proxyAddr,
        implementation: [implementationAddr],
        creationTime: Date.now(),
        updatedTime: [Date.now()],
      };
    else
      deploymentData = {
        proxy: proxyAddr,
        implementation: [implementationAddr],
        creationTime: Date.now(),
        updatedTime: [Date.now()],
      };

    fs.writeFileSync(this.storePath, JSON.stringify(deploymentData));
  }
}

export function parseCommandLineArgs(args: string[]): any {
  const parsedArgs: any = {};
  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg.startsWith("--")) parsedArgs[arg.slice(2)] = args[i + 1];
  }
  return parsedArgs;
}

const homedir = require("os").homedir();
const CREDENTIALS_DIR = ".near-credentials";
const CREDENTIALS_PATH = require("path").join(homedir, CREDENTIALS_DIR);
const { keyStores, KeyPair, connect } = nearAPI;

export class NearHelper {
  env: string = "testnet";
  keyStore: nearAPI.keyStores.UnencryptedFileSystemKeyStore;
  signerAddress: string;
  nearConnection!: nearAPI.Near;
  constructor(env?: string) {
    if (env) this.env = env;
    this.keyStore = new keyStores.UnencryptedFileSystemKeyStore(
      CREDENTIALS_PATH
    );

    this.signerAddress = process.env.NEAR_SIGNER_ADDRESS!;
    if (!this.signerAddress)
      throw new Error("Please add NEAR_SIGNER_ADDRESS to .env file");
  }

  async connect() {
    const connectionConfig = {
      networkId: this.env,
      keyStore: this.keyStore, // first create a key store
      nodeUrl: `https://rpc.${this.env}.near.org`,
      walletUrl: `https://wallet.${this.env}.near.org`,
      helperUrl: `https://helper.${this.env}.near.org`,
      explorerUrl: `https://explorer.${this.env}.near.org`,
    };
    //@ts-ignore
    this.nearConnection = await connect(connectionConfig);
  }

  async getAccount(): Promise<nearAPI.Account> {
    if ((await this.keyStore.getKey(this.env, this.signerAddress)) == null) {
      const privateKey = process.env.NEAR_PRIVATE_KEY;
      if (!privateKey) {
        throw new Error("Please add NEAR_PRIVATE_KEY to .env file");
      }
      // creates a public / private key pair using the provided private key
      const keyPair = KeyPair.fromString(privateKey);
      // adds the keyPair you created to keyStore
      await this.keyStore.setKey(this.env, this.signerAddress, keyPair);
    }

    return await this.nearConnection.account(this.signerAddress);
  }
}

export const Require = (conditon: any, msg: string) => {
  if (!conditon) throw new Error(msg);
};
