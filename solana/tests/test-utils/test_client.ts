import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import {
  ACCCOUNT_MANAGER,
  ADMIN,
  PAUSER,
  RESOURCE_SETTER,
  getEvent,
  getPayer,
  readEvents,
} from "./utils";
import {
  AccountMeta,
  ComputeBudgetProgram,
  Keypair,
  PublicKey,
  Signer,
  SystemProgram,
  Transaction,
  TransactionInstruction,
  sendAndConfirmTransaction,
} from "@solana/web3.js";
import { AssetForwarder } from "../../target/types/asset_forwarder";
import {
  ExtensionType,
  createInitializeMintInstruction,
  createInitializePermanentDelegateInstruction,
  mintTo,
  createAccount,
  getMintLen,
  TOKEN_2022_PROGRAM_ID,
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
  setAuthority,
  getMintCloseAuthority,
  AuthorityType,
  getAssociatedTokenAddress,
  Account,
  createMintToInstruction,
  createRevokeInstruction,
} from "@solana/spl-token";
import type { TokenMetadata } from "@solana/spl-token-metadata";
import {
  createInitializeInstruction,
  pack,
  createUpdateFieldInstruction,
  createRemoveKeyInstruction,
} from "@solana/spl-token-metadata";
import { assert } from "chai";
import { ethers } from "ethers";
import { HexString } from "ethers/lib.commonjs/utils/data";
import { MessageHandler } from "../../target/types/message_handler";
import {
  ADMIN_SEED,
  DEFAULT_ROLE_ADMIN_SEED,
  PACKET_SEED_PREFIX,
} from "../../utils/utils";

interface Token {
  mint: PublicKey;
  name: string;
  decimal: number;
  deployerAssociatePda: PublicKey;
  mintKeyPair: Keypair;
  isMintable: boolean;
  assetForwarderAssociatePda: PublicKey;
}

export class TestClient {
  provider: anchor.AnchorProvider = anchor.AnchorProvider.local();
  // Constants
  routeDecimal: number = 9;
  routeNameAndSymbol: string = "ROUTE";
  chunkLimit: number = 800;
  signatureValidationLimit: number = 10;
  routerMiddlewareBase: string;

  // RouterChain Instance
  //SEEDS
  authoritySeed = anchor.utils.bytes.utf8.encode("authority");
  eventAuthoritySeed = anchor.utils.bytes.utf8.encode("__event_authority");
  assetForwarderSeed = anchor.utils.bytes.utf8.encode("asset_forwarder");
  messageHandlerAccountSeed = anchor.utils.bytes.utf8.encode("message_handler");

  // Accounts
  deployer: Keypair;
  pauser: Keypair;
  recipient: Keypair;
  mintKeypair: Keypair;
  gatewayCurrentValsetAccount: PublicKey;
  gatewayAccount: PublicKey;
  gatewayAdminPdaPubKey: PublicKey;
  gatewayAuthority: PublicKey;
  routeMint: PublicKey;
  deployerAssociateAccount: PublicKey;
  dappVaultPubKey: PublicKey;
  assetForwarderAdminPdaAccount: PublicKey;
  assetForwarderResourceSetterPdaAccount: PublicKey;
  assetForwarderPauserPdaAccount: PublicKey;
  dapp_account = anchor.web3.Keypair.generate();
  asmAccount: PublicKey;
  gatewayEventAuthorityAccount: PublicKey;
  assetForwarderAuthorityAccount: PublicKey;
  assetForwarderEventAuthorityAccount: PublicKey;
  assetForwarderAccount: PublicKey;
  messageHandlerAccount: PublicKey;
  assetForwarderAccountManagerAccount: PublicKey;

  // Program
  asset_forwarder_program = anchor.workspace
    .AssetForwarder as Program<AssetForwarder>;
  message_handler_program = anchor.workspace
    .MessageHandler as Program<MessageHandler>;

  tokens: { [symbol: string]: Token }; // {"SYMBOL": {mint:"", name:"", decimal: "", deployerAssociatePda: ""}}

  constructor(noOfValidators?: number) {
    anchor.setProvider(this.provider);
  }

