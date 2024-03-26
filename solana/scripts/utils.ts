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
