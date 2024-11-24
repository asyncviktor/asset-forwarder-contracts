import { ethers } from "ethers";
import assert from "assert";
const { Ed25519Keypair } = require("@mysten/sui/keypairs/ed25519");
import { CoinStruct, SuiClient } from "@mysten/sui/client";
import afArgs from "./config/asset-forwarder.json";
import {
  confirmOnceAgain,
  getBoolean,
  getRoleName,
  getRoleObject,
  parseCommandLineArgs,
  signAndSendTx,
} from "./utils";
import { bcs } from "@mysten/bcs";
import { Transaction } from "@mysten/sui/transactions";

export async function i_deposit(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {
  let {
    af_module_address,
    af_object_id,
    mh_module_address,
    mh_object_id,
    coin_type,
  } = parseCommandLineArgs();

  const args: any = afArgs["i_deposit"];
  coin_type = coin_type ? coin_type : args.coin_type;
  const coins = await client.getCoins({
    coinType: coin_type,
    owner: signer.getPublicKey().toSuiAddress(),
    limit: 1000,
  });
  // find specific >= args.amount
  let nearestCoin = null; // just >= args.amoun
  for (let idx = 0; idx < coins.data.length; idx++) {
    if (Number(coins.data[idx].balance) >= Number(args.amount)) {
      if (!nearestCoin) nearestCoin = coins.data[idx];
      else if (Number(coins.data[idx].balance) < Number(nearestCoin.balance))
        nearestCoin = coins.data[idx];
    }
    if (Number(coins.data[idx].balance) == Number(args.amount)) break;
  }

  let coin = nearestCoin;
  if (!nearestCoin) throw new Error("Unhandled for merging token!!");
  const txb = new Transaction();
  if (nearestCoin && Number(nearestCoin.balance) > Number(args.amount))
    coin = txb.splitCoins(nearestCoin.coinObjectId, [args.amount]);
  if (coin.coinObjectId) coin = coin.coinObjectId;
  txb.moveCall({
    target: `${
      af_module_address ? af_module_address : afArgs.af_module_address
    }::asset_forwarder::i_deposit`,
    arguments: [
      txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
      txb.object(coin),
      //  new
      txb.pure.u128(args.partner_id),
      txb.pure.u256(args.dest_amount),
      txb.pure.address(args.refund_recipient),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.dest_chain_id_bytes).map(Number))
          .toBytes()
      ),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.dst_token).map(Number))
          .toBytes()
      ),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.recipient).map(Number))
          .toBytes()
      ),
    ],
    typeArguments: [args.coin_type],
  });
  const result = await signAndSendTx(client, txb, signer);
  console.log("FundDeposited Completed With Digest: ", result.digest);
  console.log("FundDepositedEvent: ", result.events[0].parsedJson);
}

export async function i_deposit_message(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {
  let {
    af_module_address,
    af_object_id,
    mh_module_address,
    mh_object_id,
    coin_type,
  } = parseCommandLineArgs();
  const args: any = afArgs["i_deposit_message"];
  coin_type = coin_type ? coin_type : args.coin_type;
  const coins = await client.getCoins({
    coinType: coin_type,
    owner: signer.getPublicKey().toSuiAddress(),
    limit: 1000,
  });
  // find specific >= args.amount
  let nearestCoin = null; // just >= args.amoun
  for (let idx = 0; idx < coins.data.length; idx++) {
    if (Number(coins.data[idx].balance) >= Number(args.amount)) {
      if (!nearestCoin) nearestCoin = coins.data[idx];
      else if (Number(coins.data[idx].balance) < Number(nearestCoin.balance))
        nearestCoin = coins.data[idx];
    }
    if (Number(coins.data[idx].balance) == Number(args.amount)) break;
  }

  let coin = nearestCoin;
  if (!nearestCoin) throw new Error("Unhandled for merging token!!");
  const txb = new Transaction();
  if (nearestCoin && Number(nearestCoin.balance) > Number(args.amount))
    coin = txb.splitCoins(nearestCoin.coinObjectId, [args.amount]);
  if (coin.coinObjectId) coin = coin.coinObjectId;
  txb.moveCall({
    target: `${
      mh_module_address ? mh_module_address : afArgs.mh_module_address
    }::message_handler::i_deposit_message`,
    arguments: [
      txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
      txb.object(coin),
      //  new
      txb.pure.u128(args.partner_id),
      txb.pure.u256(args.dest_amount),
      txb.pure.address(args.refund_recipient),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.dest_chain_id_bytes).map(Number))
          .toBytes()
      ),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.dst_token).map(Number))
          .toBytes()
      ),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.recipient).map(Number))
          .toBytes()
      ),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.message).map(Number))
          .toBytes()
      ),
    ],
    typeArguments: [args.coin_type],
  });
  const result = await signAndSendTx(client, txb, signer);
  console.log("FundDepositedMessage Completed With Digest: ", result.digest);
  console.log("FundDepositedMessageEvent: ", result.events[0].parsedJson);
}

