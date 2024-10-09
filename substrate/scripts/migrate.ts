import { ApiPromise, WsProvider, Keyring } from "@polkadot/api";
import AssetForwarder from "../types/contracts/asset_forwarder";
import Token from "../types/contracts/token";
import LpToken from "../types/contracts/lp_token";
import MessageHandler from "../types/contracts/message_handler";
import { getNetwork } from "./config/chain.config";
import { DeploymentStore, parseCommandLineArgs } from "./utils";

require("dotenv").config();

// cargo contract upload ./artifacts/asset_forwarder.contract --url wss://ws.test.azero.dev --suri //Alice --execute
// ts-node ./scripts/migrate.ts --contract "asset_forwarder" --address "5EgJT6VE2SgQRdEWA82bnR92mTidmS8RPjurQ4McEC4gwUUp" --net aleph-testnet --hash 0xa64d35ac80afce789e622326c8432079b036152a602d435f4142916ca3e75823
async function main() {
  const store = new DeploymentStore();
  let { net, contract, address, hash } = parseCommandLineArgs();
  if (!net) throw new Error("network undefined, pass as --net");

  if (!hash) {
    // Upload Code: cargo contract upload ./artifacts/dapp.contract --url wss://ws.test.azero.dev --suri //Alice --execute
    throw new Error(
      "For know pls upload code and pass as --hash, to upload : cargo contract upload ./artifacts/dapp.contract --url wss://ws.test.azero.dev --suri //Alice --execute"
    );
  }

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
  //   let factory: any;
  switch (contract) {
    case "asset_forwarder":
      instance = new AssetForwarder(address, deployer, api);
      break;
    case "token":
      instance = new Token(address, deployer, api);
      break;
    case "lp_token":
      instance = new LpToken(address, deployer, api);
      break;
    case "message_handler":
      instance = new MessageHandler(address, deployer, api);
      break;
  }

  //@ts-ignore
  const tx = await instance.tx.setCodeHash(hash);
  console.log(
    `Contract Upgraded | TxHash: `,
    tx.txHash,
    ", BlockHash: ",
    tx.blockHash
  );
  process.exit(1);
}

main()
  .then(() => {})
  .catch((err) => {
    console.log(err);
    process.exit(0);
  });
