import * as fs from "fs-extra";
import * as path from "path";
import * as ethers from "ethers";
const { config } = require("./utils/chain.config.ts");
import * as gchainConfig from "./utils/chain.config.json";
import { parseCommandLineArgs } from "./utils/utils";

// import * as ExternalBridge  from "../out/ExternalBridge.sol/ExternalBridge.json";
// const { abi: ExternalBridgeAbi, bytecode: ExternaBridgeBytecode }  = ExternalBridge;

async function deployContract() {
  const ExternalBridgeAbi = JSON.parse(
    await fs.readFile(
      path.join(__dirname, "../build/bindings/abi/ExternaBridge.abi"),
      "utf-8",
    ),
  );
  const ExternaBridgeBytecode = await fs.readFile(
    path.join(__dirname, "../build/bindings/bin/ExternaBridge.bin"),
    "utf-8",
  );

  let { privateKey, args, network } = parseCommandLineArgs(process.argv);
  const networkInfo = config.networks[network];
  if (!networkInfo) throw new Error("Invalid Network");
  const { chainId, accounts } = networkInfo;
  privateKey = privateKey ? privateKey : accounts[0];

  //@ts-ignore
  const chainConfig = gchainConfig[chainId];

  const usdc = chainConfig.usdc
    ? chainConfig.usdc
    : "0x0000000000000000000000000000000000000000";
  const usdcTokenMessenger = chainConfig.tokenMessenger
    ? chainConfig.tokenMessenger
    : "0x0000000000000000000000000000000000000000";

  const dexspan = chainConfig.dexspan
    ? chainConfig.dexspan
    : "0x0000000000000000000000000000000000000000";

  console.log("External Bridge Deployment Started");

  const provider = new ethers.JsonRpcProvider(networkInfo.url);
  const signer = new ethers.Wallet(privateKey, provider);

  const Contract = new ethers.ContractFactory(
    ExternalBridgeAbi,
    ExternaBridgeBytecode,
    signer,
  );

  const contract = await Contract.deploy(usdc, usdcTokenMessenger, dexspan);
  await contract.waitForDeployment();
  const externalBridgeAddress = await contract.getAddress();
  console.log("Contract deployed to: ", externalBridgeAddress);
}

deployContract()
  .then(() => {})
  .catch(console.log);
// https://api-goerli.etherscan.io/api?apikey=2GCDSTNXT5YGH4NPGI6M97VQIC533R1MBZ&guid=a2td6y4997ecm4gkpvptipdjhtxjh5wh3tnl5zsugmk9zuwrdw&module=contract&action=checkverifystatus