  async init() {
    this.tokens = {};
    this.deployer = await getPayer();
    this.pauser = anchor.web3.Keypair.generate();
    this.mintKeypair = anchor.web3.Keypair.generate();
    this.recipient = anchor.web3.Keypair.generate();

    // asset-forwarder
    [this.assetForwarderAuthorityAccount] =
      anchor.web3.PublicKey.findProgramAddressSync(
        [this.authoritySeed],
        this.asset_forwarder_program.programId
      );
    [this.assetForwarderEventAuthorityAccount] =
      anchor.web3.PublicKey.findProgramAddressSync(
        [this.eventAuthoritySeed],
        this.asset_forwarder_program.programId
      );
    [this.assetForwarderAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [this.assetForwarderSeed],
      this.asset_forwarder_program.programId
    );

    [this.messageHandlerAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [this.messageHandlerAccountSeed],
      this.message_handler_program.programId
    );
  }

  async initNonMintableToken(
    symbol: string,
    name: string,
    decimal: number,
    amount: anchor.BN,
    mintTo: PublicKey,
    uri: string = ""
  ) {
    if (this.tokens && this.tokens[symbol])
      assert(false, "Already Initialized");
    const mintKeyPair = anchor.web3.Keypair.generate();
    this.tokens[symbol] = {
      mintKeyPair,
      mint: mintKeyPair.publicKey,
      name,
      decimal,
      isMintable: false,
      deployerAssociatePda: new PublicKey(0),
      assetForwarderAssociatePda: getAssociatedTokenAddressSync(
        mintKeyPair.publicKey,
        this.assetForwarderAccount,
        true,
        TOKEN_2022_PROGRAM_ID,
        ASSOCIATED_TOKEN_PROGRAM_ID
      ),
    };
    const supply = BigInt(
      amount.mul(new anchor.BN(10).pow(new anchor.BN(decimal))).toString()
    );
    // https://github.dev/solana-labs/solana-program-library/tree/master/token/program
    const metadata: TokenMetadata = {
      mint: mintKeyPair.publicKey,
      name: name,
      symbol: symbol,
      uri,
      additionalMetadata: [], //["new-field", "new-value"]
    };
    const mintLen = getMintLen([ExtensionType.MetadataPointer]);
    const metadataLen = TYPE_SIZE + LENGTH_SIZE + pack(metadata).length;
    const mintLamports =
      await this.provider.connection.getMinimumBalanceForRentExemption(
        mintLen + metadataLen
      );

    const associatedTokenAddress = getAssociatedTokenAddressSync(
      mintKeyPair.publicKey,
      mintTo,
      false,
      TOKEN_2022_PROGRAM_ID,
      ASSOCIATED_TOKEN_PROGRAM_ID
    );
    // https://solana.stackexchange.com/questions/9407/solana-token2022-metadata/9412#9412
    const mintTransaction = new Transaction().add(
      SystemProgram.createAccount({
        fromPubkey: this.deployer.publicKey,
        newAccountPubkey: mintKeyPair.publicKey,
        space: mintLen,
        lamports: mintLamports,
        programId: TOKEN_2022_PROGRAM_ID,
      }),
      createInitializeMetadataPointerInstruction(
        mintKeyPair.publicKey,
        this.deployer.publicKey,
        mintKeyPair.publicKey,
        TOKEN_2022_PROGRAM_ID
      ),
      createInitializeMintInstruction(
        mintKeyPair.publicKey,
        decimal,
        this.deployer.publicKey,
        null,
        TOKEN_2022_PROGRAM_ID
      ),
      createInitializeInstruction({
        programId: TOKEN_2022_PROGRAM_ID,
        mint: mintKeyPair.publicKey,
        metadata: mintKeyPair.publicKey,
        name: metadata.name,
        symbol: metadata.symbol,
        uri: metadata.uri,
        mintAuthority: this.deployer.publicKey,
        updateAuthority: this.deployer.publicKey,
      }),
      createAssociatedTokenAccountInstruction(
        this.deployer.publicKey,
        associatedTokenAddress,
        this.deployer.publicKey,
        mintKeyPair.publicKey,
        TOKEN_2022_PROGRAM_ID,
        ASSOCIATED_TOKEN_PROGRAM_ID
      ),
      createMintToInstruction(
        mintKeyPair.publicKey,
        associatedTokenAddress,
        this.deployer.publicKey,
        supply,
        [this.deployer],
        TOKEN_2022_PROGRAM_ID
      ),
      createRevokeInstruction(
        associatedTokenAddress,
        this.deployer.publicKey,
        [this.deployer],
        TOKEN_2022_PROGRAM_ID
      )
    );
    await sendAndConfirmTransaction(
      this.provider.connection,
      mintTransaction,
      [this.deployer, mintKeyPair],
      {
        commitment: "confirmed",
      }
    );
    const mintInfo = await getMint(
      this.provider.connection,
      mintKeyPair.publicKey,
      "confirmed",
      TOKEN_2022_PROGRAM_ID
    );
    this.tokens[symbol].mint = mintInfo.address;
    assert(mintInfo.decimals.toString() == decimal.toString(), "wrong decimal");
    const tokenMetadata = await getTokenMetadata(
      this.provider.connection,
      mintKeyPair.publicKey
    );
    assert(tokenMetadata.symbol == symbol, "Wrong Symbol");
    assert(tokenMetadata.name == name, "Wrong Name");
    this.tokens[symbol].deployerAssociatePda = associatedTokenAddress;
    assert(
      (await this.tokenBalance(associatedTokenAddress)).toString() ==
        supply.toString(),
      "Wrong Initial Balance"
    );
  }

