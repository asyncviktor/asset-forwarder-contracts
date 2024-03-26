import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { ethers } from "ethers";
import { Keypair, PublicKey } from "@solana/web3.js";
import {
  ADMIN,
  PAUSER,
  RESOURCE_SETTER,
  getAssetForwarderPda,
  parseCommandLineArgs,
} from "../utils/utils";
import { getClustorConfig } from "../utils/network.config";
import { grantRole } from "./utils";
require("dotenv").config();

// export ANCHOR_WALLET="/Users/priyanshu/.config/solana/id.json"
// ts-node ./scripts/init.ts --network "devnet" --args "solana-devnet,router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt,G2xsdjFczqthxBDxKAVjMreebRrFy8sePUk1FtgAaXAo"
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
  let { network, args } = parseCommandLineArgs();
  const clustorConfig = getClustorConfig(network);
  const provider = anchor.AnchorProvider.local(clustorConfig.url);
  anchor.setProvider(provider);

  const cargs = args.split(",");
  if (cargs.length != 3) throw new Error("wrong args passed");

  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  const [gatewayAuthority] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode("authority")],
    af_program.programId
  );
  const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
    af_program.programId
  );

  let sig = await af_program.methods
    .initialize(cargs[0], cargs[1], new PublicKey(cargs[2]))
    .accounts({
      assetForwarderAccount: getAssetForwarderPda(af_program.programId),
      signer: signer.publicKey,
      authority: gatewayAuthority,
      adminPdaAccount: adminPdaPubKey,
    })
    .signers([signer])
    .rpc({
      commitment: "confirmed",
    });
  console.log(
    "Program With Id: ",
    af_program.programId,
    ", Initiated With Sig: ",
    sig
  );
  sig = await grantRole(signer, provider, signer.publicKey, RESOURCE_SETTER);
  console.log("RESOURCE_SETTER role granted to signer with sig: ", sig);

  sig = await grantRole(signer, provider, signer.publicKey, PAUSER);
  console.log("PAUSER role granted to signer with sig: ", sig);
})();
