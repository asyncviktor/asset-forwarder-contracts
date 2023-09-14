import dotenv from "dotenv";
const ethers = require("ethers");
import * as nearAPI from "near-api-js";
const { keyStores, KeyPair, connect } = nearAPI;
import { parseCommandLineArgs } from "./utils";
import { isend, isend_info_update, isend_with_message } from "./deposit.utils";
import { irelay, irelay_with_message } from "./irelay.utils";
dotenv.config();

const homedir = require("os").homedir();
const CREDENTIALS_DIR = ".near-credentials";
const CREDENTIALS_PATH = require("path").join(homedir, CREDENTIALS_DIR);

//near contract call-function as-transaction asset_forwarder1694710665700.powxconsensus.testnet storage_deposit json-args 100000000000000000000 prepaid-gas '30 TeraGas' attached-deposit '0 NEAR' sign-as powxconsensus.testnet network-config testnet sign-with-keychain send
export async function ifn() {
    try {
        let { net, env, contract, type, token, message_handler } = parseCommandLineArgs(process.argv);
        if (!env) {
            if (!process.env.ROUTER_NETWORK)
                throw new Error("Please add ROUTER_NETWORK to .env file, or pass --env 'testnet'");
            env = process.env.ROUTER_NETWORK;
        }
        const signerAddress = process.env.NEAR_SIGNER_ADDRESS;
        if (!signerAddress)
            throw new Error("Please add NEAR_SIGNER_ADDRESS to .env file");

        if (!net) net = "testnet";
        if (!contract) throw new Error("Please provide contract address as --contract ...addr")
        if (!token) throw new Error("Please provide token address as --contract ...token")
        if (!type) throw new Error("Please provide type --type ...type, can be `irelay, ireceive, isend`")

        const myKeyStore = new keyStores.UnencryptedFileSystemKeyStore(
            CREDENTIALS_PATH
        );
        if ((await myKeyStore.getKey(env, signerAddress)) == null) {
            const privateKey = process.env.NEAR_PRIVATE_KEY;
            if (!privateKey) {
                throw new Error("Please add NEAR_PRIVATE_KEY to .env file");
            }
            // creates a public / private key pair using the provided private key
            const keyPair = KeyPair.fromString(privateKey);
            // adds the keyPair you created to keyStore
            await myKeyStore.setKey(env, signerAddress, keyPair);
        }

        const connectionConfig = {
            networkId: env,
            keyStore: myKeyStore, // first create a key store
            nodeUrl: `https://rpc.${env}.near.org`,
            walletUrl: `https://wallet.${env}.near.org`,
            helperUrl: `https://helper.${env}.near.org`,
            explorerUrl: `https://explorer.${env}.near.org`,
        };
        //@ts-ignore
        const nearConnection = await connect(connectionConfig);
        const account = await nearConnection.account(signerAddress);


        switch (type) {
            //NOTE: ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --type "isend"
            case "isend":
                await isend(account, contract, token);
                break;
            //NOTE: ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --type "isend_with_message"
            case "isend_with_message":
                await isend_with_message(account, contract, token);
                break;
            //NOTE: ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --type "isend_info_update"
            case "isend_info_update":
                await isend_info_update(account, contract, token);
                break;
            //NOTE: ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --type "irelay"
            case "irelay":
                await irelay(account, contract, token);
                break;
            //NOTE: ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --message_handler "message_handler1694711499833.powxconsensus.testnet" --type "irelay_with_messsage"
            case "irelay_with_messsage":
                if (!message_handler) throw new Error("Please provide type --message_handler ...message_handler1694711499833.powxconsensus.testnet, can be `message_handler`")
                await irelay_with_message(account, contract, token, message_handler);
                break;
            case "ireceive":
                const gatewayInstance: any = new nearAPI.Contract(
                    account,
                    contract,
                    {
                        changeMethods: ["i_receive"],
                        viewMethods: [],
                    }
                );
                break;
        }
    } catch (e) {
        console.log(e);
    }
}

ifn();


async function sleep(ms = 5000): Promise<any> {
    new Promise((resolve, reject) => {
        setTimeout(() => {
            resolve(true);
        }, ms)
    })
}



async function get_isend_payload() { }


export async function register_if_not_registered(tokenInstance: nearAPI.Contract, accounts: string[]) {
    await Promise.all(accounts.map(async account => {
        //@ts-ignore
        const is_registered = await tokenInstance.is_registered({
            account
        })
        if (!is_registered) {
            console.log("Registering Contract To Token Contract !!");
            // @ts-ignore if not registered then register it
            let tx = await tokenInstance.register(
                {
                    account,
                },
                300000000000000,
                1,
            );
            console.log(tx);
            await sleep(4000);
        }
    }))
}