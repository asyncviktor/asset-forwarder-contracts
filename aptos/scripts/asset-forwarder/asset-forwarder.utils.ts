import { ethers } from "ethers";
import {
  AccountAddress,
  Aptos,
  Bool,
  Ed25519Account,
  MoveOption,
  MoveString,
  MoveVector,
  U128,
  U256,
  U32,
  U64,
  U8,
} from "@aptos-labs/ts-sdk";
import { getBoolean, parseCommandLineArgs } from "../utils/utils";
import { buildAndPublishOrUpgradePackage } from "../aptos/publish";
import * as fse from "fs-extra";
import { getIReceivePacket, getIRelayMessageHash } from "./utils";
import assert from "assert";

const filePath = "contracts";
export async function publish_or_upgrade(
  client: Aptos,
  account: Ed25519Account
) {
  let {
    net,
    upgrade,
    package_name,
    package_id,
    router_protocol,
    gateway,
    asset_forwarder,
  } = parseCommandLineArgs();
  // Artifacts to be generated when building the package

  // Which artifacts to include in the package. This can be one of `none`, `sparse`, and `all`. `none` is
  // the most compact form and does not allow to reconstruct a source package from chain; `sparse` is the
  // minimal set of artifacts needed to reconstruct a source package; `all` includes all available
  // artifacts. The choice of included artifacts heavily influences the size and therefore gas cost of
  // publishing: `none` is the size of bytecode alone; `sparse` is roughly 2 times as much; and `all` 3-4 as
  // much.
  // [default: sparse]
  // [possible values: none, sparse, all]

  const includedArtifacts = "sparse";
  const response = await buildAndPublishOrUpgradePackage(
    client,
    `${filePath}/${package_name}/`,
    account,
    package_name,
    [
      {
        name: "deployer",
        address: account.accountAddress.toString(),
      },
      {
        name: "router_protocol",
        address: router_protocol,
      },
      {
        name: "gateway",
        address: gateway,
      },
      ...(package_name == "message_handler"
        ? [
            {
              name: "asset_forwarder",
              address: asset_forwarder,
            },
          ]
        : []),
    ],
    includedArtifacts,
    getBoolean(upgrade),
    package_id
  );
  console.log(
    `${
      getBoolean(upgrade) ? "Upgraded" : "Deployed"
    } Successfully With TxHash: `,
    response.result.hash,
    " | PackageId: ",
    response.package_id
  );
}

export async function initialize(client: Aptos, account: Ed25519Account) {
  let { net, package_id, package_name, router_middleware_base } =
    parseCommandLineArgs();
  console.log(`Initializing ${package_name} Contract, Pls Wait!!`);

  const functionArguments: Array<any> = [];
  switch (package_name) {
    case "asset_forwarder": {
      const chainId =
        net == "testnet"
          ? "aptos-testnet"
          : net == "devnet"
          ? "aptos-devnet"
          : "aptos";
      functionArguments.push(
        new MoveString(chainId), // chain id
        MoveVector.U8(
          ethers.getBytes(
            ethers.keccak256(ethers.toUtf8Bytes(router_middleware_base))
          )
        ),
        new U64(1844674407370955)
      );
      break;
    }
  }

  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      function: `${package_id}::${package_name}::initialize_${package_name}`,
      functionArguments,
      typeArguments: [],
    },
  });
  console.log("Broadcasting initialize tx...");
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`initialize transaction successful: ${result.hash} \n`);
}

export async function i_deposit_info(client: Aptos, account: Ed25519Account) {
  const args = require("../config/asset-forwarder.json");

  let { package_id, deposit_id, withdraw, token } = parseCommandLineArgs();
  package_id = package_id ? package_id : args.af_package_id;
  deposit_id = deposit_id ? deposit_id : args["i_deposit_info"].deposit_id;
  withdraw = withdraw ? withdraw : args["i_deposit_info"].withdraw;
  token = token ? token : args["i_deposit_info"].token;

  const buffer = fse.readFileSync(
    "precompiled-move-scripts/testnet/asset-forwarder/i_deposit_info.mv"
  );
  const bytecode = Uint8Array.from(buffer);

  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      bytecode,
      functionArguments: [
        new U256(1),
        new Bool(true),
        AccountAddress.fromString("0x0"),
        new U64(0),
      ],
    },
  });

  console.log("Broadcasting i_deposit_info tx...");
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`i_deposit_info transaction successful: ${result.hash} \n`);
  //@ts-ignore
  const event = result.events.filter(
    (e) => e.type == `${package_id}::events::DepositInfoUpdate`
  )[0];
  //@ts-ignore
  console.log("DepositInfoUpdateEvent: ", {
    type: event.type,
    data: event.data,
  });
}

