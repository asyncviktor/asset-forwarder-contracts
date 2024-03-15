import { Wallet, utils } from "zksync2-js";
import * as ethers from "ethers";
import { HardhatRuntimeEnvironment } from "hardhat/types";
import { Deployer } from "@matterlabs/hardhat-zksync-deploy";

// load env file
import dotenv from "dotenv";
dotenv.config();

const PRIVATE_KEY = process.env.PRIVATE_KEY || "";
if (!PRIVATE_KEY)
  throw "⛔️ Private key not detected! Add it to the .env file!";

// yarn hardhat deploy-zksync --script  deploy.ts
export default async function (hre: HardhatRuntimeEnvironment) {
  console.log(`Running deploy script for deploying asset forwarder`);

  const wallet = new Wallet(PRIVATE_KEY);

  //@ts-ignore
  const deployer = new Deployer(hre, wallet);
  const artifact = await deployer.loadArtifact("AssetForwarder");
  const provider = new ethers.JsonRpcProvider(
    "https://zksync2-testnet.zksync.dev",
  );

  const forwarderInstance = new ethers.Contract(
    "0x42aF1CEd3350215A155Aa5871EC4B4416F9058fA",
    artifact.abi,
    // @ts-ignore
    wallet.connect(provider),
  );
  console.log(
    await forwarderInstance.update(
      1,
      "0xEc4381D60d0CdBC0cA99Ec88cfDF77462692594a",
      "0x",
      0,
      0,
    ),
  );

  console.log(
    await forwarderInstance.update(
      2,
      "0xEc4381D60d0CdBC0cA99Ec88cfDF77462692594a",
      "0x726f75746572313266796b6d327868673563657332766d6634713261656d3863393538657876337630776d7672737061387a75637264776a6564736a6e6e787a74",
      0,
      0,
    ),
  );

  return;
  const lib = await deployer.deploy(artifact, [
    "0x5AEa5775959fBC2557Cc8789bC1bf90A239D9a91", //wnative
    "0x41C5fb08BA5C9e208781A65bDc790C36b215Cb37", //_gatewayContract
    "0x0000000000000000000000000000000000000000", // usdc
    "0x0000000000000000000000000000000000000000", // usdc messanger
    "0x726F75746572313266796B6D327868673563657332766D6634713261656D3863393538657876337630776D7672737061387A75637264776A6564736A6E6E787A74",
    50000,
  ]);

  console.log(lib);

  const contractAddress = lib.address;
  console.log(`${artifact.contractName} was deployed to ${contractAddress}`);
}
