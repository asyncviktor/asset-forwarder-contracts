import { PublicKey, sendAndConfirmTransaction } from "@solana/web3.js";
import { Client } from "../utils/client";
import { parseCommandLineArgs } from "../utils/utils";
import afArgs from "./config/asset-forwarder.json";
import * as anchor from "@coral-xyz/anchor";
import { ethers } from "ethers";
import { TOKEN_2022_PROGRAM_ID } from "@solana/spl-token";

export async function i_deposit(client: Client) {
  let { program_id } = parseCommandLineArgs();
  const args: any = afArgs["i_deposit"];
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
    args.forwarder_router_address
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
    recipient: (
      await client.getOrCreateAssociatedTokenAccount(
        new PublicKey(args.dst_token),
        client.messageHandlerInstance.programId
      )
    ).address,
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
    args.forwarder_router_address,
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

export async function grantRole(client: Client) {
  let { grantee_role_pub_key, role, program_id } = parseCommandLineArgs();
  client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });

  //   const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  //   const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
  //     [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
  //     af_program.programId
  //   );
  //   const [resourceSetterAccountPDA] =
  //     anchor.web3.PublicKey.findProgramAddressSync(
  //       [anchor.utils.bytes.utf8.encode(role), granteeRolePubKey.toBuffer()],
  //       af_program.programId
  //     );
  //   return await af_program.methods
  //     .grantRole(role, signer.publicKey)
  //     .accounts({
  //       signer: signer.publicKey,
  //       adminPdaAccount: adminPdaPubKey,
  //       granteeRoleAccount: resourceSetterAccountPDA,
  //       systemProgram: SystemProgram.programId,
  //     })
  //     .signers([signer])
  //     .rpc({
  //       commitment: "confirmed",
  // });
}

export async function revokeRole(client: Client) {
  let { revokee_role_pub_key, role, program_id } = parseCommandLineArgs();
  client.connect({
    assetForwarderProgramId: program_id
      ? new PublicKey(program_id)
      : new PublicKey(afArgs.assetForwarder),
  });

  //   const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  //   const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
  //     [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
  //     af_program.programId
  //   );
  //   const [revokeeRolePDAPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
  //     [anchor.utils.bytes.utf8.encode(role), revokeeRolePubKey.toBuffer()],
  //     af_program.programId
  //   );
  //   return await af_program.methods
  //     .revokeRole(role, signer.publicKey)
  //     .accounts({
  //       recipient: signer.publicKey,
  //       signer: signer.publicKey,
  //       adminPdaAccount: adminPdaPubKey,
  //       revokeeRoleAccount: revokeeRolePDAPubKey,
  //       systemProgram: SystemProgram.programId,
  //     })
  //     .signers([signer])
  //     .rpc({
  //       commitment: "confirmed",
  //     });
}