  async initMessageHandler() {
    await this.message_handler_program.methods
      .initialize()
      .accounts({
        messageHandlerAccount: this.messageHandlerAccount,
        signer: this.deployer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .signers([this.deployer])
      .rpc({
        commitment: "confirmed",
      });
  }

  // deployer acts as deployer
  async initAssetForwarder(chainId: string, routerMiddlewareBase: string) {
    this.routerMiddlewareBase = routerMiddlewareBase;
    [this.assetForwarderAdminPdaAccount] =
      anchor.web3.PublicKey.findProgramAddressSync(
        [
          anchor.utils.bytes.utf8.encode("DEFAULT_ROLE_ADMIN"),
          this.deployer.publicKey.toBuffer(),
        ],
        this.asset_forwarder_program.programId
      );

    await this.asset_forwarder_program.methods
      .initialize(chainId, routerMiddlewareBase, this.deployer.publicKey)
      .accounts({
        assetForwarderAccount: this.assetForwarderAccount,
        signer: this.deployer.publicKey,
        authority: this.assetForwarderAuthorityAccount,
        defaultAdminRole: this.assetForwarderAdminPdaAccount,
        systemProgram: SystemProgram.programId,
      })
      .postInstructions([])
      .signers([this.deployer])
      .rpc({
        commitment: "confirmed",
      })
      .catch(console.log);
  }

  async grantAdminRole(
    role: string,
    granteeRole: PublicKey
  ): Promise<{
    sig: string;
    roleAccount: {
      account: PublicKey;
      bump: number;
    };
  }> {
    const roleAccount = anchor.web3.PublicKey.findProgramAddressSync(
      [
        anchor.utils.bytes.utf8.encode(role),
        ADMIN_SEED,
        granteeRole.toBuffer(),
      ],
      this.asset_forwarder_program.programId
    );
    return {
      sig: await this.asset_forwarder_program.methods
        .grantAdminRole(role, granteeRole)
        .accounts({
          signer: this.deployer.publicKey,
          defaultAdminRole: this.assetForwarderAdminPdaAccount,
          granteeRoleAccount: roleAccount[0],
          systemProgram: SystemProgram.programId,
        })
        .signers([this.deployer])
        .rpc({ "commitment": "confirmed" }),
      roleAccount: {
        account: roleAccount[0],
        bump: roleAccount[1],
      },
    };
  }

  async revokeAdminRole(
    role: string,
    revokeeRole: PublicKey
  ): Promise<{
    sig: string;
    revokeeRoleAccount: {
      account: PublicKey;
      bump: number;
    };
  }> {
    const roleAccount = anchor.web3.PublicKey.findProgramAddressSync(
      [
        anchor.utils.bytes.utf8.encode(role),
        ADMIN_SEED,
        revokeeRole.toBuffer(),
      ],
      this.asset_forwarder_program.programId
    );
    return {
      sig: await this.asset_forwarder_program.methods
        .revokeAdminRole(role, revokeeRole)
        .accounts({
          signer: this.deployer.publicKey,
          defaultAdminRole: this.assetForwarderAdminPdaAccount,
          revokeeRoleAccount: roleAccount[0],
          systemProgram: SystemProgram.programId,
        })
        .signers([this.deployer])
        .rpc({ "commitment": "confirmed" }),
      revokeeRoleAccount: {
        account: roleAccount[0],
        bump: roleAccount[1],
      },
    };
  }

  async grantRole(
    role: string,
    granteeAcc: PublicKey,
    signer: Signer = this.deployer
  ): Promise<{
    sig: string;
    signerRoleAdminAcc: {
      account: PublicKey;
      bump: number;
    };
    granteeRoleAcc: {
      account: PublicKey;
      bump: number;
    };
  }> {
    const signerRoleAdminAcc = anchor.web3.PublicKey.findProgramAddressSync(
      [
        anchor.utils.bytes.utf8.encode(role),
        ADMIN_SEED,
        signer.publicKey.toBuffer(),
      ],
      this.asset_forwarder_program.programId
    );
    const granteeRoleAcc = anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode(role), granteeAcc.toBuffer()],
      this.asset_forwarder_program.programId
    );
    return {
      sig: await this.asset_forwarder_program.methods
        .grantRole(role, granteeAcc)
        .accounts({
          signer: signer.publicKey,
          roleAdminAcc: signerRoleAdminAcc[0],
          granteeRoleAccount: granteeRoleAcc[0],
          systemProgram: SystemProgram.programId,
        })
        .signers([signer])
        .rpc({ "commitment": "confirmed" }),
      granteeRoleAcc: {
        account: granteeRoleAcc[0],
        bump: granteeRoleAcc[1],
      },
      signerRoleAdminAcc: {
        account: signerRoleAdminAcc[0],
        bump: signerRoleAdminAcc[1],
      },
    };
  }

