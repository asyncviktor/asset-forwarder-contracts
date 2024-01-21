import { ApiPromise, WsProvider, Keyring } from "@polkadot/api";
import { Abi, CodePromise, CodeRx } from "@polkadot/api-contract";
import fs from "fs";

import AssetForwarder from "../types/contracts/asset_forwarder";
import Token from "../types/contracts/token";
import LpToken from "../types/contracts/lp_token";
import MessageHandler from "../types/contracts/message_handler";
import { getNetwork } from "./config/chain.config";
import { DeploymentStore, parseCommandLineArgs } from "./utils";
import { Hash } from "@polkadot/types/interfaces";
import { ContractFile as MessageHandlerContractFile } from "../types/contract-info/message_handler";
import { ContractFile as AssetForwarderContractFile } from "../types/contract-info/asset_forwarder";
import { ContractFile as TokenContractFile } from "../types/contract-info/token";
import { ContractFile as LpTokenContractFile } from "../types/contract-info/lp_token";
import { Code } from "@polkadot/api-contract/base";

require("dotenv").config();

// ts-node ./scripts/migrate.ts --contract "asset_forwarder" --address "5C96SAQdJsMPKHvgB7wcB44o5p9RKzwqhYGXmPgSVW8xcDLJ" --net aleph-testnet
async function main() {
  const store = new DeploymentStore();
  let { net, contract, address } = parseCommandLineArgs();
  if (!net) throw new Error("network undefined, pass as --net");

  const network = getNetwork(net);
  if (!network) throw new Error("Invalid Network!!");

  if (!contract) contract = "asset_forwarder";
  if (
    contract != "asset_forwarder" &&
    contract != "token" &&
    contract != "message_handler" &&
    contract != "lp_token"
  )
    throw new Error(
      "contract should be '--contract asset_forwarder' or '--contract token' or '--contract message_handler' or '--contract lp_token'"
    );

  const keyring = new Keyring({ type: network.type });
  const wsProvider = new WsProvider(network.rpcs[0]);
  const api = await ApiPromise.create({ provider: wsProvider });
  //   const deployer = keyring.addFromUri(process.env.PRIVATE_KEY);
  const deployer = keyring.addFromMnemonic(process.env.MNEMONIC);

  let instance: any;
  let __contract: any;
  //   let factory: any;
  switch (contract) {
    case "asset_forwarder":
      instance = new AssetForwarder(address, deployer, api);
      __contract = JSON.parse(AssetForwarderContractFile);
      break;
    case "token":
      instance = new Token(address, deployer, api);
      __contract = JSON.parse(TokenContractFile);
      break;
    case "lp_token":
      instance = new LpToken(address, deployer, api);
      __contract = JSON.parse(LpTokenContractFile);
      break;
    case "message_handler":
      instance = new MessageHandler(address, deployer, api);
      __contract = JSON.parse(MessageHandlerContractFile);
      break;
  }

  const contractRaw = JSON.parse(
    fs.readFileSync(__dirname + `/../artifacts/${contract}.contract`, "utf8")
  );
  const contractAbi = new Abi(contractRaw);

  const deployedHash: Hash = await new Promise(async (resolve, reject) => {
    const unsub = await api.tx.contracts
      .uploadCode(contractAbi.info.source.wasm, null, "Enforced") //Enforced ,Relaxed
      .signAndSend(deployer, (result) => {
        if (result.isFinalized) {
          unsub();
          resolve(result.txHash);
        }
        if (result.isError) {
          unsub();
          reject(result);
        }
      });
  });

  console.dir(api.tx.contracts.uploadCode, { depth: null });
  console.log(CodePromise);

  // PalletContractsWasmDeterminisn
  // const tx = new CodePromise(api, __contract, __contract.source.wasm);
  // console.log(tx.registry.setHasher);

  // console.log("|| New Code Uploaded", code, " ||");

  // //
  const tx = await instance.tx.setCode(deployedHash.toU8a());
  console.log(
    `Contract Upgraded | TxHash: `,
    tx.txHash,
    ", BlockHash: ",
    tx.blockHash
  );

  //   await store.store(env, network.id, "AssetFowarder", "", "", {
  //     address: address,
  //     txHash: result.txHash,
  //     blockHash: result.blockHash,
  //     creationTime: Date.now(),
  //   });
  process.exit(1);
}

main()
  .then(() => {})
  .catch((err) => {
    console.log(err);
    process.exit(0);
  });
