import fs from "fs-extra";
import dotenv from "dotenv";
import * as nearAPI from "near-api-js";
import {
  DeploymentStore,
  NearHelper,
  Require,
  parseCommandLineArgs,
} from "./utils";
dotenv.config();

//╰─ ts-node ./scripts/migrate.ts --contract "asset_forwarder" --address "asset_forwarder_1700636588749.powxconsensus.testnet"                          ─╯
export async function migrate() {
  try {
    const store = new DeploymentStore();
    let { net, contract, address } = parseCommandLineArgs(process.argv);
    if (!net) {
      if (!process.env.NEAR_NETWORK)
        throw new Error(
          "Please add NEAR_NETWORK to .env file, mainnet or testnet"
        );
      net = process.env.NEAR_NETWORK;
    }
    Require(
      net == "testnet" || net == "mainnet",
      "net can be testnet or mainnet"
    );
    if (!contract) contract = "asset_forwarder";
    if (
      contract != "asset_forwarder" &&
      contract != "token" &&
      contract != "message_handler"
    )
      throw new Error(
        "contract should be '--contract asset_forwarder' or '--contract token' or '--contract message_handler'"
      );

    if (!address)
      throw new Error("provide contract account address as --address ...");

    const nearHelper = net ? new NearHelper(net) : new NearHelper();
    await nearHelper.connect();

    const contractAccount = await nearHelper.nearConnection.account(address);
    console.log(`[${address}]: ReDeployment ${contract} Started`);
    const C11 = await contractAccount.deployContract(
      fs.readFileSync(`${__dirname}/../artifacts/${contract}.wasm`)
    );
    console.log(`[${address}]: ${contract} deployment status: `, C11.status);
    console.log(`[${address}]: ReDeployed Completed For  ${contract}  `);

    const contractInstance: any = new nearAPI.Contract(
      contractAccount,
      address,
      {
        changeMethods: ["migrate"],
        viewMethods: [],
      }
    );

    console.log(`[${address}]: Migrating ${contract} Contract State Started!!`);
    await contractInstance.migrate({
      args: {},
      gas: 50000000000000,
    });
    console.log(`[${address}]: Migration ${contract} Contract Completed!!`);
  } catch (e) {
    console.log(e);
  }
}

migrate();
