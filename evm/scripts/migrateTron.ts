import {
  DeploymentStore,
  ExtraTronWeb,
  parseCommandLineArgs,
} from "./utils/utils";
import * as fs from "fs-extra";
import * as path from "path";

// ts-node ./scripts/migrateTron.ts --net "shasta" --env "testnet"  --proxy_addr  TFxp4uS6pBoTG9Ea5AmygTAfCkWaUZkY8a
async function main() {
  console.log("Asset Forwarder Deployment Started:");
  let { net, env, args, proxy, proxy_addr } = parseCommandLineArgs(
    process.argv,
  );
  if (!env) env = process.env.NETWORK;
  if (!net) net = "shasta";
  if (!proxy) proxy = "0";
  if (!proxy_addr) throw new Error("pass --proxy_addr");

  const store = new DeploymentStore();
  const etronWeb = new ExtraTronWeb(net);
  const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];

  const AssetForwarderJson = await fs.readJSON(
    path.join(__dirname, "../build/contracts/AssetForwarderUpgradeable.json"),
  );

  const upgradeResponse = await etronWeb.upgrade(
    {
      feeLimit: 15000_000_000,
      callValue: 0,
      userFeePercentage: 100,
      abi: AssetForwarderJson.abi,
      bytecode: AssetForwarderJson.bytecode,
      name: "AssetForwarder",
    },
    proxy_addr,
  );
  console.log("Gateway Contract: New Impl Address: ", upgradeResponse.impl);

  await store.store(
    env,
    etronWeb.chainId,
    "AssetForwarder",
    etronWeb.toHex(upgradeResponse.impl),
    etronWeb.toHex(proxy_addr),
  );
}

main()
  .then(() => {
    console.log("Asset Forwarder Contract Deployed!!");
  })
  .catch((err) => {
    console.log("Error: ", err);
  });
