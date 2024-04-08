import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { Keypair } from "@solana/web3.js";
import { RESOURCE_SETTER, parseCommandLineArgs } from "../../utils/utils";
import { getClustorConfig } from "../../utils/network.config";
import { ethers } from "ethers";
import { PublicKey } from "@metaplex-foundation/js";
import { ExternalBridge } from "../../target/types/external_bridge";
require("dotenv").config();

// ts-node ./scripts/external-bridge/set_dst_details.ts --network devnet --domain_id 1 --fee 1 --dst_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000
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
  let { network, domain_id, fee, dst_chain_id_bytes } = parseCommandLineArgs();
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(clustorConfig.url);
  anchor.setProvider(provider);

  if (!domain_id) throw new Error("pass domain_id, --domain_id");
  if (!dst_chain_id_bytes)
    throw new Error("pass dst_chain_id_bytes, --dst_chain_id_bytes");
  if (!fee) throw new Error("pass fee, --fee");

  const external_bridge_program = anchor.workspace
    .ExternalBridge as Program<ExternalBridge>;
  dst_chain_id_bytes = new PublicKey(
    Array.from(
      ethers.getBytes(
        dst_chain_id_bytes.startsWith("0x")
          ? dst_chain_id_bytes
          : `0x${dst_chain_id_bytes}`
      )
    )
  );

  const [dstDetails] = anchor.web3.PublicKey.findProgramAddressSync(
    [dst_chain_id_bytes.toBuffer()],
    external_bridge_program.programId
  );
  const [resourceSetterAccount] = anchor.web3.PublicKey.findProgramAddressSync(
    [
      anchor.utils.bytes.utf8.encode(RESOURCE_SETTER),
      signer.publicKey.toBuffer(),
    ],
    external_bridge_program.programId
  );

  const tx = await external_bridge_program.methods
    .setDstDetails(dst_chain_id_bytes, domain_id, new anchor.BN(fee))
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
