import { sleep } from "@routerprotocol/router-chain-sdk-ts";
import * as nearAPI from "near-api-js";
import { register_if_not_registered } from "./deposit.relay";
const ethers = require("ethers");

type RelayData = {
  amount: number;
  src_chain_id: string;
  deposit_id: number;
  dest_token: string;
  recipient: string;
};

type RelayDataWithMessage = {
  amount: number;
  src_chain_id: string;
  deposit_id: number;
  dest_token: string;
  recipient: string;
  message: string;
};

export async function irelay(
  account: nearAPI.Account,
  contract: string,
  token: string
) {
  //request type 4
  const recipient =
    "f061c8fd009c4e94017b85de2b6ba4a3e843a32f07ec4f5fc49006efeda93c7c";
  let amount = 1000000000;
  const tokenInstance = new nearAPI.Contract(account, token, {
    changeMethods: ["ft_transfer_call", "owner_mint", "storage_deposit"],
    viewMethods: ["ft_balance_of", "ft_total_supply", "storage_balance_of"],
  });

  //@ts-ignore
  let balance = await tokenInstance.ft_balance_of({
    account_id: account.accountId,
  });

  if (balance < amount) {
    throw new Error(
      `Warning: Balance < Amount -- ${account.accountId} : ${balance}, Please waiting minting for you`
    );
    //    //@ts-ignore
    // const tx = await tokenInstance.owner_mint({
    //     account: account.accountId,
    //     amount: amount.toString()
    // })
    // await sleep(4000);
  }
  //@ts-ignore
  balance = await tokenInstance.ft_balance_of({
    account_id: account.accountId,
  });
  console.log(`Token: Current Balance -- ${account.accountId} : ${balance} !!`);

  const forwarderAddress = "forwarder.testnet";
  const relayData: RelayData = {
    amount,
    src_chain_id:
      "0x3433313133000000000000000000000000000000000000000000000000000000",
    deposit_id: 2,
    dest_token: token,
    recipient: "powxconsensus.testnet",
  };
  const msg = get_irelay_payload(relayData, forwarderAddress);
  await register_if_not_registered(tokenInstance, [recipient, contract]);
  const msg_hash = get_msg_hash(relayData, contract);
  console.log("IRelay: Sending tx");
  //@ts-ignore
  const tx = await tokenInstance.ft_transfer_call(
    {
      receiver_id: contract,
      msg,
      amount: amount.toString(),
    },
    300000000000000,
    1
  );
  console.log(tx);
  console.log("msg_hash should be: ", ethers.getBytes(msg_hash));
}

export async function irelay_with_message(
  account: nearAPI.Account,
  contract: string,
  token: string,
  recipient: string
) {
  //request type 5
  let amount = 1000000000;
  const tokenInstance = new nearAPI.Contract(account, token, {
    changeMethods: ["ft_transfer_call", "owner_mint", "storage_deposit"],
    viewMethods: ["ft_balance_of", "ft_total_supply", "storage_balance_of"],
  });

  //@ts-ignore
  let balance = await tokenInstance.ft_balance_of({
    account_id: account.accountId,
  });

  if (balance < amount) {
    throw new Error(
      `Warning: Balance < Amount -- ${account.accountId} : ${balance}, Please waiting minting for you`
    );
    // //@ts-ignore
    // const tx = await tokenInstance.owner_mint({
    //   account: account.accountId,
    //   amount: amount.toString(),
    // });
    // await sleep(4000);
    // //@ts-ignore
    // balance = await tokenInstance.ft_balance_of({
    //   account_id: account.accountId,
    // });
  }

  console.log(`Token: Current Balance -- ${account.accountId} : ${balance} !!`);

  const forwarderAddress = "forwarder.testnet";
  const relayData: RelayDataWithMessage = {
    amount,
    src_chain_id:
      "0x3433313133000000000000000000000000000000000000000000000000000000",
    deposit_id: 0,
    dest_token: token,
    recipient: recipient,
    message: new ethers.AbiCoder().encode(
      ["string"],
      ["hello message handler"]
    ),
  };
  const msg = get_irelay_with_message_payload(relayData, forwarderAddress);
  //@ts-ignore, check if
  await register_if_not_registered(tokenInstance, [recipient, contract]);
  const msg_hash = get_msg_hash_with_message(relayData, contract);
  console.log("IRelayWithMessage: Sending tx");
  //@ts-ignore
  const tx = await tokenInstance.ft_transfer_call(
    {
      receiver_id: contract,
      msg,
      amount: amount.toString(),
    },
    300000000000000,
    1
  );
  console.log(tx);
  console.log("msg_hash should be: ", ethers.getBytes(msg_hash));
}

// --- ----- ---- utils
function get_irelay_payload(relayData: RelayData, forwarderAddress: string) {
  const abiCoder = new ethers.AbiCoder();
  return abiCoder.encode(
    ["uint256", "tuple(bytes32,uint256,bytes,bytes)", "string"],
    [
      4,
      [
        relayData.src_chain_id,
        relayData.deposit_id,
        ethers.toUtf8Bytes(relayData.dest_token),
        ethers.toUtf8Bytes(relayData.recipient),
      ],
      forwarderAddress,
    ]
  );
}

function get_irelay_with_message_payload(
  relayData: RelayDataWithMessage,
  forwarderAddress: string
) {
  const abiCoder = new ethers.AbiCoder();
  return abiCoder.encode(
    ["uint256", "tuple(bytes32,uint256,bytes,bytes,bytes)", "string"],
    [
      5,
      [
        relayData.src_chain_id,
        relayData.deposit_id,
        ethers.toUtf8Bytes(relayData.dest_token),
        ethers.toUtf8Bytes(relayData.recipient),
        relayData.message,
      ],
      forwarderAddress,
    ]
  );
}

function get_msg_hash(relayData: RelayData, contractAddress: string) {
  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    ["uint256", "bytes32", "uint256", "string", "string", "string"],
    [
      relayData.amount,
      relayData.src_chain_id,
      relayData.deposit_id,
      relayData.dest_token,
      relayData.recipient,
      contractAddress,
    ]
  );
  return ethers.keccak256(msg);
}

function get_msg_hash_with_message(
  relayData: RelayDataWithMessage,
  contractAddress: string
) {
  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    ["uint256", "bytes32", "uint256", "string", "string", "string", "bytes"],
    [
      relayData.amount,
      relayData.src_chain_id,
      relayData.deposit_id,
      relayData.dest_token,
      relayData.recipient,
      contractAddress,
      relayData.message,
    ]
  );
  return ethers.keccak256(msg);
}
