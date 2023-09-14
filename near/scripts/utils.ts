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

  constructor(
    storePath?: string,
  ) {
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
    })()
  }

  async store(
    pkey: string, //primary key
    skey: string, //secondary key
    kname: string, //key name
    proxyAddr: string,
    implementationAddr: string,
  ) {
    let deploymentData = await JSON.parse(fs.readFileSync(this.storePath, "utf-8"));
    if (pkey && !deploymentData[pkey])
      deploymentData[pkey] = {};
    if (skey && !deploymentData[pkey][skey])
      deploymentData[pkey][skey] = {};

    if (pkey && skey && kname)
      deploymentData[pkey][skey][kname] = {
        proxy: proxyAddr,
        implementation: [implementationAddr],
        creationTime: Date.now(),
        updatedTime: [Date.now()],
      };
    else
      if (pkey && skey)
        deploymentData[pkey][skey] = {
          proxy: proxyAddr,
          implementation: [implementationAddr],
          creationTime: Date.now(),
          updatedTime: [Date.now()],
        };
      else
        if (pkey)
          deploymentData[pkey] = {
            proxy: proxyAddr,
            implementation: [implementationAddr],
            creationTime: Date.now(),
            updatedTime: [Date.now()],
          };
        else deploymentData = {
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
