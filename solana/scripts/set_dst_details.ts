import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { Keypair } from "@solana/web3.js";
import { RESOURCE_SETTER, parseCommandLineArgs } from "../utils/utils";
import { getClustorConfig } from "../utils/network.config";
import { ethers } from "ethers";
require("dotenv").config();

// ts-node ./scripts/set_dst_details.ts --network devnet --domain_id 0 --fee 1
(async () => {
  const privateKey = process.env.PRIVATE_KEY;
  if (!privateKey) throw new Error("provide PRIVATE_KEY in .env");
  const signer = process.env.PRIVATE_KEY.startsWith("[")
    ? Keypair.fromSecretKey(
        Uint8Array.from(JSON.parse(privateKey.replace(/\s+/g, "")))
      )
    : Keypair.fromSecretKey(
        ethers.getBytes(
          privateKey.startsWith("0x") ? privateKey : `0x${privateKey}`
        )
      );
  let { network, domain_id, fee } = parseCommandLineArgs();
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(clustorConfig.url);
  anchor.setProvider(provider);

  if (!domain_id) throw new Error("pass domain_id, --domain_id");
  if (!fee) throw new Error("pass fee, --fee");

  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  const [dstDetails] = anchor.web3.PublicKey.findProgramAddressSync(
    [new anchor.BN(domain_id).toBuffer("le", 4)],
    af_program.programId
  );
  const [resourceSetterAccount] = anchor.web3.PublicKey.findProgramAddressSync(
    [
      anchor.utils.bytes.utf8.encode(RESOURCE_SETTER),
      signer.publicKey.toBuffer(),
    ],
    af_program.programId
  );

  const tx = await af_program.methods
    .setDstDetails(domain_id, new anchor.BN(fee))
    .accounts({
      dstDetails,
      signer: signer.publicKey,
      resourceSetterAccount,
    })
    .signers([signer])
    .rpc({
      commitment: "confirmed",
    })
    .catch(console.log);
  console.log("setDstDetails: ", tx);
})();
