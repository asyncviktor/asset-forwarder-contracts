import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { ethers } from "ethers";
import {
  Keypair,
  Transaction,
  LAMPORTS_PER_SOL,
  sendAndConfirmTransaction,
  SystemProgram,
  Account,
  PublicKey,
} from "@solana/web3.js";
import {
  ExtensionType,
  createInitializeMintInstruction,
  createInitializePermanentDelegateInstruction,
  mintTo,
  createAccount,
  getMintLen,
  createMint,
  getAccount,
  createAssociatedTokenAccount,
  TYPE_SIZE,
  LENGTH_SIZE,
  createInitializeMetadataPointerInstruction,
  createAssociatedTokenAccountInstruction,
  getTokenMetadata,
  getOrCreateAssociatedTokenAccount,
  getMint,
  getAssociatedTokenAddressSync,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  approve,
  approveChecked,
  TOKEN_PROGRAM_ID,
} from "@solana/spl-token";
import { BorshCoder, EventParser, web3 } from "@coral-xyz/anchor";
import type { TokenMetadata } from "@solana/spl-token-metadata";
import {
  createInitializeInstruction,
  pack,
  createUpdateFieldInstruction,
  createRemoveKeyInstruction,
} from "@solana/spl-token-metadata";
import { BN, min } from "bn.js";
import assert from "assert";

/// Roles
export const ADMIN: string = "ADMIN";
export const PAUSER: string = "PAUSER";
export const RESOURCE_SETTER: string = "RESOURCE_SETTER";
export const MINTER: string = "MINTER";

// export ANCHOR_WALLET="/Users/priyanshu/.config/solana/id.json"
(async () => {
  const provider = anchor.AnchorProvider.local("https://api.devnet.solana.com");
  anchor.setProvider(provider);

  const signer = Keypair.fromSecretKey(
    Uint8Array.from([
      169, 109, 186, 109, 255, 73, 157, 223, 151, 232, 74, 44, 117, 113, 148,
      249, 58, 48, 50, 0, 125, 121, 132, 202, 243, 103, 40, 184, 33, 21, 161,
      228, 229, 87, 40, 141, 185, 153, 98, 182, 237, 50, 196, 204, 42, 224, 70,
      138, 142, 15, 190, 99, 244, 16, 63, 81, 195, 241, 100, 14, 45, 139, 214,
      136,
    ])
  );
  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;

  const [assetForwarderPdaPubKey] =
    anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode("asset_forwarder")],
      af_program.programId
    );
  console.log("Asset Forwarder PDA PubKey: ", assetForwarderPdaPubKey);

  const [gatewayAuthority] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode("authority")],
    af_program.programId
  );
  const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
    af_program.programId
  );

  const tx = await af_program.methods
    .initialize(
      "solana-testnet",
      "router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt",
      new PublicKey("G2xsdjFczqthxBDxKAVjMreebRrFy8sePUk1FtgAaXAo")
    )
    .accounts({
      assetForwarderAccount: assetForwarderPdaPubKey,
      signer: signer.publicKey,
      authority: gatewayAuthority,
      adminPdaAccount: adminPdaPubKey,
    })
    .signers([signer])
    .rpc({
      commitment: "confirmed",
    })
    .catch(console.log);
  console.log(tx);

  //   const account = await af_program.account.assetForwarderAccount.fetch(
  //     af_account.publicKey
  //   );
  //   assert(account.chainId == CHAIN_ID);
})();
