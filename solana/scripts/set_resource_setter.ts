import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { Keypair, PublicKey, SystemProgram } from "@solana/web3.js";
import { ADMIN, RESOURCE_SETTER } from "../utils/utils";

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
    .grantRole(RESOURCE_SETTER, signer.publicKey)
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
    .revokeRole(RESOURCE_SETTER, signer.publicKey)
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

(async () => {
  const signer = Keypair.fromSecretKey(
    Uint8Array.from([
      169, 109, 186, 109, 255, 73, 157, 223, 151, 232, 74, 44, 117, 113, 148,
      249, 58, 48, 50, 0, 125, 121, 132, 202, 243, 103, 40, 184, 33, 21, 161,
      228, 229, 87, 40, 141, 185, 153, 98, 182, 237, 50, 196, 204, 42, 224, 70,
      138, 142, 15, 190, 99, 244, 16, 63, 81, 195, 241, 100, 14, 45, 139, 214,
      136,
    ])
  );
  console.log("signer: ", signer.publicKey.toBase58());

  const provider = anchor.AnchorProvider.local("https://api.devnet.solana.com");
  anchor.setProvider(provider);
  const tx = await grantRole(
    signer,
    provider,
    signer.publicKey,
    RESOURCE_SETTER
  );
  console.log("grantRole: ", tx);
})();