  async revokeRole(
    role: string,
    revokeeAcc: PublicKey,
    signer: Signer = this.deployer
  ): Promise<{
    sig: string;
    signerRoleAdminAcc: {
      account: PublicKey;
      bump: number;
    };
    revokeeRoleAccount: {
      account: PublicKey;
      bump: number;
    };
  }> {
    const signerRoleAdminAcc = anchor.web3.PublicKey.findProgramAddressSync(
      [
        anchor.utils.bytes.utf8.encode(role),
        ADMIN_SEED,
        signer.publicKey.toBuffer(),
      ],
      this.asset_forwarder_program.programId
    );
    const revokeeRoleAccount = anchor.web3.PublicKey.findProgramAddressSync(
      [anchor.utils.bytes.utf8.encode(role), revokeeAcc.toBuffer()],
      this.asset_forwarder_program.programId
    );
    return {
      sig: await this.asset_forwarder_program.methods
        .revokeRole(role, revokeeAcc)
        .accounts({
          signer: signer.publicKey,
          roleAdminAcc: signerRoleAdminAcc[0],
          revokeeRoleAccount: revokeeRoleAccount[0],
          systemProgram: SystemProgram.programId,
        })
        .signers([signer])
        .rpc({ "commitment": "confirmed" }),
      revokeeRoleAccount: {
        account: revokeeRoleAccount[0],
        bump: revokeeRoleAccount[1],
      },
      signerRoleAdminAcc: {
        account: signerRoleAdminAcc[0],
        bump: signerRoleAdminAcc[1],
      },
    };
  }

  async approveChecked(
    mint: PublicKey,
    symbol: string,
    amount: anchor.BN,
    to: PublicKey
  ) {
    const tokenInfo = this.tokens[symbol];
    await approveChecked(
      this.provider.connection,
      this.deployer,
      mint,
      tokenInfo.deployerAssociatePda,
      to,
      this.deployer.publicKey,
      BigInt(amount.toString()),
      tokenInfo.decimal,
      [this.deployer],
      { commitment: "confirmed" },
      TOKEN_2022_PROGRAM_ID
    );
  }

