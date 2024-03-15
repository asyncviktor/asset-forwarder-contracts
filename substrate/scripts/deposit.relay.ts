import dotenv from "dotenv";
import {
  parseCommandLineArgs,
  ss558AccountIdFromHexEncodedString,
} from "./utils";
import { isend, isend_info_update, isend_with_message } from "./deposit.utils";
import Keyring from "@polkadot/keyring";
import { WsProvider } from "@polkadot/rpc-provider";
import { ApiPromise } from "@polkadot/api";
import { getNetwork } from "./config/chain.config";
import Token from "../types/contracts/token";
import { KeyringPair } from "@polkadot/keyring/types";
import { irelay, irelay_with_message } from "./irelay.utils";
// import { irelay } from "./irelay.utils";

dotenv.config();

export async function ifn() {
  try {
    let { net, env, contract, type, token, message_handler, balance_of } =
      parseCommandLineArgs();
    if (!env) env = "testnet";
    if (!net) throw new Error("network undefined, pass as --net");

    if (!contract)
      throw new Error("Please provide contract address as --contract ...addr");
    if (!token)
      throw new Error("Please provide token address as --contract ...token");
    if (!type)
      throw new Error(
        "Please provide type --type ...type, can be `irelay, ireceive, isend`"
      );

    const network = getNetwork(net);
    if (!network) throw new Error("Invalid Network!!");

    const keyring = new Keyring({ type: network.type });
    const wsProvider = new WsProvider(network.rpcs[0]);
    const api = await ApiPromise.create({ provider: wsProvider });
    //   const deployer = keyring.addFromUri(process.env.PRIVATE_KEY);
    const deployer = keyring.addFromMnemonic(process.env.MNEMONIC);

    switch (type) {
      //NOTE: ts-node ./scripts/deposit.relay.ts --contract "5DSkat1TQZyWzBd5C6p3cu6Ki7VNTJZKWvb3sHAWw4VvRmmx" --token "5FuMVESejSt1qrTLmhNJWa5r3PZroDkgKcQoPbHL9tRVcA7G" --type "isend" --net aleph-testnet
      case "isend":
        await isend(deployer, api, contract, token);
        break;
      //NOTE: ts-node ./scripts/deposit.relay.ts --contract "5DSkat1TQZyWzBd5C6p3cu6Ki7VNTJZKWvb3sHAWw4VvRmmx" --token "5FuMVESejSt1qrTLmhNJWa5r3PZroDkgKcQoPbHL9tRVcA7G" --type "isend_with_message" --net aleph-testnet
      case "isend_with_message":
        await isend_with_message(deployer, api, contract, token);
        break;
      //NOTE: ts-node ./scripts/deposit.relay.ts --contract "5DSkat1TQZyWzBd5C6p3cu6Ki7VNTJZKWvb3sHAWw4VvRmmx" --token "5FuMVESejSt1qrTLmhNJWa5r3PZroDkgKcQoPbHL9tRVcA7G" --type "isend_info_update" --net aleph-testnet
      case "isend_info_update":
        await isend_info_update(deployer, api, contract, token);
        break;
      //NOTE: ts-node ./scripts/deposit.relay.ts --contract "5DSkat1TQZyWzBd5C6p3cu6Ki7VNTJZKWvb3sHAWw4VvRmmx" --token "5FuMVESejSt1qrTLmhNJWa5r3PZroDkgKcQoPbHL9tRVcA7G" --type "irelay" --net aleph-testnet
      case "irelay":
        await irelay(deployer, api, contract, token);
        break;
      // NOTE: ts-node ./scripts/deposit.relay.ts --contract "5DSkat1TQZyWzBd5C6p3cu6Ki7VNTJZKWvb3sHAWw4VvRmmx" --token "5FuMVESejSt1qrTLmhNJWa5r3PZroDkgKcQoPbHL9tRVcA7G" --message_handler "5EJQJFYJK6WxixZdRSMgYkxTqgEwdbpUNDc4uZXeGKzTuMWG" --type "irelay_with_message" --net aleph-testnet
      case "irelay_with_message":
        if (!message_handler)
          throw new Error(
            "Please provide type --message_handler ...message_handler1694711499833.powxconsensus.testnet, can be `message_handler`"
          );
        await irelay_with_message(
          deployer,
          api,
          contract,
          token,
          message_handler
        );
        break;
      //NOTE: ts-node ./scripts/deposit.relay.ts --contract "5DSkat1TQZyWzBd5C6p3cu6Ki7VNTJZKWvb3sHAWw4VvRmmx" --token "5FuMVESejSt1qrTLmhNJWa5r3PZroDkgKcQoPbHL9tRVcA7G"  --balance_of "5FuMVESejSt1qrTLmhNJWa5r3PZroDkgKcQoPbHL9tRVcA7G" --type "fetch_balance" --net aleph-testnet
      case "fetch_balance":
        await fetch_balance(
          deployer,
          api,
          contract,
          token,
          balance_of ? balance_of : deployer.address
        );
        break;
      case "ireceive":
        break;
    }
  } catch (e) {
    console.log(e);
  }
  process.exit(1);
}

ifn();

async function sleep(ms = 5000): Promise<any> {
  new Promise((resolve, reject) => {
    setTimeout(() => {
      resolve(true);
    }, ms);
  });
}

export async function increaseAllowanceIfNotThere(
  account: KeyringPair,
  api: ApiPromise,
  spender: string,
  token: string,
  amount: number | string
) {
  const tokenInstance = new Token(token, account, api);
  let balance = await tokenInstance.query.balanceOf(account.address);
  if (BigInt(balance.value.unwrap().toString()) < BigInt(amount)) {
    throw new Error(
      `Warning: Balance < Amount -- ${account.address} : ${balance}`
    );
  }

  console.log(
    `Token: Current Balance -- ${account.address} : ${balance.value
      .unwrap()
      .toString()} !!`
  );
  const res = await tokenInstance.query.allowance(account.address, spender);
  if (res.value.unwrap().toString() < amount.toString()) {
    console.log(
      `|| Approving Spender: ${spender}, Owner: ${account.address}, Ammount: ${amount} ||`
    );
    let tx = await tokenInstance.tx.approve(spender, amount);
    console.log(
      `Approved Asset Forwarder, TxHash: `,
      tx.result.txHash.toHuman()
    );
  }
}

export async function fetch_balance(
  account: KeyringPair,
  api: ApiPromise,
  contract: string,
  token: string,
  balance_of: string
) {
  const tokenInstance = new Token(token, account, api);

  console.log(
    "ASSET FORWARDER BALANCE:  ",
    (await tokenInstance.query.balanceOf(contract)).value.ok.toString()
  );
  console.log(
    "Depositor Balance:  ",
    (await tokenInstance.query.balanceOf(balance_of)).value.ok.toString()
  );
}
