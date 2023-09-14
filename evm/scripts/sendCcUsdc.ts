import { parseCommandLineArgs } from "./utils/utils";
import { ethers } from "ethers";
import axios from "axios";
import * as fs from "fs-extra";
import * as path from "path";
import * as  tabi from "./abi/transmitter.json";
import * as  eabi from "./abi/erc20.json";
import { idDetails } from "./utils/usdc.config";
require("dotenv").config();

async function main() {
    //ts-node ./scripts/sendCcUsdc.ts --remote_rpc_url "https://goerli.infura.io/v3/0697d0f434714dcbbabb42754694a199" --src_rpc_url "https://avalanche-fuji.infura.io/v3/4965c28631d8411da23cf572632defd7" --src_assetForwarder "0x66B7bAbD92B2C741a3bc9720d5701712fb74C792" --recipient "0x4E27128CdEF7a3CFFdF800BE3Be6EE74639CB639" --dst_chain_id "0x3500000000000000000000000000000000000000000000000000000000000000" --amount 10
    let { src_assetForwarder, amount, recipient, private_key, remote_rpc_url, src_rpc_url, dst_chain_id } = parseCommandLineArgs(process.argv);
    if (!src_assetForwarder) throw new Error("src_assetForwarder not provided, provide as --src_assetForwarder='...'");

    if (!dst_chain_id) throw new Error("dst_chain_id bytes not provided,, provide as --dst_chain_id='...'");
    if (!remote_rpc_url) throw new Error("remote_rpc_url not provided, provide as --remote_rpc_url='...'");
    if (!src_rpc_url) throw new Error("src_rpc_url not provided, provide as --src_rpc_url='...'");
    if (!recipient) throw new Error("recipient not provided, provide as --recipient='...'");
    if (!private_key && !process.env.PRIVATE_KEY) throw new Error("privateKey not provided, provide as --private_key='...' or add it in .env as PRIVATE_KEY='...'");
    // if (!amount || ethers.toBigInt(amount) <= 0) throw new Error("amount not provided [provide as --amount=''] or invalid amount");

    console.log("Starting Sending iDepositUSDC...");

    const AssetForwarderAbi = await fs.readFile(path.join(__dirname, "../build/bindings/abi/AssetForwarder.abi"), "utf-8");
    const srcProvider = new ethers.providers.JsonRpcProvider(src_rpc_url);
    const remoteProvider = new ethers.providers.JsonRpcProvider(remote_rpc_url);

    const srcSigner = new ethers.Wallet(private_key ? private_key : process.env.PRIVATE_KEY, srcProvider);
    const remoteSigner = new ethers.Wallet(private_key ? private_key : process.env.PRIVATE_KEY, remoteProvider);

    const srcAssetForwarderInstance = new ethers.Contract(src_assetForwarder, AssetForwarderAbi, srcSigner);
    const usdc = await srcAssetForwarderInstance.usdc();

    //check for allowance
    // const e20Instance = new ethers.Contract(usdc, eabi, srcSigner);
    // const allowance = await e20Instance.allowance(srcSigner.address, src_assetForwarder);
    // if (ethers.toBigInt(allowance) < ethers.toBigInt(amount)) throw new Error(`Allowance < amount : Allowance: ${ethers.toBigInt(allowance).toString()} ::--:: Try Running: ts-node ./scripts/approve.ts --token ${usdc} --amount ${ethers.toBigInt(amount) - ethers.toBigInt(allowance)} --spender ${src_assetForwarder} --rpc_url ${src_rpc_url} --private_key ...`)

    // const src_tx = await srcAssetForwarderInstance.iDepositUSDC(0, dst_chain_id, recipient, amount);
    const src_tx = {
        hash: "0x4f056817f53d24a38e6e99fd163efdfdac2e6d41af0014dca9a7ed56424e9a72"
    }
    // console.log("iDepositUSDC: tx_hash: ", src_tx.hash);


    let txReceipt;//: ethers.TransactionReceipt;
    await new Promise((resolve, reject) => {
        setInterval(() => {
            (async () => {
                txReceipt = await srcProvider.getTransactionReceipt(src_tx.hash);
                if (txReceipt) resolve(txReceipt);
            })()
        }, 5000);
    });

    const eventTopic = ethers.utils.id('MessageSent(bytes)')
    if (txReceipt) {
        const log = txReceipt.logs.find((l: any) => l.topics[0] === eventTopic)
        if (log) {
            const abi = new ethers.utils.AbiCoder();
            const messageBytes = abi.decode(['bytes'], log.data)[0]
            const messageHash = ethers.utils.keccak256(messageBytes);
            console.log("Waiting for attestion status!!");
            let attestationResponse = { status: 'pending', attestation: "" };
            while (attestationResponse.status != 'complete') {
                const response = await axios.get(`https://iris-api-sandbox.circle.com/attestations/${messageHash}`);
                attestationResponse = response.data;
                await new Promise(r => setTimeout(r, 2000));
            }
            const remote_transmitter = new ethers.Contract(idDetails[dst_chain_id].messageTransmitter, tabi, remoteSigner);
            const tx = await remote_transmitter.receiveMessage(messageBytes, attestationResponse.attestation)
            console.log("receiveMessage: tx_hash: ", tx.hash);
        }
    }
}

main().then(() => {

}).catch(console.log)