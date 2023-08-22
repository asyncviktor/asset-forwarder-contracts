import { DeploymentStore, ExtraTronWeb, parseCommandLineArgs } from "./utils/utils";
import * as fs from "fs-extra";
import * as path from "path";


// ts-node ./scripts/deployTron.ts --net "shasta" --env "testnet" --args 123,133q,12e
// ts-node ./scripts/deployTron.ts --args _wrappedNativeTokenAddress,_gatewayContract,_routerMiddlewareBase,_chainId
async function main() {
    console.log("Trustless Voyager Deployment Started:");
    const VoyagerAbi = await fs.readFile(path.join(__dirname, "../build/bindings/abi/Voyager.abi"), "utf-8");
    const VoyagerBytecode = await fs.readFile(path.join(__dirname, "../build/bindings/bin/Voyager.bin"), "utf-8");

    let { net, env, args } = parseCommandLineArgs(process.argv);
    if (!env) env = process.env.NETWORK;
    if (!net) net = "shasta";

    const store = new DeploymentStore();
    const etronWeb = new ExtraTronWeb(net);
    const cargs = args.split(",").map((a: any) => a.trim());

    //Deploy Voyager
    const voyagerResponse = await etronWeb.deployWithParams(
        {
            feeLimit: 10000000000,
            userFeePercentage: 100,
            abi: VoyagerAbi,
            bytecode: VoyagerBytecode,
            name: "TrustlessVoyager",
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

