import { ApiPromise, WsProvider, Keyring } from "@polkadot/api";
import { Abi } from "@polkadot/api-contract";
import fs from "fs";
import AssetForwarder_factory from "../types/constructors/asset_forwarder";
import Token_factory from "../types/constructors/token";
import LpToken_factory from "../types/constructors/lp_token";
import MessageHandler_factory from "../types/constructors/message_handler";
import { getNetwork } from "./config/chain.config";
import {
  DeploymentStore,
  parseCommandLineArgs,
  ss558AccountIdToHexEncodedString,
} from "./utils";
import { KeyringPair } from "@polkadot/keyring/types";
import { ethers } from "ethers";

require("dotenv").config();

// ts-node ./scripts/deploy.ts --args "aleph-testnet,router_9625-1,router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt,5CGtWsjqiJF6RTojLB7XcHQb6XdZUPfXUPCbS5AC8rz9DGyF" --net aleph-testnet
async function main() {
  const store = new DeploymentStore();
  let { net, env, contract, args } = parseCommandLineArgs();
  if (!net) throw new Error("network undefined, pass as --net");
  if (!env) env = "testnet";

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

  let factory: any;
  const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];
  if (contract == "asset_forwarder") {
    if (cargs.length != 4)
      throw new Error(
        `Pass contract args as --args "chain_id,router_chain_id,router_middleware_base,gateway"`
      );
    cargs[1] = Array.from(ethers.toUtf8Bytes(cargs[1]));
    factory = new AssetForwarder_factory(api, deployer);
  }

  if (contract == "token") {
    //❯ ts-node ./scripts/deploy.ts --contract "token" --args "Route,Route,18" --net aleph-testnet
    if (cargs.length != 3)
      throw new Error(`Pass contract args as --args "name,symbol,decimal"`);
    cargs.push("1000000000");
    factory = new Token_factory(api, deployer);
  }

  if (contract == "lp_token") {
    //❯ ts-node ./scripts/deploy.ts --contract "lp_token" --args "Route,Route,18" --net aleph-testnet
    if (cargs.length != 3)
      throw new Error(`Pass contract args as --args "name,symbol,decimal"`);
    factory = new LpToken_factory(api, deployer);
  }

  // ts-node ./scripts/deploy.ts --contract "message_handler" --args "5EbbMgLUKNYNjLeoYpwBDMRmeXCQMuUQpbfykvPiLo3mzCa1" --net aleph-testnet
  if (contract == "message_handler") {
    if (cargs.length != 1)
      throw new Error(`length != 1 or pass asset forwarder gateway"`);
    factory = new MessageHandler_factory(api, deployer);
  }

  const contractRaw = JSON.parse(
    fs.readFileSync(__dirname + `/../artifacts/${contract}.contract`, "utf8")
  );
  const contractAbi = new Abi(contractRaw);
  //@ts-ignore
  let { gasRequired } = await api.call.contractsApi.instantiate(
    //{ gasRequired }
    deployer.address,
    0,
    null,
    null,
    { Upload: contractAbi.info.source.wasm },
    contractAbi.constructors[0].toU8a(cargs),
    ""
  );

  //@ts-ignore
  const { address, result } = await factory.new(...cargs, {
    gasLimit: gasRequired,
  });
  const { block } = await api.rpc.chain.getBlock(result.blockHash);
  console.log(
    `[ ${contract.toUpperCase()} Contract Deployed With SS58 Address: `,
    address,
    ", HexAddress: ",
    ss558AccountIdToHexEncodedString(api, address),
    ", BlockNumber: ",
    block.header.number.toString(),
    " ]"
  );

  await store.store(env, network.id, contract, "", "", {
    address: address,
    txHash: result.txHash,
    blockHash: result.blockHash,
    blockNumber: block.header.number.toString(),
    creationTime: Date.now(),
  });

  process.exit(1);
}

main()
  .then(() => {})
  .catch((err) => {
    console.log(err);
  });
