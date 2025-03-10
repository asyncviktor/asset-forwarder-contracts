import { PublicKey, sendAndConfirmTransaction } from "@solana/web3.js";
import { Client } from "../utils/client";
import { parseCommandLineArgs } from "../utils/utils";
import afArgs from "./config/asset-forwarder.json";
import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import {
  getAccount,
  NATIVE_MINT,
  TOKEN_PROGRAM_ID,
  transferChecked,
} from "@solana/spl-token";
import { WRAPPED_SOL_MINT } from "@metaplex-foundation/js";

async function tokenBalance(
  associate_pub_key: PublicKey,
  tokenProgram: PublicKey = TOKEN_PROGRAM_ID
): Promise<anchor.BN> {
  try {
    const associateAccount = await getAccount(
      this.provider.connection,
      associate_pub_key,
      "confirmed",
      tokenProgram
    );
    return new anchor.BN(associateAccount.amount.toString());
  } catch (error) {
    return new anchor.BN(0);
  }
}

export async function i_deposit(client: Client) {
  // YVumnRgzQG3Qng2qiEaxTx4aZzSwZaUi3bv7L4W2YjK: 4hDD83GZwmEhVzPED5tHChFKBJczUhw8HbzX48mR1dhEcJXz2PdhqAowVNtgzAz7dQ7ZZ2WtpgQPJvaGghmefNwT

  let { program_id } = parseCommandLineArgs();
  const args: any = afArgs["i_deposit"];
  client = client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });

  const trecipient = new PublicKey(
    "YVumnRgzQG3Qng2qiEaxTx4aZzSwZaUi3bv7L4W2YjK"
  );
  console.log(client.deployer.publicKey);
  console.log(WRAPPED_SOL_MINT);
  console.log(NATIVE_MINT);

  const ba = await tokenBalance(
    client.getAssociatedTokenAccount(
      WRAPPED_SOL_MINT,
      client.deployer.publicKey,
      TOKEN_PROGRAM_ID
    )
  );
  console.log(ba.toNumber());
  return;

  const t = await transferChecked(
    client.provider.connection,
    client.deployer,
    client.getAssociatedTokenAccount(
      WRAPPED_SOL_MINT,
      client.deployer.publicKey,
      TOKEN_PROGRAM_ID
    ),
    WRAPPED_SOL_MINT,
    client.getAssociatedTokenAccount(
      WRAPPED_SOL_MINT,
      trecipient,
      TOKEN_PROGRAM_ID
    ),
    client.deployer,
    ba.toNumber(),
    9,
    [],
    {
      "commitment": "confirmed",
    }
  );
  console.log(t);

  return;
  const depositData = {
    partnerId: new anchor.BN(args.partner_id),
    amount: new anchor.BN(args.amount),
    destAmount: new anchor.BN(args.dest_amount),
    srcToken: new PublicKey(args.src_token),
    refundRecipient: args.refund_recipient
      ? new PublicKey(args.refund_recipient)
      : args.src_token == "11111111111111111111111111111111"
      ? client.deployer.publicKey
      : (
          await client.getOrCreateAssociatedTokenAccount(
            new PublicKey(args.src_token),
            client.deployer.publicKey
          )
        ).address,
    destChainIdBytes: Array.from(ethers.getBytes(args.dest_chain_id_bytes)),
    decimals: args.decimals ? args.decimals : null,
  };
  const dstToken = Buffer.from(ethers.getBytes(args.dst_token));
  const recipient = Buffer.from(ethers.getBytes(args.recipient));
  const { signature, fundDepositedEvent } = await client.iDeposit(
    depositData,
    dstToken,
    recipient
  );
  const txReceipt = await client.getTranactionReceipt(signature);
  console.log(
    "FundDeposited Completed With Signature: ",
    signature,
    ", Slot: ",
    txReceipt.slot
  );
  console.log("FundDepositedEvent: ", fundDepositedEvent);
}

export async function i_deposit_message(client: Client) {
  let { program_id } = parseCommandLineArgs();
  const args: any = afArgs["i_deposit_message"];
  client = client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });
  const depositData = {
    partnerId: new anchor.BN(args.partner_id),
    amount: new anchor.BN(args.amount),
    destAmount: new anchor.BN(args.dest_amount),
    srcToken: new PublicKey(args.src_token),
    refundRecipient: args.refund_recipient
      ? new PublicKey(args.refund_recipient)
      : args.src_token == "11111111111111111111111111111111"
      ? client.deployer.publicKey
      : (
          await client.getOrCreateAssociatedTokenAccount(
            new PublicKey(args.src_token),
            client.deployer.publicKey
          )
        ).address,
    destChainIdBytes: Array.from(ethers.getBytes(args.dest_chain_id_bytes)),
    decimals: args.decimals ? args.decimals : null,
  };
  const dstToken = Buffer.from(ethers.getBytes(args.dst_token));
  const recipient = Buffer.from(ethers.getBytes(args.recipient));
  const packet = Buffer.from(ethers.getBytes(args.message));
  const { signature, fundDepositedMessageEvent } = await client.iDepositMessage(
    depositData,
    dstToken,
    recipient,
    packet
  );
  const txReceipt = await client.getTranactionReceipt(signature);
  console.log(
    "FundDepositedMessage Completed With Signature: ",
    signature,
    ", Slot: ",
    txReceipt.slot
  );
  console.log("FundDepositedMessageEvent: ", fundDepositedMessageEvent);
}

