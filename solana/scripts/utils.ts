import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { Keypair, PublicKey, SystemProgram } from "@solana/web3.js";
import { ADMIN } from "../utils/utils";

export async function grantRole(
  signer: Keypair,
  provider: anchor.AnchorProvider,
  granteeRolePubKey: PublicKey,
  role: string
): Promise<string> {
  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
    af_program.programId
  );
  const [resourceSetterAccountPDA] =
    anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode(role), granteeRolePubKey.toBuffer()],
      af_program.programId
    );
  return await af_program.methods
    .grantRole(role, signer.publicKey)
    .accounts({
      signer: signer.publicKey,
      adminPdaAccount: adminPdaPubKey,
      granteeRoleAccount: resourceSetterAccountPDA,
      systemProgram: SystemProgram.programId,
    })
    .signers([signer])
    .rpc({
      commitment: "confirmed",
    });
}

export async function revokeRole(
  signer: Keypair,
  provider: anchor.AnchorProvider,
  revokeeRolePubKey: PublicKey,
  role: string
): Promise<string> {
  const af_program = anchor.workspace.AssetForwarder as Program<AssetForwarder>;
  const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
    af_program.programId
  );
  const [revokeeRolePDAPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(role), revokeeRolePubKey.toBuffer()],
    af_program.programId
  );
  return await af_program.methods
    .revokeRole(role, signer.publicKey)
    .accounts({
      recipient: signer.publicKey,
      signer: signer.publicKey,
      adminPdaAccount: adminPdaPubKey,
      revokeeRoleAccount: revokeeRolePDAPubKey,
      systemProgram: SystemProgram.programId,
    })
    .signers([signer])
    .rpc({
      commitment: "confirmed",
    });
}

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
