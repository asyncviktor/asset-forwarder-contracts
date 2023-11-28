import fs from "fs-extra";
import dotenv from "dotenv";
import * as nearAPI from "near-api-js";
const { keyStores, KeyPair, connect } = nearAPI;
import BN from "bn.js";
import {
  DeploymentStore,
  NearHelper,
  getGateway,
  parseCommandLineArgs,
} from "./utils";
dotenv.config();

const homedir = require("os").homedir();
const CREDENTIALS_DIR = ".near-credentials";
const CREDENTIALS_PATH = require("path").join(homedir, CREDENTIALS_DIR);

//╰─ ts-node ./scripts/deploy.ts --args "testnet,router14hj2tavq8fpesdwxxcu44rty3hh90vhujrvcmstl4zr3txmfvw9s00ztvk,gateway-alpha-1.routerprotocolalpha.testnet"                          ─╯
export async function deploy() {
  try {
    const store = new DeploymentStore();
    let { net, env, args, contract } = parseCommandLineArgs(process.argv);
    if (!env) {
      if (!process.env.ROUTER_NETWORK)
        throw new Error(
          "Please add ROUTER_NETWORK to .env file, or pass --env 'testnet'"
        );
      env = process.env.ROUTER_NETWORK;
    }
    if (!net) {
      if (!process.env.NEAR_NETWORK)
        throw new Error(
          "Please add NEAR_NETWORK to .env file, mainnet or testnet"
        );
      net = process.env.NEAR_NETWORK;
    }

    const nearHelper = net ? new NearHelper(net) : new NearHelper();
    await nearHelper.connect();

    const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];
    if (!contract) contract = "asset_forwarder";
    if (
      contract != "asset_forwarder" &&
      contract != "token" &&
      contract != "message_handler"
    )
      throw new Error(
        "contract should be '--contract asset_forwarder' or '--contract token' or '--contract message_handler'"
      );

    if (contract == "asset_forwarder") {
      if (cargs.length != 3 && cargs.length != 2)
        throw new Error(
          `Pass contract args as --args "chain_id,router_middleware_base,gateway | Note: gateway is optional"`
        );
      if (cargs.length == 2) cargs.push(await getGateway());
      args = {
        chain_id: cargs[0],
        router_middleware_base: cargs[1],
        gateway: cargs[2],
        members: [nearHelper.signerAddress],
      };
    }

    if (contract == "token") {
      //❯ ts-node ./scripts/deploy.ts --contract "token" --args "Route,Route,18"
      if (cargs.length != 3)
        throw new Error(`Pass contract args as --args "name,symbol,decimals"`);
      args = {
        name: cargs[0],
        symbol: cargs[1],
        decimals: Number(cargs[2]),
        mint_to: nearHelper.signerAddress,
        supply: new BN(1000000000)
          .mul(new BN(10).pow(new BN(Number(cargs[2]))))
          .toString(),
        owner: nearHelper.signerAddress,
      };
    }

    if (contract == "message_handler") {
      // ts-node ./scripts/deploy.ts --contract "message_handler" --args "asset_forwarder1694710665700.powxconsensus.testnet"
      if (cargs.length) args = { gateway: cargs[0] };
      else {
        throw new Error("length != 1 or pass asset forwarder gateway");
      }
    }
    const account = await nearHelper.getAccount();

    const timestamp = Date.now();
    const contractKeyPair = nearAPI.KeyPair.fromRandom("ed25519");
    const contractAddress =
      contract + `_${timestamp}.` + nearHelper.signerAddress;
    await account.createAccount(
      contractAddress, // new account name
      contractKeyPair.getPublicKey(), // public key for new account
      new BN("50000000000000000000000000") // initial balance for new account in yoctoNEAR
    );
    const contractAccount = await nearHelper.nearConnection.account(
      contractAddress
    );
    await nearHelper.keyStore.setKey(env, contractAddress, contractKeyPair);

    console.log(`Deploying ${contract} started`);
    const C11 = await contractAccount.deployContract(
      fs.readFileSync(`${__dirname}/../artifacts/${contract}.wasm`)
    );
    console.log(C11);

    console.log(`${contract} deployment status: `, C11.status);
    console.log(`Deployed ${contract} to `, contractAddress);

    await store.store(env, cargs[0], contract, "", contractAddress);

    const contractInstance: any = new nearAPI.Contract(
      contractAccount,
      contractAddress,
      {
        changeMethods: ["new"],
        viewMethods: [],
      }
    );

    console.log(`Initializing ${contract} Contract Started!!`);
    await contractInstance.new({
      args,
      gas: 50000000000000,
    });
    console.log(`Initializing ${contract} Contract Ended!!`);
  } catch (e) {
    console.log(e);
  }
}

deploy();
