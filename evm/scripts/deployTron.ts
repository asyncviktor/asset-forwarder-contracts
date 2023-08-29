import { DeploymentStore, ExtraTronWeb, parseCommandLineArgs } from "./utils/utils";
import * as fs from "fs-extra";
import * as path from "path";


// ts-node ./scripts/deployTron.ts --net "shasta" --env "testnet" --args TMc1HKuNbhBTEvKFHtetrpL6ixENLk85Yt,TDndvtHAf5HUv8RLpwbZUt8GSpg5CDhHbF,0x0000000000000000000000000000000000000000,0x0000000000000000000000000000000000000000,0x726f757465723134686a32746176713866706573647778786375343472747933686839307668756a7276636d73746c347a723374786d667677397330307a74766b,2494104990,50000
// ts-node ./scripts/deployTron.ts --args _wrappedNativeTokenAddress,_gatewayContract,_usdcAddress,_tokenMessenger,_routerMiddlewareBase,_chainId,_minGasThreshhold
async function main() {
    console.log("Trustless Voyager Deployment Started:");
    const VoyagerAbi = await fs.readFile(path.join(__dirname, "../build/bindings/abi/Voyager.abi"), "utf-8");
    const VoyagerBytecode = await fs.readFile(path.join(__dirname, "../build/bindings/bin/Voyager.bin"), "utf-8");

    let { net, env, args } = parseCommandLineArgs(process.argv);
    if (!env) env = process.env.NETWORK;
    if (!net) net = "shasta";

    const store = new DeploymentStore();
    const etronWeb = new ExtraTronWeb(net);
    const cargs = args ? args.split(",").map((a: any) => a.trim()) : [];

    //Deploy Voyager
    const voyagerResponse = await etronWeb.deployWithParams(
        {
            feeLimit: 10000000000,
            userFeePercentage: 100,
            abi: VoyagerAbi,
            bytecode: VoyagerBytecode,
            name: "Voyager",
        },
        cargs
    );

    console.log(`Voyager: Impl Address: ${voyagerResponse.address}`);
    await store.store(
        env, etronWeb.chainId, "TrustlessVoyager", "", voyagerResponse.address
    )
}

main().then(() => {
    console.log("Voyager Contract Deployed!!");

}).catch(err => {
    console.log("Error: ", err);
})

