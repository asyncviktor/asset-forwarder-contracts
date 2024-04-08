import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { ExternalBridge } from "../../../target/types/external_bridge";
import { Keypair, PublicKey, SystemProgram } from "@solana/web3.js";
import { ADMIN } from "../../../utils/utils";

export async function grantRole(
  signer: Keypair,
  provider: anchor.AnchorProvider,
  granteeRolePubKey: PublicKey,
  role: string
): Promise<string> {
  const external_bridge_program = anchor.workspace
    .ExternalBridge as Program<ExternalBridge>;
  const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
    external_bridge_program.programId
  );
  const [resourceSetterAccountPDA] =
    anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode(role), granteeRolePubKey.toBuffer()],
      external_bridge_program.programId
    );
  return await external_bridge_program.methods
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
  const external_bridge_program = anchor.workspace
    .ExternalBridge as Program<ExternalBridge>;
  const [adminPdaPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(ADMIN), signer.publicKey.toBuffer()],
    external_bridge_program.programId
  );
  const [revokeeRolePDAPubKey] = anchor.web3.PublicKey.findProgramAddressSync(
    [anchor.utils.bytes.utf8.encode(role), revokeeRolePubKey.toBuffer()],
    external_bridge_program.programId
  );
  return await external_bridge_program.methods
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