export async function i_deposit(
  client: Aptos,
  account: Ed25519Account,
  with_message: boolean = false
) {
  let {
    package_id,
    partner_id,
    dest_amount,
    refund_recipient,
    dest_chain_id,
    dst_token,
    recipient,
    amount,
    token,
    message,
  } = parseCommandLineArgs();
  const { field, eventName } = with_message
    ? {
        field: "i_deposit_message",
        eventName: "FundsDepositedWithMessage",
      }
    : {
        field: "i_deposit",
        eventName: "FundsDeposited",
      };
  const args = require("../config/asset-forwarder.json");

  package_id = package_id ? package_id : args.af_package_id;
  partner_id = partner_id ? partner_id : args[field].partner_id;
  dest_amount = dest_amount ? dest_amount : args[field].dest_amount;
  refund_recipient = refund_recipient
    ? refund_recipient
    : args[field].refund_recipient
    ? args[field].refund_recipient
    : account.accountAddress.toString();
  dest_chain_id = dest_chain_id ? dest_chain_id : args[field].dest_chain_id;
  dst_token = dst_token ? dst_token : args[field].dst_token;
  recipient = recipient ? recipient : args[field].recipient;
  amount = amount ? amount : args[field].amount;
  token = token ? token : args[field].token;

  const buffer = fse.readFileSync(
    `precompiled-move-scripts/testnet/asset-forwarder/${field}.mv`
  );
  const bytecode = Uint8Array.from(buffer);
  const dest_chain_id_bytes = ethers.encodeBytes32String(dest_chain_id);
  const functionArguments = [
    AccountAddress.fromString(token), // token
    new U64(amount),
    new U128(partner_id),
    new U256(dest_amount),
    AccountAddress.fromString(refund_recipient), // token
    MoveVector.U8(ethers.getBytes(dest_chain_id_bytes)),
    MoveVector.U8(ethers.getBytes(dst_token)),
    MoveVector.U8(ethers.getBytes(recipient)),
  ];

  if (with_message) {
    message = message ? message : args[field].message;
    functionArguments.push(MoveVector.U8(ethers.getBytes(message)));
  }

  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      bytecode,
      functionArguments,
    },
  });

  console.log(`Broadcasting ${field} tx...`);
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`${field} transaction successful: ${result.hash} \n`);
  //@ts-ignore
  const event = result.events.filter(
    (e) => e.type == `${package_id}::events::FundsDeposited`
  )[0];
  //@ts-ignore
  console.log("FundsDepositedEvent: ", {
    type: event.type,
    data: event.data,
  });
}

export async function i_relay(
  client: Aptos,
  account: Ed25519Account,
  with_message: boolean = false
) {
  let {
    package_id,
    src_chain_id,
    recipient,
    amount,
    token,
    deposit_id,
    forwarder_router_address,
    message,
  } = parseCommandLineArgs();
  const { field, eventName } = with_message
    ? {
        field: "i_relay_message",
        eventName: "FundsDepositedWithMessage",
      }
    : {
        field: "i_relay",
        eventName: "FundsPaid",
      };
  const args = require("../config/asset-forwarder.json");

  amount = amount ? amount : args[field].amount;
  token = token ? token : args[field].token;
  src_chain_id = src_chain_id ? src_chain_id : args[field].src_chain_id;
  src_chain_id = src_chain_id ? src_chain_id : args[field].src_chain_id;
  deposit_id = deposit_id ? deposit_id : args[field].deposit_id;
  recipient = recipient ? recipient : args[field].recipient;
  forwarder_router_address = forwarder_router_address
    ? forwarder_router_address
    : args[field].forwarder_router_address;

  const buffer = fse.readFileSync(
    `precompiled-move-scripts/testnet/asset-forwarder/${field}.mv`
  );
  const bytecode = Uint8Array.from(buffer);
  const src_chain_id_bytes = ethers.encodeBytes32String(src_chain_id);

  const functionArguments = [
    AccountAddress.fromString(token),
    new U64(amount),
    MoveVector.U8(ethers.getBytes(src_chain_id_bytes)),
    new U256(deposit_id),
    !with_message
      ? AccountAddress.fromString(recipient)
      : AccountAddress.fromString(recipient),
    new MoveString(forwarder_router_address),
  ];

  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      bytecode,
      functionArguments,
    },
  });

  console.log(`Broadcasting ${field} tx...`);
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`${field} transaction successful: ${result.hash} \n`);
  //@ts-ignore
  const event = result.events.filter(
    (e) => e.type == `${package_id}::events::${eventName}`
  )[0];
  //@ts-ignore
  console.log(`${eventName}Event: `, {
    type: event.type,
    data: event.data,
  });
  const iRelayMessageHash = getIRelayMessageHash(
    amount,
    src_chain_id,
    deposit_id,
    token,
    recipient,
    package_id,
    with_message ? message : null
  );
  assert(
    iRelayMessageHash == event.data.message_hash,
    "message hash not calcualted correctly"
  );
}

export async function i_receive(client: Aptos, account: Ed25519Account) {
  // client.transaction.build.scriptComposer()

  let { net, package_id, recipient, tokens, amounts } = parseCommandLineArgs();
  recipient = recipient ? recipient : account.accountAddress;
  tokens = tokens.toString().split(",");
  amounts = amounts.toString().split(",");

  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      function: `${package_id}::dapp::i_receive`,
      functionArguments: [
        MoveVector.U8(
          ethers.getBytes(getIReceivePacket(recipient, tokens, amounts))
        ),
      ],
      typeArguments: [],
    },
  });

  console.log("Broadcasting i_receive tx...");
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`i_receive transaction successful: ${result.hash} \n`);
}