  async routeBalance(associate_pub_key: PublicKey): Promise<anchor.BN> {
    const associateAccount = await getAccount(
      this.provider.connection,
      associate_pub_key,
      "confirmed",
      TOKEN_2022_PROGRAM_ID
    );
    return new anchor.BN(associateAccount.amount.toString());
  }

  async tokenBalance(
    associate_pub_key: PublicKey,
    tokenProgram: PublicKey = TOKEN_2022_PROGRAM_ID
  ): Promise<anchor.BN> {
    const associateAccount = await getAccount(
      this.provider.connection,
      associate_pub_key,
      "confirmed",
      tokenProgram
    );
    return new anchor.BN(associateAccount.amount.toString());
  }

  async mintRoute(recipient: PublicKey, amount: anchor.BN) {
    const supply = BigInt(
      amount
        .mul(new anchor.BN(10).pow(new anchor.BN(this.routeDecimal)))
        .toString()
    );
    const recipientAssociateAccount =
      await this.getOrCreateRouteAssociatedTokenAccount(recipient);
    await mintTo(
      this.provider.connection,
      this.deployer,
      this.routeMint,
      recipientAssociateAccount.address,
      this.deployer.publicKey,
      supply,
      [this.deployer],
      {
        commitment: "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    );
  }

  async getOrCreateRouteAssociatedTokenAccount(
    owner: PublicKey
  ): Promise<Account> {
    return await getOrCreateAssociatedTokenAccount(
      this.provider.connection,
      this.deployer,
      this.routeMint,
      owner,
      true,
      "confirmed",
      {
        commitment: "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    );
  }

  async grantTokenAuthority(
    authorityType: AuthorityType,
    newAuthority: PublicKey
  ) {
    await setAuthority(
      this.provider.connection,
      this.deployer,
      this.routeMint,
      this.deployer.publicKey,
      authorityType,
      newAuthority,
      [this.deployer],
      {
        "commitment": "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    );
  }

  /// pda
  getNewPdaAccount(prefix?: Uint8Array[]): {
    account: PublicKey;
    bump: number;
    seed: Buffer;
  } {
    const seed = this.getRandomSeed();
    const [account, bump] = anchor.web3.PublicKey.findProgramAddressSync(
      [...prefix, seed],
      this.asset_forwarder_program.programId
    );
    return {
      bump,
      account,
      seed,
    };
  }

  /// ARGS
  getRandomInt(min: number, max: number): number {
    min = Math.ceil(min);
    max = Math.floor(max);
    return Math.floor(Math.random() * (max - min + 1)) + min;
  }

  getRandomSeed(): Buffer {
    const randomBytes = ethers.randomBytes(this.getRandomInt(6, 16));
    return Buffer.from(randomBytes);
  }

  async createAssetForwarderPacketAccount(
    packet: Buffer,
    signer: Signer = this.deployer
  ): Promise<{
    packetAccount: PublicKey;
    packetSeed: Buffer;
  }> {
    const randomBytes = ethers.randomBytes(this.getRandomInt(6, 16));
    const packetSeed = Buffer.from(randomBytes);
    const [packetAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [PACKET_SEED_PREFIX, packetSeed],
      this.asset_forwarder_program.programId
    );
    await this.asset_forwarder_program.methods
      .initializePacketAccount(packetSeed, null)
      .accounts({
        packetAccount: packetAccount,
        signer: signer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .signers([signer])
      .postInstructions([
        await this.asset_forwarder_program.methods
          .appendPacketAccount(packetSeed, packet)
          .accounts({
            packetAccount: packetAccount,
            signer: signer.publicKey,
          })
          .instruction(),
      ])
      .rpc({
        commitment: "confirmed",
      });
    return {
      packetAccount,
      packetSeed,
    };
  }

  /// UTILS
  async getEvent(signature: string, programs: Program[], eventName: string) {
    const events = await readEvents(
      this.provider.connection,
      signature,
      programs
    );
    return getEvent(events, this.asset_forwarder_program.programId, eventName);
  }
}
