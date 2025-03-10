import { SuiClient } from "@mysten/sui/client";
import { Transaction } from "@mysten/sui/transactions";
const { Ed25519Keypair } = require("@mysten/sui/keypairs/ed25519");
import {
  fetchMessageAndAssettation,
  getAmountCoin,
  getBoolean,
  confirmOnceAgain,
  getRoleName,
  getRoleObject,
  getUsdcConfig,
  parseCommandLineArgs,
  signAndSendTx,
  getDestDetailsObject,
} from "../utils";
import { bcs } from "@mysten/bcs";
import { ethers } from "ethers";

const GAS_BUDGET = 1_000_000_000;
export async function set_dest_details(
  client: SuiClient,
  signer: typeof Ed25519Keypair
) {
  let {
    package_id,
    state_id,
    base_fee,
    ata_creation_fee,
    domain_id,
    dest_chain_id_bytes,
  } = parseCommandLineArgs();
  const resourceSetterRoleObject = await getRoleObject(
    client,
    signer.getPublicKey().toSuiAddress(),
    {
      package_id,
      module_name: "external_bridge",
    },
    1
  );
  if (!resourceSetterRoleObject)
    throw new Error("signer don't have resource_setter_cap role");
  const txb = new Transaction();
  txb.moveCall({
    target: `${package_id}::external_bridge::set_dest_details`,
    arguments: [
      txb.object(state_id), // external bridge object id
      txb.object(resourceSetterRoleObject.objectId), // resource_setter_cap
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(dest_chain_id_bytes).map(Number))
          .toBytes()
      ), //   dest_chain_id_bytes
      txb.pure.u32(domain_id),
      txb.pure.u64(base_fee ? base_fee : 0),
      txb.pure.u64(ata_creation_fee ? ata_creation_fee : 0),
    ],
  });
  console.log("Broadcasting Sui set_dest_details tx...");
  const result = await signAndSendTx(client, txb, signer);
  console.log(`set_dest_details transaction successful: ${result.digest} \n`);
}

export async function unset_dest_details(
  client: SuiClient,
  signer: typeof Ed25519Keypair
) {
  let { package_id, state_id, dest_chain_id_bytes } = parseCommandLineArgs();
  const resourceSetterRoleObject = await getRoleObject(
    client,
    signer.getPublicKey().toSuiAddress(),
    {
      package_id,
      module_name: "external_bridge",
    },
    1
  );
  if (!resourceSetterRoleObject)
    throw new Error("signer don't have resource_setter_cap role");

  const txb = new Transaction();
  txb.moveCall({
    target: `${package_id}::external_bridge::unset_dest_details`,
    arguments: [
      txb.object(state_id), // external bridge object id
      txb.object(resourceSetterRoleObject.objectId), // resource_setter_cap
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(dest_chain_id_bytes).map(Number))
          .toBytes()
      ), //   dest_chain_id_bytes
    ],
  });
  console.log("Broadcasting Sui unset_dest_details tx...");
  const result = await signAndSendTx(client, txb, signer);
  console.log(`unset_dest_details transaction successful: ${result.digest} \n`);
}

export async function pause_or_unpause(
  client: SuiClient,
  signer: typeof Ed25519Keypair
) {
  let { package_id, state_id, pause } = parseCommandLineArgs();
  const pauserRoleObject = await getRoleObject(
    client,
    signer.getPublicKey().toSuiAddress(),
    {
      package_id,
      module_name: "external_bridge",
    },
    2
  );
  if (!pauserRoleObject) throw new Error("signer don't have pauser role");
  const txb = new Transaction();
  const _ = getBoolean(pause) ? "pause" : "unpause";
  txb.moveCall({
    target: `${package_id}::external_bridge::${_}`,
    arguments: [
      txb.object(state_id), // external bridge object id
      txb.object(pauserRoleObject.objectId), // resource_setter_cap
    ],
  });
  console.log(`Broadcasting Sui ${_} tx...`);
  const result = await signAndSendTx(client, txb, signer);
  console.log(`${_} transaction successful: ${result.digest} \n`);
}

export async function rescue_fee(
  client: SuiClient,
  signer: typeof Ed25519Keypair
) {
  let { package_id, state_id, recipient, amount } = parseCommandLineArgs();
  const adminRoleObject = await getRoleObject(
    client,
    signer.getPublicKey().toSuiAddress(),
    {
      package_id,
      module_name: "external_bridge",
    },
    0
  );
  if (!adminRoleObject) throw new Error("signer don't have admin role");
  if (!amount) {
    const externalBridgeObject = await client.getObject({
      id: state_id,
      options: {
        showContent: true,
      },
    });
    //@ts-ignore
    amount = externalBridgeObject.data.content.fields.balance;
  }
  const txb = new Transaction();
  txb.moveCall({
    target: `${package_id}::external_bridge::rescue_fee`,
    arguments: [
      txb.object(state_id),
      txb.object(adminRoleObject.objectId),
      txb.pure.u64(amount),
      txb.pure.address(
        recipient ? recipient : signer.getPublicKey().toSuiAddress()
      ),
    ],
  });
  console.log("Broadcasting Sui rescue_fee tx...");
  const result = await signAndSendTx(client, txb, signer);
  console.log(`rescue_fee transaction successful: ${result.digest} \n`);
}

