
import { sleep } from "@routerprotocol/router-chain-sdk-ts";
import * as nearAPI from "near-api-js";
import { register_if_not_registered } from "./deposit.relay";
const ethers = require("ethers");
import assert from "assert";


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
    const recipient = "powxconsensus.testnet";
    let amount = 1000000000;
    const tokenInstance = new nearAPI.Contract(
        account,
        token,
        {
            changeMethods: ["ft_transfer_call", "owner_mint", "register", "is_registered"],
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

    await register_if_not_registered(tokenInstance, [recipient, contract]);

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


    //@ts-ignore
    let recipient_before_balance = await tokenInstance.ft_balance_of({
        account_id: recipient
    });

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

    await sleep(5000);
    //@ts-ignore
    let recipient_after_balance = await tokenInstance.ft_balance_of({
        account_id: recipient
    });
    // transferred from same to same account
    assert(BigInt(recipient_before_balance) == BigInt(recipient_after_balance), "contract_before_balance+amount != contract_after_balance");

}

export async function irelay_with_message(account: nearAPI.Account, contract: string, token: string, interactor: string) { //request type 5
    let amount = 1000000000;
    const abiCoder = new ethers.AbiCoder();

    const interactorInstance = new nearAPI.Contract(
        account,
        interactor,
        {
            changeMethods: [],
            viewMethods: ["get_owner", "get_recent_message", "get_amount"],
        }
    );

    //@ts-ignore
    let interactor_before_balance_state = await interactorInstance.get_amount({
        token
    });

    const tokenInstance = new nearAPI.Contract(
        account,
        token,
        {
            changeMethods: ["ft_transfer_call", "owner_mint", "register", "is_registered"],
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
        await sleep(4000);
        //@ts-ignore
        balance = await tokenInstance.ft_balance_of({
            account_id: account.accountId
        });
    }

    console.log(`Token: Current Balance -- ${account.accountId} : ${balance} !!`);

    const forwarderAddress = "forwarder.testnet";
    const message = Date.now().toString();
    const relayData: RelayDataWithMessage = {
        amount,
        src_chain_id: "0x3433313133000000000000000000000000000000000000000000000000000000",
        deposit_id: 0,
        dest_token: token,
        recipient: ethers.toUtf8Bytes(interactor),
        depositor: "0x1C609537a32630c054202e2B089B9Da268667C5D",
        router_address: ethers.toUtf8Bytes("router_address"),
        message: abiCoder.encode(["string"], [message])
    }
    const msg = get_irelay_with_message_payload(relayData, forwarderAddress);

    await register_if_not_registered(tokenInstance, [interactor, contract]);

    //@ts-ignore
    let interactor_before_balance = await tokenInstance.ft_balance_of({
        account_id: interactor
    });

    //@ts-ignore
    let contract_before_balance = await tokenInstance.ft_balance_of({
        account_id: contract
    });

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

    await sleep(5000);


    //@ts-ignore
    let contract_after_balance = await tokenInstance.ft_balance_of({
        account_id: contract
    });
    assert(contract_after_balance == contract_before_balance, "contract_after_balance != contract_before_balance");


    //@ts-ignore
    let interactor_after_balance = await tokenInstance.ft_balance_of({
        account_id: interactor
    });
    assert(BigInt(interactor_before_balance) + BigInt(amount) == BigInt(interactor_after_balance), "contract_before_balance+amount != contract_after_balance");
    //@ts-ignore
    let interactor_after_balance_state = await interactorInstance.get_amount({
        token
    });
    assert(BigInt(interactor_after_balance_state) == BigInt(interactor_before_balance_state) + BigInt(amount), "interactor_before_balance_state+amount != interactor_after_balance_state");
    //@ts-ignore
    assert(message == await interactorInstance.get_recent_message(), "recent_message != message");

    //@ts-ignore
    let sender_balance = await tokenInstance.ft_balance_of({
        account_id: account.accountId
    });
    // console.log("sender_balance: ", sender_balance);
    // console.log("balance: ", balance);
    // console.log("amount: ", amount);

    assert(BigInt(sender_balance) == BigInt(balance) - BigInt(amount), "sender_balance is not decreased by amount");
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




