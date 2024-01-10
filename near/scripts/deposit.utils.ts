import { sleep } from "@routerprotocol/router-chain-sdk-ts";
import * as nearAPI from "near-api-js";
import { register_if_not_registered } from "./deposit.relay";
const ethers = require("ethers");

const dest_token = "0x1C609537a32630c054202e2B089B9Da268667C5D";
export async function isend(
  account: nearAPI.Account,
  contract: string,
  token: string
) {
  let amount = 1000000000;
  let dest_amount = 100000000;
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

  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    [
      "uint64",
      [
        "uint128", // partner_id
        "uint256", // dest_amount
        "string", // src_token
        "string", // refund_recipient
        "bytes32", // dest_chain_id_bytes
      ],
      "bytes",
      "bytes",
    ],
    [
      1, // request-type
      [
        1, // partner_id
        dest_amount,
        token, // token
        account.accountId, // refund_recipient,
        "0x3433313133000000000000000000000000000000000000000000000000000000", // chain_id_bytes
      ],
      dest_token,
      "0x1C609537a32630c054202e2B089B9Da268667C5D", // recipient
    ]
  );

  await register_if_not_registered(tokenInstance, [contract]);

  console.log("ISend: Sending tx");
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
}

export async function isend_with_message(
  account: nearAPI.Account,
  contract: string,
  token: string
) {
  let amount = 1000000000;
  let dest_amount = 100000000;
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
    // console.log(
    //   `Warning: Balance < Amount -- ${account.accountId} : ${balance}, Please waiting minting for you`
    // );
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

  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    [
      "uint64",
      [
        "uint128", // partner_id
        "uint256", //  dest_amount
        "string", // src_token
        "string", // refund_recipient
        "bytes32", //dest_chain_id_bytes
      ],
      "bytes",
      "bytes",
      "bytes",
    ],
    [
      2, // request-type
      [
        1, // partner_id
        dest_amount,
        token, //token
        account.accountId, //refund_recipient,
        "0x3433313133000000000000000000000000000000000000000000000000000000", // chain_id_bytes
      ],
      dest_token,
      "0x1C609537a32630c054202e2B089B9Da268667C5D", // recipient
      "0x3433313133000000000000000000000000000000000000000000000000000000", //meassge
    ]
  );

  await register_if_not_registered(tokenInstance, [contract]);

  console.log("ISend: Sending tx");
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
}

export async function isend_info_update(
  account: nearAPI.Account,
  contract: string,
  token: string
) {
  let amount = 1000000000;
  let dest_amount = 100000000;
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

  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    [
      "uint256",
      "string", //src_token
      "uint256", //deposit id
      "bool", //initiate withdrawal
    ],
    [
      3, // request-type
      token, // token
      1,
      false,
    ]
  );

  //@ts-ignore
  const is_registered = await tokenInstance.is_registered({
    account: contract,
  });
  if (!is_registered) {
    console.log("Registering Contract To Token Contract !!");

    // @ts-ignore if not registered then register it
    let tx = await tokenInstance.register(
      {
        account: contract,
      },
      300000000000000,
      1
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
      amount: amount.toString(),
    },
    300000000000000,
    1
  );
  console.log(tx);
}
