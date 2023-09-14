import { DeploymentStore, ExtraTronWeb, parseCommandLineArgs } from "./utils/utils";
import * as fs from "fs-extra";
import * as path from "path";


// ts-node ./scripts/deployTron.ts --net "shasta" --env "testnet" --args 123,133q,12e
// ts-node ./scripts/deployTron.ts --args _wrappedNativeTokenAddress,_gatewayContract,_routerMiddlewareBase,_chainId
async function main() {
    console.log("Asset Forwarder Deployment Started:");
    const AssetForwarderAbi = await fs.readFile(path.join(__dirname, "../build/bindings/abi/AssetForwarder.abi"), "utf-8");
    const AssetForwarderBytecode = await fs.readFile(path.join(__dirname, "../build/bindings/bin/AssetForwarder.bin"), "utf-8");

    let { net, env, args } = parseCommandLineArgs(process.argv);
    if (!env) env = process.env.NETWORK;
    if (!net) net = "shasta";

    const store = new DeploymentStore();
    const etronWeb = new ExtraTronWeb(net);
    const cargs = args.split(",").map((a: any) => a.trim());

    //Deploy AssetForwarder
    const assetForwarderResponse = await etronWeb.deployWithParams(
        {
            feeLimit: 10000000000,
            userFeePercentage: 100,
            abi: AssetForwarderAbi,
            bytecode: AssetForwarderBytecode,
            name: "AssetForwarder",
        },
        cargs
    );

    console.log(`AssetForwarder: Impl Address: ${assetForwarderResponse.address}`);
    await store.store(
        env, etronWeb.chainId, "AssetForwarder", "", assetForwarderResponse.address
    )

}

main().then(() => {
    console.log("Asset Forwarder Contract Deployed!!");

}).catch(err => {
    console.log("Error: ", err);
})