export async function i_deposit_usdc(
  client: SuiClient,
  signer: typeof Ed25519Keypair,
  net?: string
) {
  let {
    package_id,
    state_id,
    tx_type,
    partner_id,
    dest_chain_id_bytes,
    recipient,
    data,
    amount,
    direct,
  } = parseCommandLineArgs();
  tx_type = Number(tx_type);
  amount = Number(amount);
  const config = getUsdcConfig(net);
  if (getBoolean(direct)) package_id = config.token_messenger_minter_id;
  const usdcCoinType = `${config.usdc}::usdc::USDC`;

  let [txb, finalUsdcCoins] = await getAmountCoin(
    client,
    new Transaction(),
    signer.getPublicKey().toSuiAddress(),
    amount,
    usdcCoinType
  );
  let farguments: any[] = [];
  let target: string;
  if (direct) {
    target = `${package_id}::deposit_for_burn::deposit_for_burn`;
    farguments = [
      finalUsdcCoins, // usdc coins
      txb.pure.u32(7), // destination_domain
      txb.pure.address(recipient), // mint_recipient
      txb.object(config.token_messenger_minter_state), // message_transmitter state
      txb.object(config.message_transmitter_state), // message_transmitter state
      txb.object("0x403"), // deny_list id, fixed address
      txb.object(config.treasury), // treasury object Treasury<USDC>
    ];
  } else {
    const { ata_creation_fee, base_fee, domain_id } =
      await getDestDetailsObject(client, state_id, dest_chain_id_bytes);
    let totalFee = Number(base_fee);
    if (tx_type >= 2) totalFee += Number(ata_creation_fee);
    if (tx_type > 0 && (!data || ethers.getBytes(data).length != 32))
      throw new Error("data field cann't be empty for dst solana");
    //NOTE: Handle it properly
    const [txb1, finalFeeCoins] = await getAmountCoin(
      client,
      txb,
      signer.getPublicKey().toSuiAddress(),
      totalFee
    );
    txb = txb1;
    target = `${package_id}::external_bridge::i_deposit_usdc`;
    farguments = [
      txb.object(state_id), // external bridge
      finalFeeCoins, // fee_coins
      finalUsdcCoins, // usdc coins
      txb.pure.u8(tx_type ? tx_type : 0),
      txb.pure.u128(partner_id ? partner_id : 999),
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(ethers.getBytes(dest_chain_id_bytes).map(Number))
          .toBytes()
      ), //   dest_chain_id_bytes
      txb.pure.address(recipient), // mint_recipient
      txb.pure(
        bcs
          .vector(bcs.u8())
          .serialize(data ? ethers.getBytes(data).map(Number) : [])
          .toBytes()
      ), //   data
      txb.object(config.token_messenger_minter_state), // message_transmitter state
      txb.object(config.message_transmitter_state), // message_transmitter state
      txb.object("0x403"), // deny_list id, fixed address
      txb.object(config.treasury), // treasury object Treasury<USDC>
    ];
  }
  txb.moveCall({
    target,
    arguments: farguments,
    typeArguments: [usdcCoinType],
  });
  console.log("Broadcasting Sui deposit_for_burn tx...");
  const result = await signAndSendTx(client, txb, signer);
  console.log(`deposit_for_burn transaction successful: ${result.digest} \n`);
  console.log(
    "IUSDCDepositedEvent: ",
    result.events.filter(
      (e) => e.type == `${package_id}::external_bridge::IUSDCDeposited`
    )[0].parsedJson
  );
}

