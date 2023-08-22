import { DeploymentStore, ExtraTronWeb, parseCommandLineArgs } from "./utils/utils";
import { ethers } from "ethers";
import * as  e20abi from "./abi/erc20.json";
require("dotenv").config();

async function main() {
    //ts-node ./scripts/approve.ts --token 0x5425890298aed601595a70AB815c96711a31Bc65 --amount 10 --spender 0x66B7bAbD92B2C741a3bc9720d5701712fb74C792 --rpc_url "https://avalanche-fuji.infura.io/v3/4965c28631d8411da23cf572632defd7"
    let { token, amount, spender, private_key, rpc_url } = parseCommandLineArgs(process.argv);
    if (!token) throw new Error("token not provided, provide as --token='...'");
    if (!rpc_url) throw new Error("rpc_url not provided, provide as --rpc_url='...'");
    if (!spender) throw new Error("spender not provided, provide as --spender='...'");
    if (!private_key && !process.env.PRIVATE_KEY) throw new Error("privateKey not provided, provide as --private_key='...' or add it in .env as PRIVATE_KEY='...'");
    if (!amount || ethers.toBigInt(amount) <= 0) throw new Error("amount not provided [provide as --amount=''] or invalid amount");

    const provider = new ethers.JsonRpcProvider(rpc_url);
    const signer = new ethers.Wallet(private_key ? private_key : process.env.PRIVATE_KEY, provider);
    const tokenInstance = new ethers.Contract(token, e20abi, signer);
    const tx = await tokenInstance.approve(spender, amount)
    console.log("Approve tx sent, tx_hash: ", tx.hash);
}

main().then(() => {

}).catch(console.log)