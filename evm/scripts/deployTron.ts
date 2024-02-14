import {
  DeploymentStore,
  ExtraTronWeb,
  parseCommandLineArgs,
} from "./utils/utils";
import * as fs from "fs-extra";
import * as path from "path";

// ts-node ./scripts/deployTron.ts --net "nile" --env "alpha" --args TKnsRpwVUduvGk7NqE8Xr6UCsuSs4r3uAS,TJKaR9z8S2rwoa9ebnzxSX4KeEfkS5QVKL,0x0000000000000000000000000000000000000000,0x0000000000000000000000000000000000000000,0x726F75746572313266796B6D327868673563657332766D6634713261656D3863393538657876337630776D7672737061387A75637264776A6564736A6E6E787A74,50000
// ts-node ./scripts/deployTron.ts --net "shasta" --env "testnet" --args TMaytdK1v1D1Z2kYh2oXVsRzd7JA75Lx33,0x5b9b33c581eca950dbce418c4dc346fec5c4c033,0x0000000000000000000000000000000000000000,0x0000000000000000000000000000000000000000,0x726F75746572313266796B6D327868673563657332766D6634713261656D3863393538657876337630776D7672737061387A75637264776A6564736A6E6E787A74,2494104990,50000
// ts-node ./scripts/deployTron.ts --args _wrappedNativeTokenAddress,_gatewayContract,_usdcAddress,_tokenMessenger,_routerMiddlewareBase,_chainId,_minGasThreshhold --proxy 1
async function main() {
  console.log("Asset Forwarder Deployment Started:");
  let { net, env, args, proxy } = parseCommandLineArgs(process.argv);
  if (!env) env = process.env.NETWORK;
  if (!net) net = "shasta";
  if (!proxy) proxy = "0";

  const store = new DeploymentStore();
  const etronWeb = new ExtraTronWeb(net);
  const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];

  //Deploy AssetForwarder
  let AssetForwarderJson: any,
    assetForwarderResponse: any,
    implAddress: any = "",
    proxyAddress: any = "";

  switch (proxy.toLowerCase()) {
    case "0":
    case "no":
      AssetForwarderJson = await fs.readJSON(
        path.join(__dirname, "../build/contracts/AssetForwarder.json"),
      );
      assetForwarderResponse = await etronWeb.deployWithParams(
        {
          feeLimit: 10000000000,
          userFeePercentage: 100,
          abi: AssetForwarderJson.abi,
          bytecode: AssetForwarderJson.bytecode,
          name: "AssetForwarder",
        },
        cargs,
      );
      console.log(
        `AssetForwarder: Impl Address: ${etronWeb.toHex(
          assetForwarderResponse.address,
        )}`,
      );
      proxyAddress = etronWeb.toHex(assetForwarderResponse.address);
      break;
    case "1":
    case "yes":
      AssetForwarderJson = await fs.readJSON(
        path.join(
          __dirname,
          "../build/contracts/AssetForwarderUpgradeable.json",
        ),
      );
      assetForwarderResponse = await etronWeb.deployWithParams(
        {
          feeLimit: 10000000000,
          userFeePercentage: 100,
          abi: AssetForwarderJson.abi,
          bytecode: AssetForwarderJson.bytecode,
          name: "AssetForwarder",
        },
        cargs,
      );
      console.log(
        "AssetForwarder Contract: Proxy Contract:  ",
        assetForwarderResponse.proxy,
        ", Impl Address: ",
        assetForwarderResponse.impl,
      );
      implAddress = etronWeb.toHex(assetForwarderResponse.impl);
      proxyAddress = etronWeb.toHex(assetForwarderResponse.proxy);
      break;
  }

  await store.store(
    env,
    etronWeb.chainId,
    "AssetForwarder",
    implAddress,
    proxyAddress,
  );
}

main()
  .then(() => {
    console.log("Asset Forwarder Contract Deployed!!");
  })
  .catch((err) => {
    console.log("Error: ", err);
  });