export async function i_relay(client: Client) {
  let { program_id } = parseCommandLineArgs();
  const args: any = afArgs["i_relay"];
  client = client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });
  const relayData = {
    amount: new anchor.BN(args.amount),
    srcChainId: Array.from(ethers.getBytes(args.src_chain_id)),
    depositId: new anchor.BN(args.deposit_id),
    decimals: args.decimals ? args.decimals : null,
  };
  const { signature, iRelayEvent } = await client.iRelay(
    relayData,
    new PublicKey(
      ethers.getBytes(
        args.recipient.startsWith("0x") ? args.recipient : `0x${args.recipient}`
      )
    ),
    new PublicKey(args.dst_token),
    args.forwarder_evm_address
  );
  console.log("FundPaid Completed With Signature: ", signature);
  console.log("FundPaidEvent: ", iRelayEvent);
}

export async function i_relay_message(client: Client) {
  let { program_id, message_handler_program_id } = parseCommandLineArgs();
  const args: any = afArgs["i_relay_message"];
  client = client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
    messageHandlerProgramId: message_handler_program_id
      ? new PublicKey(message_handler_program_id)
      : new PublicKey(afArgs.messageHandler),
  });

  const relayMessageData = {
    handlerProgram: client.messageHandlerInstance.programId,
    handlerAccount: client.messageHandlerPdas.messageHandlerAccount.account,
    recipient: client.messageHandlerPdas.messageHandlerAccount.account,
    dstToken: new PublicKey(args.dst_token),
    amount: new anchor.BN(args.amount),
    srcChainId: Array.from(ethers.getBytes(args.src_chain_id)),
    depositId: new anchor.BN(args.deposit_id),
    decimals: args.decimals ? args.decimals : null,
  };

  const remainingAccounts = [
    {
      pubkey: client.deployer.publicKey,
      isSigner: false,
      isWritable: true,
    },
    {
      pubkey: client.deployer.publicKey,
      isSigner: false,
      isWritable: true,
    },
  ];
  const { signature, fundsPaidWithMessageEvent } = await client.iRelayMessage(
    relayMessageData,
    remainingAccounts,
    args.forwarder_evm_address,
    Array.from(ethers.getBytes(args.message))
  );
  console.log("FundPaidMessage Completed With Signature: ", signature);
  console.log("FundPaidMessageEvent: ", fundsPaidWithMessageEvent);
}

export async function i_deposit_info(client: Client) {
  let { program_id } = parseCommandLineArgs();
  const args: any = afArgs["i_deposit_info"];
  client = client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });
  const { signature, depositInfoUpdateEvent } = await client.iDepositInfo(
    new PublicKey(args.src_token),
    new anchor.BN(args.fee_amount),
    new anchor.BN(args.deposit_id),
    Boolean(args.withdraw),
    args.decimals ? Number(args.decimals) : null
  );
  const txReceipt = await client.getTranactionReceipt(signature);
  console.log(
    "DepositInfoUpdate Completed With Signature: ",
    signature,
    ", Slot: ",
    txReceipt.slot
  );
  console.log("DepositInfoUpdateEvent: ", depositInfoUpdateEvent);
}

export async function rescue(client: Client) {
  let { program_id } = parseCommandLineArgs();
  const args: any = afArgs["rescue"];
  client = client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });
  const signature = await client.rescue(
    new PublicKey(args.token),
    new anchor.BN(args.amount ? args.amount : 0),
    new PublicKey(args.recipient ? args.recipient : client.deployer.publicKey),
    new PublicKey(args.programId),
    args.decimals ? Number(args.decimals) : null
  );
  const txReceipt = await client.getTranactionReceipt(signature);
  console.log("Rescued With: ", signature, ", Slot: ", txReceipt.slot);
}

export async function pauseOrUnpause(client: Client) {
  let { program_id, pause } = parseCommandLineArgs();
  const args: any = afArgs["rescue"];
  client = client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });
  const signature = await client.pauseOrUnpause(getBoolean(pause));
  const txReceipt = await client.getTranactionReceipt(signature);
  console.log(
    `${getBoolean(pause) ? "Paused" : "UnPaused"}`,
    " With: ",
    signature,
    ", Slot: ",
    txReceipt.slot
  );
}

export async function grantRole(client: Client) {
  let { role, program_id, admin, grantee_pub_key } = parseCommandLineArgs();
  client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });
  let data: any;
  if (getBoolean(admin))
    data = await client.grantAdminRole(
      role,
      grantee_pub_key
        ? new PublicKey(grantee_pub_key)
        : client.deployer.publicKey
    );
  else
    data = await client.grantRole(
      role,
      grantee_pub_key
        ? new PublicKey(grantee_pub_key)
        : client.deployer.publicKey
    );
  console.log("Role Granted: ", data.sig);
}

export async function revokeRole(client: Client) {
  let { revokee_role_pub_key, role, program_id, admin } =
    parseCommandLineArgs();
  client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });
  let data: any;
  if (getBoolean(admin))
    data = await client.revokeAdminRole(
      role,
      revokee_role_pub_key
        ? new PublicKey(revokee_role_pub_key)
        : client.deployer.publicKey
    );
  else
    data = await client.revokeRole(
      role,
      revokee_role_pub_key
        ? new PublicKey(revokee_role_pub_key)
        : client.deployer.publicKey
    );
  console.log("Role Revoked: ", data.sig);
}

function getBoolean(is: string): boolean {
  if (!is) return false;
  if (is.toLowerCase() == "true") return true;
  if (is.toLowerCase() == "false") return false;
  if (Number(is) != 0) return true;
  return false;
}
