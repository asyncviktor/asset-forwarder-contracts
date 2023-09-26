import {
  DeploymentStore,
  ExtraTronWeb,
  parseCommandLineArgs,
} from "./utils/utils";
import * as fs from "fs-extra";
import * as path from "path";

// ts-node ./scripts/deployTron.ts --net "shasta" --env "testnet" --args TMaytdK1v1D1Z2kYh2oXVsRzd7JA75Lx33,TJsFXzriKEuZKhajSVaZn2X37SgtiuUMbg,0x0000000000000000000000000000000000000000,0x0000000000000000000000000000000000000000,0x726f757465723134686a32746176713866706573647778786375343472747933686839307668756a7276636d73746c347a723374786d667677397330307a74766b,2494104990,50000
// ts-node ./scripts/deployTron.ts --args _wrappedNativeTokenAddress,_gatewayContract,_usdcAddress,_tokenMessenger,_routerMiddlewareBase,_chainId,_minGasThreshhold
async function main() {
  console.log("Asset Forwarder Deployment Started:");
  const AssetForwarderJson = await fs.readJSON(
    path.join(__dirname, "../build/contracts/AssetForwarder.json")
  );

  let { net, env, args } = parseCommandLineArgs(process.argv);
  if (!env) env = process.env.NETWORK;
  if (!net) net = "shasta";

  const store = new DeploymentStore();
  const etronWeb = new ExtraTronWeb(net);
  const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];

  //Deploy AssetForwarder
  const assetForwarderResponse = await etronWeb.deployWithParams(
    {
      feeLimit: 10000000000,
      userFeePercentage: 100,
      abi: AssetForwarderJson.abi,
      bytecode: AssetForwarderJson.bytecode,
      name: "AssetForwarder",
    },
    cargs
  );

  console.log(
    `AssetForwarder: Impl Address: ${etronWeb.toHex(
      assetForwarderResponse.address
    )}`
  );
  await store.store(
    env,
    etronWeb.chainId,
    "AssetForwarder",
    "",
    etronWeb.toHex(assetForwarderResponse.address)
  );
}

main()
  .then(() => {
    console.log("Asset Forwarder Contract Deployed!!");
  })
  .catch((err) => {
    console.log("Error: ", err);
  });
