import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { sendAndConfirmTransaction, Transaction } from "@solana/web3.js";
import { getSigner, parseCommandLineArgs } from "../../utils/utils";
import { getClustorConfig } from "../../utils/network.config";
import { ethers } from "ethers";
import { PublicKey } from "@metaplex-foundation/js";
import { IDL } from "../../target/types/external_bridge";
require("dotenv").config();

// ts-node ./scripts/external-bridge/set_dst_details.ts --network solana-devnet --domain_id 1 --fee 1 --dst_chain_id_bytes 0x3433313133000000000000000000000000000000000000000000000000000000 --keypair ~/.config/solana/mainnet.json
(async () => {
  const privateKey = process.env.PRIVATE_KEY;
  if (!privateKey) throw new Error("provide PRIVATE_KEY in .env");
  const signer = await getSigner();
  let { network, domain_id, fee, dst_chain_id_bytes, program_id, url } =
    parseCommandLineArgs();
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(url ? url : clustorConfig.url);
  anchor.setProvider(provider);

  if (!domain_id) throw new Error("pass domain_id, --domain_id");
  if (!dst_chain_id_bytes)
    throw new Error("pass dst_chain_id_bytes, --dst_chain_id_bytes");
  if (!fee) throw new Error("pass fee, --fee");

  const externalBridgeProgram = new Program(
    IDL,
    new PublicKey(program_id),
    provider
  );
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
    externalBridgeProgram.programId
  );
  const [externalBridgeAccount] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode("external_bridge")],
    externalBridgeProgram.programId
  );
  const tx = await sendAndConfirmTransaction(
    provider.connection,
    new Transaction().add(
      await externalBridgeProgram.methods
        .setDstDetails(dst_chain_id_bytes, domain_id, new anchor.BN(fee))
        .accounts({
          externalBridgeAccount,
          dstDetails,
          signer: signer.publicKey,
        })
        .instruction()
    ),
    [signer],
    {
      "commitment": "confirmed",
    }
  );
  console.log("setDstDetails: ", tx);
})();
