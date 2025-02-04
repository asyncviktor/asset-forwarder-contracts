import { ethers } from "ethers";
import {
  AccountAddress,
  Aptos,
  Ed25519Account,
  MoveVector,
  U128,
  U32,
  U64,
  U8,
} from "@aptos-labs/ts-sdk";
import { getBoolean, parseCommandLineArgs } from "../utils/utils";
import { buildAndPublishOrUpgradePackage } from "../aptos/publish";
import * as fse from "fs-extra";
import { fetchMessageAndAssettation, getUsdcConfig } from "./utils";

const filePath = "contracts";
const packageName = "external-bridge";

export async function publish_or_upgrade(
  client: Aptos,
  account: Ed25519Account
) {
  let { net, upgrade, package_id } = parseCommandLineArgs();
  // Artifacts to be generated when building the package

  // Which artifacts to include in the package. This can be one of `none`, `sparse`, and `all`. `none` is
  // the most compact form and does not allow to reconstruct a source package from chain; `sparse` is the
  // minimal set of artifacts needed to reconstruct a source package; `all` includes all available
  // artifacts. The choice of included artifacts heavily influences the size and therefore gas cost of
  // publishing: `none` is the size of bytecode alone; `sparse` is roughly 2 times as much; and `all` 3-4 as
  // much.
  // [default: sparse]
  // [possible values: none, sparse, all]

  const config = getUsdcConfig(net);
  const includedArtifacts = "sparse";
  const response = await buildAndPublishOrUpgradePackage(
    client,
    `${filePath}/${packageName}/`,
    account,
    "external_bridge", //package name
    [
      {
        name: "aptos_extensions",
        address: config.aptos_extensions,
      },
      {
        name: "message_transmitter",
        address: config.message_transmitter,
      },
      {
        name: "token_messenger_minter",
        address: config.token_messenger_minter,
      },
      {
        name: "stablecoin",
        address: config.stablecoin,
      },
      {
        name: "usdc",
        address: config.usdc,
      },
      {
        name: "deployer",
        address: account.accountAddress.toString(),
      },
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

export async function set_dest_details(client: Aptos, account: Ed25519Account) {
  let {
    package_id,
    base_fee,
    ata_creation_fee,
    domain_id,
    dest_chain_id_bytes,
  } = parseCommandLineArgs();
  const functionArguments = [
    MoveVector.U8(ethers.getBytes(dest_chain_id_bytes)),
    new U32(domain_id),
    new U64(base_fee),
    new U64(ata_creation_fee),
  ];

  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      function: `${package_id}::external_bridge::set_dest_details`,
      functionArguments,
      typeArguments: [],
    },
  });
  console.log("Broadcasting set_dest_details tx...");
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`set_dest_details transaction successful: ${result.hash} \n`);
}

export async function unset_dest_details(
  client: Aptos,
  account: Ed25519Account
) {
  let { package_id, dest_chain_id_bytes } = parseCommandLineArgs();
  const functionArguments = [
    MoveVector.U8(ethers.getBytes(dest_chain_id_bytes)),
  ];
  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      function: `${package_id}::external_bridge::unset_dest_details`,
      functionArguments,
      typeArguments: [],
    },
  });
  console.log("Broadcasting unset_dest_details tx...");
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`unset_dest_details transaction successful: ${result.hash} \n`);
}

export async function pause_or_unpause(client: Aptos, account: Ed25519Account) {
  let { package_id, pause } = parseCommandLineArgs();

  const _ = getBoolean(pause) ? "pause" : "unpause";
  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      function: `${package_id}::external_bridge::${_}`,
      functionArguments: [],
      typeArguments: [],
    },
  });
  console.log(`Broadcasting ${_} tx...`);
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`${_} transaction successful: ${result.hash} \n`);
}

export async function i_deposit_usdc(client: Aptos, account: Ed25519Account) {
  let {
    package_id,
    tx_type,
    partner_id,
    dest_chain_id_bytes,
    recipient,
    data,
    amount,
    net,
  } = parseCommandLineArgs();
  tx_type = Number(tx_type ? tx_type : 0);
  partner_id = partner_id ? "999" : partner_id;
  amount = Number(amount);

  const buffer = fse.readFileSync(
    "precompiled-move-scripts/testnet/external-bridge/i_deposit_usdc.mv"
    // "contracts/external-bridge/build/ExternalBridge/bytecode_scripts/i_deposit_usdc_0.mv"
  );
  const bytecode = Uint8Array.from(buffer);
  const config = getUsdcConfig(net);

  const functionArguments: Array<any> = [
    new U64(amount),
    AccountAddress.from(config.usdc),
    new U8(tx_type),
    new U128(partner_id),
    MoveVector.U8(ethers.getBytes(dest_chain_id_bytes)),
    AccountAddress.from(recipient.replace("0x", "").padStart(64, "0")), // mint recipient
    MoveVector.U8(ethers.getBytes(data ? data : "0x")),
  ];
  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      // function: `${package_id}::external_bridge::`,
      bytecode,
      functionArguments,
    },
  });

  console.log("Broadcasting deposit_for_burn tx...");
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`deposit_for_burn transaction successful: ${result.hash} \n`);
  //@ts-ignore
  const event = result.events.filter(
    (e) => e.type == `${package_id}::external_bridge::IUSDCDeposited`
  )[0];
  //@ts-ignore
  console.log("IUSDCDepositedEvent: ", {
    type: event.type,
    data: event.data,
  });
}

export async function receive_message(
  client: Aptos,
  account: Ed25519Account,
  net?: string
) {
  let { src_domain, tx_hash } = parseCommandLineArgs();
  const { message, attestation } = await fetchMessageAndAssettation(
    net,
    tx_hash,
    Number(src_domain)
  );

  const bytecode = Uint8Array.from(
    fse.readFileSync(
      "precompiled-move-scripts/testnet/cctp/handle_receive_message.mv"
    )
  );
  const functionArguments: Array<any> = [
    MoveVector.U8(ethers.getBytes(message)),
    MoveVector.U8(ethers.getBytes(attestation)),
  ];
  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      bytecode,
      functionArguments,
    },
  });
  console.log("Broadcasting receive_message tx...");
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`receive_message transaction successful: ${result.hash} \n`);
}

export async function rescue_fee(client: Aptos, account: Ed25519Account) {
  let { package_id, recipient, amount } = parseCommandLineArgs();
  recipient = recipient ? recipient : account.accountAddress.toString();

  const functionArguments: Array<any> = [
    AccountAddress.from(recipient),
    new U64(amount),
  ];
  const transaction = await client.transaction.build.simple({
    sender: account.accountAddress,
    data: {
      function: `${package_id}::external_bridge::rescue_fee`,
      functionArguments,
    },
  });
  console.log("Broadcasting rescue_fee tx...");
  const pendingTxn = await client.signAndSubmitTransaction({
    signer: account,
    transaction,
  });
  const result = await client.waitForTransaction({
    transactionHash: pendingTxn.hash,
  });
  console.log(`rescue_fee transaction successful: ${result.hash} \n`);
}
