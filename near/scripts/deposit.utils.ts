import { sleep } from "@routerprotocol/router-chain-sdk-ts";
import * as nearAPI from "near-api-js";
const ethers = require("ethers");
import assert from 'assert';



export async function isend(account: nearAPI.Account, contract: string, token: string) {
    //gateway-1687862701420.routerprotocol.testnet ->  gateway-1692892905501.router_protocol.testnet 
    //@ts-ignore

    // return;
    //@ts-ignore
    // await pp.set_gateway({
    //     gateway: "gateway-1692892905501.router_protocol.testnet"
    // });


    // //@ts-ignore
    // await pp.set_dapp_metadata({
    //     fee_payer_address: "router1lfaus4ln0dr6qaahdych5rextthm02hw44a3nm"
    // });

    // return;


    let amount = 1000000000;
    let dest_amount = 100000000;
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
        console.log(`Warning: Balance < Amount -- ${account.accountId} : ${balance}, Please wait minting for you`);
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
    } else
        console.log("Contract already registered with token !!");


    //@ts-ignore
    let contract_before_balance = await tokenInstance.ft_balance_of({
        account_id: contract
    });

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

    // const eventJsonRegex = /EVENT_JSON:({[^}]*}]})/g;
    // let match: RegExpExecArray | null;
    // while ((match = eventJsonRegex.exec(tx)) !== null) {
    //     const eventJsonString = match[1];
    //     const eventJson = JSON.parse(eventJsonString);
    //     const eventData = eventJson.data[0];

    //     switch (eventJson.event) {
    //         case "ft_transfer":
    //             assert(eventData.old_owner_id == account.accountId);
    //             assert(eventData.new_owner_id == contract);
    //             assert(eventData.amount == amount.toString());
    //             console.log("Validated ft_transfer event");

    //             break;
    //         case "funds_deposited":
    //             assert(eventData.partner_id == account.accountId);
    //             assert(eventData.dest_chain_id_bytes == ethers.getBytes("0x3433313133000000000000000000000000000000000000000000000000000000"));
    //             assert(eventData.amount == amount.toString());
    //             // assert(eventData.deposit_id == amount.toString());
    //             assert(eventData.src_token == token);
    //             // assert(eventData.recipient == amount.toString());
    //             assert(eventData.depositor == account.accountId);
    //             console.log("Validated funds_deposited event");
    //             break;
    //         default:
    //             throw "Unknown event";
    //     }
    // }

    await sleep(5000);
    //@ts-ignore
    let contract_after_balance = await tokenInstance.ft_balance_of({
        account_id: contract
    });
    assert(BigInt(contract_before_balance) + BigInt(amount) == BigInt(contract_after_balance), "contract_before_balance+amount != contract_after_balance");
}

export async function isend_with_message(account: nearAPI.Account, contract: string, token: string) {
    let amount = 1000000000;
    let dest_amount = 100000000;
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

    const abiCoder = new ethers.AbiCoder();
    const msg = abiCoder.encode([
        "uint256",
        "uint256",
        "bytes32",
        "bytes",
        "string",
        "uint256",
        "bytes"
    ], [
        2, // request-type
        1, // partner_id
        "0x3433313133000000000000000000000000000000000000000000000000000000", // chain_id_bytes
        "0x1C609537a32630c054202e2B089B9Da268667C5D", // recipient
        token, //token
        dest_amount,
        "0x3433313133000000000000000000000000000000000000000000000000000000" //meassge
    ])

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

    //@ts-ignore
    let contract_before_balance = await tokenInstance.ft_balance_of({
        account_id: contract
    });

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

    await sleep(5000);
    //@ts-ignore
    let contract_after_balance = await tokenInstance.ft_balance_of({
        account_id: contract
    });
    assert(BigInt(contract_before_balance) + BigInt(amount) == BigInt(contract_after_balance), "contract_before_balance+amount != contract_after_balance");

}

export async function isend_info_update(account: nearAPI.Account, contract: string, token: string) {
    let amount = 1000000000;
    let dest_amount = 100000000;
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

    const abiCoder = new ethers.AbiCoder();
    const msg = abiCoder.encode([
        "uint256",
        "string", //src_token
        "uint256", //deposit id
        "bool" //initiate withdrawal
    ], [
        3, // request-type
        token, // token
        1,
        false,
    ])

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


    console.log("ISendInfoUpdate: Sending tx");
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