export async function receive_message(
  client: SuiClient,
  signer: typeof Ed25519Keypair,
  net?: string
) {
  let { src_domain, tx_hash } = parseCommandLineArgs();
  const config = getUsdcConfig(net);
  const { message, attestation } = await fetchMessageAndAssettation(
    net,
    tx_hash,
    Number(src_domain)
  );
  const receiveMessageTx = new Transaction();
  const [receipt] = receiveMessageTx.moveCall({
    target: `${config.message_transmitter_id}::receive_message::receive_message`,
    arguments: [
      receiveMessageTx.pure.vector(
        "u8",
        Buffer.from(message.replace("0x", ""), "hex")
      ), // message as byte array
      receiveMessageTx.pure.vector(
        "u8",
        Buffer.from(attestation.replace("0x", ""), "hex")
      ), // attestation as byte array
      receiveMessageTx.object(config.message_transmitter_state), // message_transmitter state
    ],
  });
  const [stampReceiptTicketWithBurnMessage] = receiveMessageTx.moveCall({
    target: `${config.token_messenger_minter_id}::handle_receive_message::handle_receive_message`,
    arguments: [
      receipt, // Receipt object returned from receive_message call
      receiveMessageTx.object(config.token_messenger_minter_state), // token_messenger_minter state
      receiveMessageTx.object("0x403"), // deny list, fixed address
      receiveMessageTx.object(config.treasury), // usdc treasury object Treasury<T>
    ],
    typeArguments: [`${config.usdc}::usdc::USDC`],
  });
  const [stampReceiptTicket, burnMessage] = receiveMessageTx.moveCall({
    target: `${config.token_messenger_minter_id}::handle_receive_message::deconstruct_stamp_receipt_ticket_with_burn_message`,
    arguments: [
      stampReceiptTicketWithBurnMessage, // Receipt object returned from receive_message call
    ],
    typeArguments: [],
  });
  const [stampedReceipt] = receiveMessageTx.moveCall({
    target: `${config.message_transmitter_id}::receive_message::stamp_receipt`,
    arguments: [
      stampReceiptTicket,
      receiveMessageTx.object(config.message_transmitter_state), // token_messenger_minter state
    ],
    typeArguments: [
      `${config.token_messenger_minter_id}::message_transmitter_authenticator::MessageTransmitterAuthenticator`,
    ],
  });
  receiveMessageTx.moveCall({
    target: `${config.message_transmitter_id}::receive_message::complete_receive_message`,
    arguments: [
      stampedReceipt,
      receiveMessageTx.object(config.message_transmitter_state), // message_transmitter state
    ],
  });
  // Manually set the gas budget. This is sometimes required
  // for PTBs that pass objects between transaction calls.
  // receiveMessageTx.setGasBudget(GAS_BUDGET);

  // receiveMessageTx.setSender(signer.getPublicKey().toSuiAddress());
  // await client.dryRunTransactionBlock({
  //   transactionBlock: await receiveMessageTx.build({
  //     client,
  //   }),
  // });

  console.log("Broadcasting Sui receive_message tx...");
  const receiveMessageOutput = await signAndSendTx(
    client,
    receiveMessageTx,
    signer
  );
  console.log(
    `receive_message transaction successful: ${receiveMessageOutput.digest} \n`
  );
}

export async function grant_role(
  client: SuiClient,
  signer: typeof Ed25519Keypair
) {
  let { package_id, role_type, grant_to } = parseCommandLineArgs();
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
      package_id,
      module_name: "external_bridge",
    },
    0
  );
  if (!adminRoleObject) throw new Error("signer don't have admin role");

  const objects = (
    await client.getOwnedObjects({
      owner: grant_to,
      filter: {
        MoveModule: {
          package: package_id,
          module: "external_bridge",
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
        data.content.type == `${package_id}::external_bridge::${roleName}`
    ).length != 0;
  if (exist) throw new Error("grantee already have role");
  const txb = new Transaction();
  txb.moveCall({
    target: `${package_id}::external_bridge::grant_role`,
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
  let { package_id, role_type } = parseCommandLineArgs();
  role_type = Number(role_type);
  const signerRoleObject = await getRoleObject(
    client,
    signer.getPublicKey().toSuiAddress(),
    {
      package_id,
      module_name: "external_bridge",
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
    target: `${package_id}::external_bridge::${_fn}`,
    arguments: [txb.object(signerRoleObject.objectId)],
  });
  console.log(`Broadcasting Sui ${_fn} tx...`);
  const result = await signAndSendTx(client, txb, signer);
  console.log(`${_fn} transaction successful: ${result.digest} \n`);
}

export async function isNonceUsed(
  client: SuiClient,
  state: string,
  sourceDomain: number,
  nonce: number
) {
  let used_nonce_key = generateUsedNonceKey(sourceDomain, nonce);
  const { data } = await client.getObject({
    id: state,
    options: {
      showContent: true,
    },
  });
  //@ts-ignore
  const used_nonces = data.content.fields.used_nonces;
  try {
    const { data } = await client.getDynamicFieldObject({
      parentId: used_nonces.fields.id.id,
      name: {
        type: "address",
        value: used_nonce_key,
      },
    });
    if (!data) return false;
    //@ts-ignore
    return data.content.fields.value;
  } catch (error) {
    //TODO: filter out error
    return false;
  }
}

export function generateUsedNonceKey(sourceDomain: number, nonce: number) {
  // // // Create (source_domain, nonce) concatenated bytes vector
  let used_nonce_key = bcs.u32().serialize(sourceDomain).toBytes();
  used_nonce_key = Uint8Array.from([
    ...used_nonce_key,
    ...ethers.toUtf8Bytes("-"),
    ...bcs.u64().serialize(nonce).toBytes(),
  ]);
  return ethers.keccak256(used_nonce_key);
}
