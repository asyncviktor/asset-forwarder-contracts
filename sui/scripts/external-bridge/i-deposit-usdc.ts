import dotenv from "dotenv";
const { Ed25519Keypair } = require("@mysten/sui.js/keypairs/ed25519");
import { getFullnodeUrl, SuiClient } from "@mysten/sui.js/client";
// import { Keypair, Signer } from "@mysten/sui.js/dist/cjs/cryptography";
import {
  TransactionBlock,
  TransactionObjectArgument,
} from "@mysten/sui.js/transactions";
require("dotenv").config();
import { ethers } from "ethers";
import { parseCommandLineArgs } from "../utils";
const { BCS, getSuiMoveConfig } = require("@mysten/bcs");
import assert from "assert";

dotenv.config();

(async () => {
  let { net, env, type, private_key } = parseCommandLineArgs();
  if (!net) throw new Error("network undefined, pass as --net");

  if (!type)
    throw new Error(
      "Please provide type --type ...type, can be `irelay, ireceive, isend`"
    );

  if (!private_key) {
    private_key = process.env.PRIVATE_KEY;
    if (!private_key) throw new Error("provide private key");
  }
  const signer = Ed25519Keypair.fromSecretKey(
    Uint8Array.from(
      ethers.getBytes(
        private_key.startsWith("0x") ? private_key : `0x${private_key}`
      )
    )
  );
  const rpcUrl = getFullnodeUrl(net);
  // create a client connected to devnet
  const client = new SuiClient({ url: rpcUrl });

  // Create DepositForBurn tx
  const depositForBurnTx = new TransactionBlock();

  // Split USDC to send in depositForBurn call
  const ownedCoins = await client.getAllCoins({ owner: signer.toSuiAddress() });
  const usdcStruct = ownedCoins.data.find((c) => c.coinType.includes(usdcId));
  if (!usdcStruct || Number(usdcStruct.balance) < USDC_AMOUNT) {
    throw new Error("Insufficient tokens in wallet to initiate transfer.");
  }

  const [coin] = depositForBurnTx.splitCoins(usdcStruct.coinObjectId, [
    USDC_AMOUNT,
  ]);

  // Create the deposit_for_burn move call
  depositForBurnTx.moveCall({
    target: `${tokenMessengerMinterId}::deposit_for_burn::deposit_for_burn`,
    arguments: [
      depositForBurnTx.object(coin), // Coin<USDC>
      depositForBurnTx.pure.u32(DESTINATION_DOMAIN), // destination_domain
      depositForBurnTx.pure.address(evmUserAddress), // mint_recipient
      depositForBurnTx.object(tokenMessengerMinterStateId), // token_messenger_minter state
      depositForBurnTx.object(messageTransmitterStateId), // message_transmitter state
      depositForBurnTx.object("0x403"), // deny_list id, fixed address
      depositForBurnTx.object(treasuryId), // treasury object Treasury<USDC>
    ],
    typeArguments: [`${usdcId}::usdc::USDC`],
  });

  // Broadcast the transaction
  console.log("Broadcasting sui deposit_for_burn tx...");
  const depositForBurnOutput = await executeTransactionHelper({
    client: client,
    signer: signer,
    transaction: depositForBurnTx,
  });
  assert(!depositForBurnOutput.errors);
  console.log(
    `deposit_for_burn transaction successful: 0x${depositForBurnOutput.digest} \n`
  );

  // Get USDC balance changes (optional)
  const suiUsdcBalanceChange = depositForBurnOutput.balanceChanges?.find((b) =>
    b.coinType.includes(usdcId)
  );
  const balances = await client.getAllBalances({
    owner: signer.toSuiAddress(),
  });
  const usdcBalance = balances.find((b) =>
    b.coinType.includes(usdcId)
  )?.totalBalance;

  // Get the message emitted from the tx
  const messageRaw: Uint8Array = (
    depositForBurnOutput.events?.find((event) =>
      event.type.includes("send_message::MessageSent")
    )?.parsedJson as any
  ).message;
  const messageBuffer = Buffer.from(messageRaw);
  const messageHex = `0x${messageBuffer.toString("hex")}`;
  const messageHash = ethers.keccak256(messageHex);
  console.log(`Message hash: ${messageHash}`);
})();
