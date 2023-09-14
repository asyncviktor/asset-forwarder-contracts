import { DeploymentStore, ExtraTronWeb, parseCommandLineArgs } from "./utils/utils";
import * as fs from "fs-extra";
import * as path from "path";


// ts-node ./scripts/deployTron.ts --net "shasta" --env "testnet" --args TMc1HKuNbhBTEvKFHtetrpL6ixENLk85Yt,TDndvtHAf5HUv8RLpwbZUt8GSpg5CDhHbF,0x0000000000000000000000000000000000000000,0x0000000000000000000000000000000000000000,0x726f757465723134686a32746176713866706573647778786375343472747933686839307668756a7276636d73746c347a723374786d667677397330307a74766b,2494104990,50000
// ts-node ./scripts/deployTron.ts --args _wrappedNativeTokenAddress,_gatewayContract,_usdcAddress,_tokenMessenger,_routerMiddlewareBase,_chainId,_minGasThreshhold
async function main() {
    console.log("Asset Forwarder Deployment Started:");
    const AssetForwarderAbi = await fs.readFile(path.join(__dirname, "../build/bindings/abi/AssetForwarder.abi"), "utf-8");
    const AssetForwarderBytecode = await fs.readFile(path.join(__dirname, "../build/bindings/bin/AssetForwarder.bin"), "utf-8");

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