export async function i_relay(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {
  let { af_module_address, af_object_id, coin_type } = parseCommandLineArgs();
  const args: any = afArgs["i_relay"];
  coin_type = coin_type ? coin_type : args.coin_type;
  const coins = await client.getCoins({
    coinType: coin_type,
    owner: signer.getPublicKey().toSuiAddress(),
    limit: 1000,
  });
  // find specific >= args.amount
  let nearestCoin = null; // just >= args.amoun
  for (let idx = 0; idx < coins.data.length; idx++) {
    if (Number(coins.data[idx].balance) >= Number(args.amount)) {
      if (!nearestCoin) nearestCoin = coins.data[idx];
      else if (Number(coins.data[idx].balance) < Number(nearestCoin.balance))
        nearestCoin = coins.data[idx];
    }
    if (Number(coins.data[idx].balance) == Number(args.amount)) break;
  }
  let coin = nearestCoin;
  if (!nearestCoin) throw new Error("Unhandled for merging token!!");
  const txb = new Transaction();
  if (nearestCoin && Number(nearestCoin.balance) > Number(args.amount))
    coin = txb.splitCoins(nearestCoin.coinObjectId, [args.amount]);
  if (coin.coinObjectId) coin = coin.coinObjectId;
  txb.moveCall({
    target: `${
      af_module_address ? af_module_address : afArgs.af_module_address
    }::asset_forwarder::i_relay`,
    arguments: [
      txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
      txb.object(coin),
      //  new
      txb.pure.u64(args.dest_amount),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.src_chain_id).map(Number))
          .toBytes()
      ),
      txb.pure.u256(args.deposit_id),
      txb.pure.address(args.recipient),
      txb.pure.string(args.forwarder_router_address),
    ],
    typeArguments: [args.coin_type],
  });
  const result = await signAndSendTx(client, txb, signer);
  console.log("FundPaid Completed With Digest: ", result.digest);
  console.log("FundPaidEvent: ", result.events[0].parsedJson);
}

export async function i_relay_message(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {
  let { af_module_address, af_object_id, coin_type } = parseCommandLineArgs();

  const args: any = afArgs["i_relay_message"];
  const { module_address, module_object } = getHandlerInfo(args.recipient);
  coin_type = coin_type ? coin_type : args.coin_type;
  const coins = await client.getCoins({
    coinType: coin_type,
    owner: signer.getPublicKey().toSuiAddress(),
    limit: 1000,
  });
  // find specific >= args.amount
  let nearestCoin: CoinStruct = null; // just >= args.amoun
  for (let idx = 0; idx < coins.data.length; idx++) {
    if (Number(coins.data[idx].balance) >= Number(args.amount)) {
      if (!nearestCoin) nearestCoin = coins.data[idx];
      else if (Number(coins.data[idx].balance) < Number(nearestCoin.balance))
        nearestCoin = coins.data[idx];
    }
    if (Number(coins.data[idx].balance) == Number(args.amount)) break;
  }
  let coinId: string = nearestCoin.coinObjectId;
  if (!nearestCoin) throw new Error("Unhandled for merging token!!");
  let txb = new Transaction();
  if (nearestCoin && Number(nearestCoin.balance) > Number(args.amount))
    //@ts-ignore
    coinId = txb.splitCoins(nearestCoin.coinObjectId, [args.amount]);
  txb.moveCall({
    target: `${
      af_module_address ? af_module_address : afArgs.af_module_address
    }::asset_forwarder::i_relay_message`,
    arguments: [
      txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
      txb.object(coinId),
      //  new
      txb.pure.u64(args.dest_amount),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.src_chain_id).map(Number))
          .toBytes()
      ),
      txb.pure.u256(args.deposit_id),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.recipient).map(Number))
          .toBytes()
      ),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(args.message).map(Number))
          .toBytes()
      ),
      txb.pure.string(args.forwarder_router_address),
    ],
    typeArguments: [args.coin_type],
  });
  let result = await signAndSendTx(client, txb, signer);
  console.log(result);
  console.log("Fund Transferred: ", result.digest);
  const sentObjWithCoin: any = result.objectChanges.find((obj: any) =>
    obj.objectType.includes(":asset_forwarder::IRelayMessageArgsWithCoin<")
  );
  txb = new Transaction();
  txb.setGasBudget(1000000000);
  txb.moveCall({
    target: `${module_address}::message_handler::handle_message`,
    arguments: [
      txb.object(module_object),
      txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
      txb.object(sentObjWithCoin.objectId),
    ],
    typeArguments: [args.coin_type],
  });
  result = await signAndSendTx(client, txb, signer);
  console.log("FundPaidMessage Completed With Digest: ", result.digest);
  console.log("FundPaidMessageEvent: ", result.events[0].parsedJson);
}

