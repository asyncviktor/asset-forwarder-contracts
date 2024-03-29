import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { PublicKey } from "@solana/web3.js";
import { BorshCoder, EventParser } from "@coral-xyz/anchor";

require("dotenv").config();

// ts-node ./scripts/test.ts --network devnet
(async () => {
  const provider = anchor.AnchorProvider.local("https://api.devnet.solana.com");
  anchor.setProvider(provider);

  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  const assetForwarderProgramId = new PublicKey(
    "CSrfADdJpb1TKT17nr1dTUKxorMjxqJyb37Vhf9unfNL"
  );
  const block = await provider.connection.getBlock(288023364, {
    commitment: "confirmed",
    maxSupportedTransactionVersion: 0,
  });

  for (let idx = 0; idx < block.transactions.length; idx++) {
    const { transaction, meta } = block.transactions[idx];
    const sig = transaction.signatures[0];
    const [x] = transaction.message.compiledInstructions;
    const programIdIndex = x.programIdIndex;
    // if err in tx
    if (meta.err) continue;

    // is called on asset forwarder
    if (
      transaction.message.getAccountKeys().get(programIdIndex).toBase58() ==
      assetForwarderProgramId.toBase58()
    ) {
      //@ts-ignore
      console.log(transaction.message.instructions);

      const eventParser = new EventParser(
        af_program.programId,
        new BorshCoder(af_program.idl)
      );
      // emitted from asset forwarder contract
      const [usdcEvent] = eventParser.parseLogs(meta.logMessages);
      console.log(usdcEvent);
      // get assestation info from usdc circle api
      const response1 = await getDepositForBurnMessageInfo(sig);
      console.log("depositForBurn message information:", response1.messages[0]);
      //Now all details exist and can be relayed to dst chain
    }
  }
})();

export const IRIS_API_URL =
  process.env.IRIS_API_URL ?? "https://iris-api-sandbox.circle.com";
export const SOLANA_SRC_DOMAIN_ID = 5;

// Fetches attestation from attestation service given the txHash
export const getDepositForBurnMessageInfo = async (txHash: string) => {
  console.log("Fetching messages for tx...", txHash);
  let attestationResponse: any = {};
  while (
    attestationResponse.error ||
    !attestationResponse.messages ||
    attestationResponse.messages?.[0]?.attestation === "PENDING"
  ) {
    const response = await fetch(
      `${IRIS_API_URL}/messages/${SOLANA_SRC_DOMAIN_ID}/${txHash}`
    );
    attestationResponse = await response.json();
    // Wait 2 seconds to avoid getting rate limited
    if (
      attestationResponse.error ||
      !attestationResponse.messages ||
      attestationResponse.messages?.[0]?.attestation === "PENDING"
    ) {
      await new Promise((r) => setTimeout(r, 2000));
    }
  }

  return attestationResponse;
};
