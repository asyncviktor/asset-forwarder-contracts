import dotenv from "dotenv";
const ethers = require("ethers");
import * as nearAPI from "near-api-js";
const { keyStores, KeyPair, connect } = nearAPI;
import { parseCommandLineArgs } from "./utils";
dotenv.config();

const homedir = require("os").homedir();
const CREDENTIALS_DIR = ".near-credentials";
const CREDENTIALS_PATH = require("path").join(homedir, CREDENTIALS_DIR);

//near contract call-function as-transaction trustless_voyager1691495884396.powxconsensus.testnet storage_deposit json-args 100000000000000000000 prepaid-gas '30 TeraGas' attached-deposit '0 NEAR' sign-as powxconsensus.testnet network-config testnet sign-with-keychain send
export async function ifn() {
    try {
        //ts-node ./scripts/deposit.relay.ts --contract "trustless_voyager1691495884396.powxconsensus.testnet" --token "token1691496540746.powxconsensus.testnet" --type "isend"
        let { net, env, contract, type, token } = parseCommandLineArgs(process.argv);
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
            case "isend":
                {
                    let amount = 1000000000;
                    let dest_amount = 100000000;
                    const tokenInstance = new nearAPI.Contract(
                        account,
                        token,
                        {
                            changeMethods: ["ft_transfer_call", "owner_mint", "register"],
                            viewMethods: ["ft_balance_of", "ft_total_supply"],
                        }
                    );

                    //@ts-ignore
                    let balance = await tokenInstance.ft_balance_of({
                        account_id: account.accountId
                    });

                    if (balance < amount) {
                        console.log(`Warning: Balance < Amount -- ${account.accountId} : ${balance}, Please waiting minting for you`);
                        //@ts-ignore
                        const tx = await tokenInstance.owner_mint({
                            account: account.accountId,
                            amount: amount.toString()
                        })
                        await sleep();
                    } else
                        //@ts-ignore
                        balance = await tokenInstance.ft_balance_of({
                            account_id: account.accountId
                        });

                    console.log(`Token: Current Balance -- ${account.accountId} : ${balance} !!`);

                    const abiCoder = new ethers.AbiCoder();
                    const msg = abiCoder.encode([
                        "uint256",
                        "uint256",
                        "bytes32",
                        "bytes",
                        "string",
                        "uint256"
                    ], [
                        1, // request-type
                        1, // partner_id
                        "0x3433313133000000000000000000000000000000000000000000000000000000", // chain_id_bytes
                        "0x1C609537a32630c054202e2B089B9Da268667C5D", // recipient
                        token, //token
                        dest_amount,
                    ])

                    //@ts-ignore if not registered then register it
                    // let tx = await tokenInstance.register(
                    //     {
                    //         account: contract,
                    //     },
                    //     300000000000000,
                    //     1,
                    // );
                    // console.log(tx);

                    console.log("ISend: Sending tx");
                    //@ts-ignore
                    const tx = await tokenInstance.ft_transfer_call(
                        {
                            receiver_id: contract,
                            msg,
                            amount: amount.toString()
                        },
                        300000000000000,
                        1,
                    );
                    console.log(tx);
                }
                break;
            case "irelay": {
                const recipient = "f061c8fd009c4e94017b85de2b6ba4a3e843a32f07ec4f5fc49006efeda93c7c";
                let amount = 1000000000;
                const tokenInstance = new nearAPI.Contract(
                    account,
                    token,
                    {
                        changeMethods: ["ft_transfer_call", "owner_mint", "register"],
                        viewMethods: ["ft_balance_of", "ft_total_supply"],
                    }
                );

                //@ts-ignore
                let balance = await tokenInstance.ft_balance_of({
                    account_id: account.accountId
                });

                if (balance < amount) {
                    console.log(`Warning: Balance < Amount -- ${account.accountId} : ${balance}, Please waiting minting for you`);
                    //@ts-ignore
                    const tx = await tokenInstance.owner_mint({
                        account: account.accountId,
                        amount: amount.toString()
                    })
                    await sleep();
                }
                //@ts-ignore
                balance = await tokenInstance.ft_balance_of({
                    account_id: account.accountId
                });

                console.log(`Token: Current Balance -- ${account.accountId} : ${balance} !!`);

                const forwarderAddress = "forwarder.testnet";
                const relayData: RelayData = {
                    amount,
                    src_chain_id: "0x3433313133000000000000000000000000000000000000000000000000000000",
                    deposit_id: 0,
                    dest_token: token,
                    recipient: ethers.toUtf8Bytes("powxconsensus.testnet"),
                    depositor: "0x1C609537a32630c054202e2B089B9Da268667C5D",
                    router_address: ethers.toUtf8Bytes("router_address"),
                }
                const msg = get_irelay_payload(relayData, forwarderAddress);

                //@ts-ignore if not registered then register it
                // let tx = await tokenInstance.register(
                //     {
                //         account: contract,
                //     },
                //     300000000000000,
                //     1,
                // );
                // console.log(tx);


                // const msg_hash = get_msg_hash(relayData, ethers.toUtf8Bytes(contract));
                // console.log(msg_hash);

                // const hexBytes = msg_hash.slice(2);
                // const byteArray: number[] = [];
                // for (let i = 0; i < hexBytes.length; i += 2) {
                //     const byte = parseInt(hexBytes.slice(i, i + 2), 16);
                //     byteArray.push(byte);
                // }
                // console.log(byteArray);

                //[221,193,33,118,72,39,37,212,36,235,77,150,130,119,237,60,188,34,106,182,250,123,23,59,220,154,150,68,1,112,191,236]

                console.log("IRelay: Sending tx");
                //@ts-ignore
                const tx = await tokenInstance.ft_transfer_call(
                    {
                        receiver_id: contract,
                        msg,
                        amount: amount.toString()
                    },
                    300000000000000,
                    1,
                );
                console.log(tx);
            }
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


type RelayData = {
    amount: number;
    src_chain_id: string;
    deposit_id: number,
    dest_token: string,
    recipient: string,
    depositor: string,
    router_address: string,
}

async function get_isend_payload() { }

function get_irelay_payload(
    relayData: RelayData,
    forwarderAddress: string
) {
    const abiCoder = new ethers.AbiCoder();
    return abiCoder.encode([
        "uint256",
        "tuple(bytes32,uint256,string,bytes,bytes,bytes)",
        "string"
    ], [
        2,
        [relayData.src_chain_id, relayData.deposit_id, relayData.dest_token, relayData.recipient, relayData.depositor, relayData.router_address],
        forwarderAddress
    ])
}



function get_msg_hash(
    relayData: RelayData,
    contractAddress: string
) {
    const abiCoder = new ethers.AbiCoder();
    const msg = abiCoder.encode([
        "uint256",
        "bytes32",
        "uint256",
        "string",
        "bytes",
        "bytes",
        "bytes",
    ], [
        relayData.amount,
        relayData.src_chain_id,
        relayData.deposit_id,
        relayData.dest_token,
        relayData.recipient,
        relayData.depositor,
        contractAddress
    ])
    return ethers.keccak256(msg);
}

