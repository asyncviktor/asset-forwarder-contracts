import * as fs from "fs-extra";
import * as path from "path";
import * as ethers from "ethers";
const { config } = require("./utils/chain.config.ts");
// import config from "./utils/chain.config";
import * as chainConfig from "./utils/chain.config.json";
import { parseCommandLineArgs } from "./utils/utils";

async function deployContract() {
  const AssetForwarderAbi = await fs.readFile(
    path.join(__dirname, "../build/bindings/abi/AssetForwarder.abi"),
    "utf-8"
  );
  const AssetForwarderBytecode = await fs.readFile(
    path.join(__dirname, "../build/bindings/bin/AssetForwarder.bin"),
    "utf-8"
  );
  let { privateKey, args, network } = parseCommandLineArgs(process.argv);
  const networkInfo = config.networks[network];
  if (!networkInfo) throw new Error("Invalid Network");
  const { chainId, accounts } = networkInfo;
  privateKey = privateKey ? privateKey : accounts[0];

  const usdc = chainConfig[chainId].usdc
    ? chainConfig[chainId].usdc
    : "0x0000000000000000000000000000000000000000";
  const usdcTokenMessenger = chainConfig[chainId].tokenMessenger
    ? chainConfig[chainId].tokenMessenger
    : "0x0000000000000000000000000000000000000000";
  const middleware = chainConfig.middleware;
  const weth = chainConfig[chainId].weth;
  const gateway = chainConfig[chainId].gateway;

  console.log("Asset Forwarder Deployment Started");
  const provider = new ethers.providers.JsonRpcProvider(networkInfo.url);
  const signer = new ethers.Wallet(privateKey, provider);
  const Contract = new ethers.ContractFactory(
    JSON.parse(AssetForwarderAbi),
    AssetForwarderBytecode,
    signer
  );

  const contract = await Contract.deploy(
    weth,
    gateway,
    usdc,
    usdcTokenMessenger,
    middleware,
    chainId.toString(),
    50000,
    {
      gasLimit: 3951893,
      gasPrice: 5000000000,
    }
  );
  await contract.deployed();
  const assetForwarderAddress = contract.address;
  console.log("Contract deployed to: ", assetForwarderAddress);

  if (assetForwarderAddress) {
    //verify
    if (!config.etherscan.apiKey[network])
      throw new Error("apiKey not found, add in chain.config.ts");
    //TODO: verify code
  }
}

deployContract()
  .then(() => {})
  .catch(console.log);
