const ethers = require("ethers");
const { Ed25519Keypair } = require("@mysten/sui.js/keypairs/ed25519");
import { CoinStruct, SuiClient } from "@mysten/sui.js/client";
import afArgs from "./config/asset-forwarder.json";
import { parseCommandLineArgs, signAndSendTx } from "./utils";
const { BCS, getSuiMoveConfig } = require("@mysten/bcs");
import { TransactionBlock } from "@mysten/sui.js/transactions";

const bcs = new BCS(getSuiMoveConfig());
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
  const txb = new TransactionBlock();
  if (nearestCoin && Number(nearestCoin.balance) > Number(args.amount))
    coin = txb.splitCoins(nearestCoin.coinObjectId, [args.amount]);
  if (coin.coinObjectId) coin = coin.coinObjectId;
  txb.moveCall({
    target: `${
      mh_module_address ? mh_module_address : afArgs.mh_module_address
    }::message_handler::i_deposit`,
    arguments: [
      txb.object(af_object_id ? af_object_id : afArgs.af_object_id),
      txb.object(coin),
      //  new
      txb.pure.u128(args.partner_id),
      txb.pure.u256(args.dest_amount),
      txb.pure.address(args.refund_recipient),
      txb.pure(
        bcs
          .ser("vector<u8>", ethers.getBytes(args.dest_chain_id_bytes))
          .toBytes()
      ),
      txb.pure(
        bcs.ser("vector<u8>", ethers.getBytes(args.dst_token)).toBytes()
      ),
      txb.pure(
        bcs.ser("vector<u8>", ethers.getBytes(args.recipient)).toBytes()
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
  const txb = new TransactionBlock();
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
          .ser("vector<u8>", ethers.getBytes(args.dest_chain_id_bytes))
          .toBytes()
      ),
      txb.pure(
        bcs.ser("vector<u8>", ethers.getBytes(args.dst_token)).toBytes()
      ),
      txb.pure(
        bcs.ser("vector<u8>", ethers.getBytes(args.recipient)).toBytes()
      ),
      txb.pure(bcs.ser("vector<u8>", ethers.getBytes(args.message)).toBytes()),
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
  const txb = new TransactionBlock();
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
      txb.pure(
        bcs.ser("vector<u8>", ethers.getBytes(args.src_chain_id)).toBytes()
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
  let txb = new TransactionBlock();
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
      txb.pure(
        bcs.ser("vector<u8>", ethers.getBytes(args.src_chain_id)).toBytes()
      ),
      txb.pure.u256(args.deposit_id),
      txb.pure(
        bcs.ser("vector<u8>", ethers.getBytes(args.recipient)).toBytes()
      ),
      txb.pure(bcs.ser("vector<u8>", ethers.getBytes(args.message)).toBytes()),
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
  txb = new TransactionBlock();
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
  let txb = new TransactionBlock();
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