export async function i_receive(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {}

export async function i_deposit_info(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {
  let {
    af_module_address,
    af_object_id,
    mh_module_address,
    mh_object_id,
    coin_type,
  } = parseCommandLineArgs();
  const args: any = afArgs["i_deposit_info"];
  coin_type = coin_type ? coin_type : args.coin_type;
  let target = mh_module_address ? mh_module_address : afArgs.mh_module_address;
  let txb = new Transaction();
  const farguments: any[] = [
    //TODO: removed mh_object with lastest mh contract
    txb.object(mh_object_id ? mh_object_id : afArgs.mh_object_id),
    txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
  ];
  const typeArguments = [];
  if (args.withdraw) {
    target = target + "::message_handler::i_deposit_info_withdraw";
  } else {
    target = target + "::message_handler::i_deposit_info_fee";
    typeArguments.push(args.coin_type);

    const coins = await client.getCoins({
      coinType: coin_type,
      owner: signer.getPublicKey().toSuiAddress(),
      limit: 1000,
    });
    // find specific >= args.fee_amount
    let nearestCoin: CoinStruct = null; // just >= args.amoun
    for (let idx = 0; idx < coins.data.length; idx++) {
      if (Number(coins.data[idx].balance) >= Number(args.fee_amount)) {
        if (!nearestCoin) nearestCoin = coins.data[idx];
        else if (Number(coins.data[idx].balance) < Number(nearestCoin.balance))
          nearestCoin = coins.data[idx];
      }
      if (Number(coins.data[idx].balance) == Number(args.fee_amount)) break;
    }
    let coinId: string = nearestCoin.coinObjectId;
    if (!nearestCoin) throw new Error("Unhandled for merging token!!");

    if (nearestCoin && Number(nearestCoin.balance) > Number(args.fee_amount))
      //@ts-ignore
      coinId = txb.splitCoins(nearestCoin.coinObjectId, [args.fee_amount]);

    farguments.push(txb.object(coinId));
  }
  farguments.push(txb.pure.u256(args.deposit_id));

  txb.moveCall({
    target,
    arguments: farguments,
    typeArguments,
  });
  let result = await signAndSendTx(client, txb, signer);
  console.log("IDepositInfo Completed With Digest: ", result.digest);
  console.log("IDepositInfoEvent: ", result.events[0].parsedJson);
}

export async function withdraw_funds(
  signer: typeof Ed25519Keypair,
  client: SuiClient
) {
  let { af_module_address, af_object_id, coin_types, amounts, withdraw_for } =
    parseCommandLineArgs();
  const args: any = afArgs["withdraw_funds"];
  const ucoin_types = coin_types ? coin_types.split(",") : args.coin_types;
  const uamounts = coin_types ? amounts.split(",") : args.amounts;
  const txb = new Transaction();
  for (let idx = 0; idx < ucoin_types.length; idx++) {
    const balance = await lockedUserBalance(
      client,
      af_object_id ? af_object_id : afArgs.af_object_id,
      ucoin_types[idx],
      signer.getPublicKey().toSuiAddress().toString()
    );
    const withdrawAmount = Number(uamounts[idx]) == 0 ? balance : uamounts[idx];
    assert(Number(uamounts[idx]) <= Number(balance), "Insufficient Fund");
    txb.moveCall({
      target: `${
        af_module_address ? af_module_address : afArgs.af_module_address
      }::asset_forwarder::withdraw_funds`,
      arguments: [
        txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
        txb.pure.address(
          withdraw_for
            ? withdraw_for
            : args.withdraw_for
            ? args.withdraw_for
            : signer.getPublicKey().toSuiAddress().toString()
        ),
        txb.pure.u64(withdrawAmount),
      ],
      typeArguments: [ucoin_types[idx]],
    });
  }
  const result = await signAndSendTx(client, txb, signer);
  console.log("WithdrawFunds Completed With Digest: ", result.digest);
}

export async function rescue(signer: typeof Ed25519Keypair, client: SuiClient) {
  let { af_module_address, af_object_id, coin_types, amounts, admin_cap } =
    parseCommandLineArgs();
  const args: any = afArgs["rescue"];
  const ucoin_types = coin_types ? coin_types.split(",") : args.coin_types;
  const uamounts = coin_types ? amounts.split(",") : args.amounts;

  const txb = new Transaction();
  for (let idx = 0; idx < ucoin_types.length; idx++) {
    const balance = await assetForwarderFund(
      client,
      af_object_id ? af_object_id : afArgs.af_object_id,
      ucoin_types[idx]
    );
    const withdrawAmount = Number(uamounts[idx]) == 0 ? balance : uamounts[idx];
    assert(Number(uamounts[idx]) <= Number(balance), "Insufficient Fund");
    txb.moveCall({
      target: `${
        af_module_address ? af_module_address : afArgs.af_module_address
      }::asset_forwarder::rescue`,
      arguments: [
        txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
        txb.object(admin_cap ? admin_cap : args.admin_cap),
        txb.pure.u64(withdrawAmount),
      ],
      typeArguments: [ucoin_types[idx]],
    });
  }
  const result = await signAndSendTx(client, txb, signer);
  console.log("Rescue Completed With Digest: ", result.digest);
}

export async function pause_or_unpause(
  client: SuiClient,
  signer: typeof Ed25519Keypair
) {
  let { af_module_address, af_object_id, pause } = parseCommandLineArgs();
  af_module_address = af_module_address
    ? af_module_address
    : afArgs.af_module_address;
  af_object_id = af_object_id ? af_object_id : afArgs.af_object_id;
  const pauserRoleObject = await getRoleObject(
    client,
    signer.getPublicKey().toSuiAddress(),
    {
      package_id: af_module_address,
      module_name: "asset_forwarder",
    },
    2
  );
  if (!pauserRoleObject) throw new Error("signer don't have pauser role");
  const txb = new Transaction();
  const _ = getBoolean(pause) ? "pause" : "unpause";
  await confirmOnceAgain(`are you sure to ${_} contract?`);
  txb.moveCall({
    target: `${af_module_address}::asset_forwarder::${_}`,
    arguments: [
      txb.object(af_object_id), // external bridge object id
      txb.object(pauserRoleObject.objectId), // resource_setter_cap
    ],
  });
  console.log(`Broadcasting Sui ${_} tx...`);
  const result = await signAndSendTx(client, txb, signer);
  console.log(`${_} transaction successful: ${result.digest} \n`);
}

export async function grant_role(
  client: SuiClient,
  signer: typeof Ed25519Keypair
) {
  let { af_module_address, role_type, grant_to } = parseCommandLineArgs();
  af_module_address = af_module_address
    ? af_module_address
    : afArgs.af_module_address;

  grant_to = grant_to ? grant_to : signer.getPublicKey().toSuiAddress();
  const roleName =
    role_type == 0
      ? "AdminCap"
      : role_type == 1
      ? "ResourceSetterCap"
      : "PauseCap";
  const adminRoleObject = await getRoleObject(
    client,
    signer.getPublicKey().toSuiAddress(),
    {
      package_id: af_module_address,
      module_name: "asset_forwarder",
    },
    0
  );
  if (!adminRoleObject) throw new Error("signer don't have admin role");

  const objects = (
    await client.getOwnedObjects({
      owner: grant_to,
      filter: {
        MoveModule: {
          package: af_module_address,
          module: "asset_forwarder",
        },
      },
      options: {
        showContent: true,
      },
    })
  ).data;
  const exist =
    objects.filter(
      ({ data }) =>
        //@ts-ignore
        data.content.type ==
        `${af_module_address}::asset_forwarder::${roleName}`
    ).length != 0;
  if (exist) throw new Error("grantee already have role");
  await confirmOnceAgain(
    `are you sure to grant ${getRoleName(role_type)} role to ${
      grant_to ? grant_to : signer.getPublicKey().toSuiAddress()
    }?`
  );
  const txb = new Transaction();
  txb.moveCall({
    target: `${af_module_address}::asset_forwarder::grant_role`,
    arguments: [
      txb.object(adminRoleObject.objectId),
      txb.pure.u8(role_type),
      txb.pure.address(
        grant_to ? grant_to : signer.getPublicKey().toSuiAddress()
      ),
    ],
  });
  console.log("Broadcasting Sui grant_role tx...");
  const result = await signAndSendTx(client, txb, signer);
  console.log(`grant_role transaction successful: ${result.digest} \n`);
}

export async function renounce_role(
  client: SuiClient,
  signer: typeof Ed25519Keypair
) {
  let { af_module_address, role_type } = parseCommandLineArgs();
  af_module_address = af_module_address
    ? af_module_address
    : afArgs.af_module_address;
  role_type = Number(role_type);
  const signerRoleObject = await getRoleObject(
    client,
    signer.getPublicKey().toSuiAddress(),
    {
      package_id: af_module_address,
      module_name: "asset_forwarder",
    },
    role_type
  );
  if (!signerRoleObject) throw new Error("signer don't have admin role");
  const txb = new Transaction();
  const _fn =
    role_type == 0
      ? "renounce_admin_cap"
      : role_type == 1
      ? "renounce_resource_setter_cap"
      : "renounce_pause_cap";
  await confirmOnceAgain(
    `are you sure to renounce ${getRoleName(role_type)} role?`
  );
  txb.moveCall({
    target: `${af_module_address}::asset_forwarder::${_fn}`,
    arguments: [txb.object(signerRoleObject.objectId)],
  });
  console.log(`Broadcasting Sui ${_fn} tx...`);
  const result = await signAndSendTx(client, txb, signer);
  console.log(`${_fn} transaction successful: ${result.digest} \n`);
}

// UTILS
function getHandlerInfo(hex64Str: string): {
  module_address: string;
  module_object: string;
} {
  const bytes = ethers.getBytes(
    hex64Str.startsWith("0x") ? hex64Str : `0x${hex64Str}`
  );
  return {
    module_address: ethers.toQuantity(bytes.slice(0, 32)),
    module_object: ethers.toQuantity(bytes.slice(32)),
  };
}

export async function lockedUserBalance(
  client: SuiClient,
  afObjec: string,
  coinType: string,
  user: string
) {
  const obj = await client.getObject({
    id: afObjec,
    options: {
      showContent: true,
    },
  });
  //@ts-ignore
  const userBalance = obj.data.content.fields.users_balance;
  const object = await client.getDynamicFieldObject({
    parentId: userBalance.fields.id.id,
    name: {
      type: "vector\u003cu8\u003e",
      value: userKey(coinType, user),
    },
  });
  if (object.error) {
    if (object.error.code == "dynamicFieldNotFound") return "0";
    throw new Error(`${obj.error}`);
  }
  //@ts-ignore
  return object.data.content.fields.value;
}

export async function assetForwarderFund(
  client: SuiClient,
  afObjec: string,
  coinType: string
) {
  const obj = await client.getObject({
    id: afObjec,
    options: {
      showContent: true,
    },
  });
  //@ts-ignore
  const balances = obj.data.content.fields.balances;
  const object = await client.getDynamicFieldObject({
    parentId: balances.fields.id.id,
    name: {
      type: "0x1::string::String",
      value: coinType.replace("0x", ""),
    },
  });
  if (object.error) {
    if (object.error.code == "dynamicFieldNotFound") return "0";
    throw new Error(`${obj.error}`);
  }
  //@ts-ignore
  return object.data.content.fields.balance;
}

export function userKey(coinType: string, user: string) {
  return [
    ...ethers.getBytes(
      ethers.keccak256(
        Uint8Array.from([
          ...ethers.toUtf8Bytes(coinType.replace("0x", "")),
          ...ethers.getBytes(user),
        ])
      )
    ),
  ].map((v) => Number(v));
}
