
import { sleep } from "@routerprotocol/router-chain-sdk-ts";
import * as nearAPI from "near-api-js";
const ethers = require("ethers");


type RelayData = {
    amount: number;
    src_chain_id: string;
    deposit_id: number,
    dest_token: string,
    recipient: string,
    depositor: string,
    router_address: string,
}

type RelayDataWithMessage = {
    amount: number;
    src_chain_id: string;
    deposit_id: number,
    dest_token: string,
    recipient: string,
    depositor: string,
    router_address: string,
    message: string,
}


export async function irelay(account: nearAPI.Account, contract: string, token: string) { //request type 4
    const recipient = "f061c8fd009c4e94017b85de2b6ba4a3e843a32f07ec4f5fc49006efeda93c7c";
    let amount = 1000000000;
    const tokenInstance = new nearAPI.Contract(
        account,
        token,
        {
            changeMethods: ["ft_transfer_call", "owner_mint", "register"],
            viewMethods: ["ft_balance_of", "ft_total_supply", "is_registered"],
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
        await sleep(4000);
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


    //@ts-ignore
    const is_registered = await tokenInstance.is_registered({
        account: contract
    })
    if (!is_registered) {
        console.log("Registering Contract To Token Contract !!");
        // @ts-ignore if not registered then register it
        let tx = await tokenInstance.register(
            {
                account: contract,
            },
            300000000000000,
            1,
        );
        console.log(tx);
        await sleep(4000);
    }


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

export async function irelay_with_message(account: nearAPI.Account, contract: string, token: string) { //request type 5
    const recipient = "powxconsensus.testnet"; //contract interactor address
    let amount = 1000000000;
    const tokenInstance = new nearAPI.Contract(
        account,
        token,
        {
            changeMethods: ["ft_transfer_call", "owner_mint", "register"],
            viewMethods: ["ft_balance_of", "ft_total_supply", "is_registered"],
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
        await sleep(4000);
    }
    //@ts-ignore
    balance = await tokenInstance.ft_balance_of({
        account_id: account.accountId
    });

    console.log(`Token: Current Balance -- ${account.accountId} : ${balance} !!`);

    const forwarderAddress = "forwarder.testnet";
    const relayData: RelayDataWithMessage = {
        amount,
        src_chain_id: "0x3433313133000000000000000000000000000000000000000000000000000000",
        deposit_id: 0,
        dest_token: token,
        recipient: ethers.toUtf8Bytes(recipient),
        depositor: "0x1C609537a32630c054202e2B089B9Da268667C5D",
        router_address: ethers.toUtf8Bytes("router_address"),
        message: "0x"
    }
    const msg = get_irelay_with_message_payload(relayData, forwarderAddress);

    //@ts-ignore
    const is_registered = await tokenInstance.is_registered({
        account: contract
    })
    if (!is_registered) {
        console.log("Registering Contract To Token Contract !!");
        // @ts-ignore if not registered then register it
        let tx = await tokenInstance.register(
            {
                account: contract,
            },
            300000000000000,
            1,
        );
        console.log(tx);
        await sleep(4000);
    }

    console.log("IRelayWithMessage: Sending tx");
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



// --- ----- ---- utils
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
        4,
        [relayData.src_chain_id, relayData.deposit_id, relayData.dest_token, relayData.recipient, relayData.depositor, relayData.router_address],
        forwarderAddress
    ])
}

function get_irelay_with_message_payload(
    relayData: RelayDataWithMessage,
    forwarderAddress: string
) {
    const abiCoder = new ethers.AbiCoder();
    return abiCoder.encode([
        "uint256",
        "tuple(bytes32,uint256,string,bytes,bytes,bytes,bytes)",
        "string"
    ], [
        5,
        [relayData.src_chain_id, relayData.deposit_id, relayData.dest_token, relayData.recipient, relayData.depositor, relayData.router_address, relayData.message],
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


function get_msg_hash_with_message(
    relayData: RelayDataWithMessage,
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
        "bytes",
    ], [
        relayData.amount,
        relayData.src_chain_id,
        relayData.deposit_id,
        relayData.dest_token,
        relayData.recipient,
        relayData.depositor,
        contractAddress,
        relayData.message
    ])
    return ethers.keccak256(msg);
}

