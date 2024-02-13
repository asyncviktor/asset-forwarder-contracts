import * as fs from "fs-extra";
import * as path from "path";
import * as ethers from "ethers";
const { config } = require("./utils/chain.config.ts");
import * as gchainConfig from "./utils/chain.config.json";
import { parseCommandLineArgs } from "./utils/utils";
import axios from "axios";
import { promisify } from "util";
import { exec } from "child_process";
const execAsync = promisify(exec);

async function deployContract() {
  const AssetForwarderAbi = await fs.readFile(
    path.join(__dirname, "../build/bindings/abi/AssetForwarder.abi"),
    "utf-8",
  );
  const AssetForwarderBytecode = await fs.readFile(
    path.join(__dirname, "../build/bindings/bin/AssetForwarder.bin"),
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
  const middleware = gchainConfig.middleware;
  const weth = chainConfig.weth;
  const gateway = chainConfig.gateway;

  console.log("Asset Forwarder Deployment Started");
  const provider = new ethers.JsonRpcProvider(networkInfo.url);
  const signer = new ethers.Wallet(privateKey, provider);
  const Contract = new ethers.ContractFactory(
    JSON.parse(AssetForwarderAbi),
    AssetForwarderBytecode,
    signer,
  );

  const constructorArguements = new ethers.AbiCoder()
    .encode(
      ["address", "address", "address", "address", "bytes", "uint"],
      [weth, gateway, usdc, usdcTokenMessenger, middleware, 50000],
    )
    .slice(2);

  // cast abi-encode "constructor(address,address,address,address,bytes,uint)" 0xa1ea0b2354f5a344110af2b6ad68e75545009a03 0xfbe6d1e711cc2bc241dfa682cbbff6d68bf62e67 0x0000000000000000000000000000000000000000 0x0000000000000000000000000000000000000000 0x726f757465723137686c656c7263637875746e7065367530677732746b35326636656b7277656e6d7a39616d796868667371327632346d686b7a71757577753939 50000

  // const contract = await Contract.deploy(
  //   weth,
  //   gateway,
  //   usdc,
  //   usdcTokenMessenger,
  //   middleware,
  //   50000,
  // );
  // await contract.waitForDeployment();
  // const assetForwarderAddress = await contract.getAddress();
  // console.log("Contract deployed to: ", assetForwarderAddress);

  // return;
  // const assetForwarderAddress = "0x55e904161891fFe7A06FE98a350045E66CA2BB80";
  const assetForwarderAddress = "0x8fb132f5a0be987e460eeea00c43ef63cc519f49";
  if (assetForwarderAddress) {
    if (!config.etherscan.apiKey[network])
      throw new Error("apiKey not found, add in chain.config.ts");
    const { stderr } = await execAsync(
      "forge flatten contracts/AssetForwarder.sol > FlattenAssetForwarder.sol",
    );
    if (stderr) {
      console.error(`Error: ${stderr}`);
      return;
    }
    const sourceCode = await fs.readFile(
      "./FlattenAssetForwarder.sol",
      "utf-8",
    );
    await fs.unlink("./FlattenAssetForwarder.sol");
    const { metadata } = await fs.readJSON(
      `${__dirname}/../out/AssetForwarder.sol/AssetForwarder.json`,
    );

    const res: any = await axios.post(
      networkInfo.api,
      {
        apikey: config.etherscan.apiKey[network],
        module: "contract",
        action: "verifysourcecode",
        sourceCode,
        contractaddress: assetForwarderAddress,
        codeformat: "solidity-single-file",
        contractname: "AssetForwarder",
        compilerversion: "v" + metadata.compiler.version,
        optimizationUsed: metadata.settings.optimizer.enabled ? 1 : 0,
        runs: metadata.settings.optimizer.enabled
          ? metadata.settings.optimizer.runs
          : 0,
        constructorArguements,
        evmversion: "paris",
        // licenseType: 1,
        // libraryname1:SafeMath
        // libraryaddress1:0xCfE28868F6E0A24b7333D22D8943279e76aC2cdc
      },
      {
        headers: {
          "Content-Type": "application/x-www-form-urlencoded",
        },
      },
    );

    if (res.data.status == "1") {
      const verifyStatusReponse: any = await new Promise((resolve, reject) => {
        const interval = setInterval(() => {
          (async () => {
            const verifyStatusReponse: any = await axios.get(
              `${networkInfo.api}?apikey=${config.etherscan.apiKey[network]}&guid=${res.data.result}&module=contract&action=checkverifystatus`,
            );
            if (verifyStatusReponse.data) {
              clearInterval(interval);
              resolve(verifyStatusReponse.data);
            }
          })();
        }, 5000);
      });
      console.log(verifyStatusReponse.message);
      console.log(verifyStatusReponse);
    }
  }
}

deployContract()
  .then(() => {})
  .catch(console.log);
// https://api-goerli.etherscan.io/api?apikey=2GCDSTNXT5YGH4NPGI6M97VQIC533R1MBZ&guid=a2td6y4997ecm4gkpvptipdjhtxjh5wh3tnl5zsugmk9zuwrdw&module=contract&action=checkverifystatus
