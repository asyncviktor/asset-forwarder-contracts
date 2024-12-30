import * as anchor from "@coral-xyz/anchor";
import { Program } from "@coral-xyz/anchor";
import {
  AccountMeta,
  ComputeBudgetProgram,
  Keypair,
  PublicKey,
  Signer,
  SystemProgram,
  Transaction,
  TransactionInstruction,
  TransactionMessage,
  VersionedTransaction,
  sendAndConfirmRawTransaction,
  sendAndConfirmTransaction,
} from "@solana/web3.js";
import {
  ExtensionType,
  createInitializeMintInstruction,
  getMintLen,
  TOKEN_2022_PROGRAM_ID,
  getAccount,
  TYPE_SIZE,
  LENGTH_SIZE,
  createInitializeMetadataPointerInstruction,
  createAssociatedTokenAccountInstruction,
  getTokenMetadata,
  getOrCreateAssociatedTokenAccount,
  getMint,
  getAssociatedTokenAddressSync,
  ASSOCIATED_TOKEN_PROGRAM_ID,
  Account,
  createMintToInstruction,
  createRevokeInstruction,
  TOKEN_PROGRAM_ID,
} from "@solana/spl-token";
import type { TokenMetadata } from "@solana/spl-token-metadata";
import { createInitializeInstruction, pack } from "@solana/spl-token-metadata";
import { assert } from "chai";
import { ethers } from "ethers";
import { getEvent, readEvents } from "../tests/test-utils/utils";
import {
  ADMIN_SEED,
  AssetForwarderPdas,
  CLAIM_MSG_HASH_SEED_PREFIX,
  DEFAULT_ROLE_ADMIN,
  DEFAULT_ROLE_ADMIN_SEED,
  I_RELAY_EXECUTION_SEED_PREFIX,
  MessageHandlerPdas,
  MulticallInstruction,
  PACKET_SEED_PREFIX,
  RoleAccountPdas,
  getAssetForwarderPdas,
  getIRelayMessageMsgHash,
  getIRelayMsgHash,
  getMessageHandlerPdas,
  getRoleAccountPdas,
  sleep,
} from "./utils";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { MessageHandler } from "../target/types/message_handler";
import { Multicall } from "../target/types/multicall";

export class ArgsClient {
  chunkLimit: number = 800;
  signatureValidationLimit: number = 10;

  message_handler_program = anchor.workspace
    .MessageHandler as anchor.Program<MessageHandler>;
  asset_forwarder_program = anchor.workspace
    .AssetForwarder as anchor.Program<AssetForwarder>;
  multicall_program = anchor.workspace.Multicall as anchor.Program<Multicall>;

  assetForwarderInstance: anchor.Program<AssetForwarder>;
  messageHandlerInstance: anchor.Program<MessageHandler>;
  multicallInstance: anchor.Program<Multicall>;
  provider: anchor.Provider;
  assetForwarderPdas: AssetForwarderPdas;
  messageHandlerPdas: MessageHandlerPdas;
  messageHandlerDeployerRoleAccount: RoleAccountPdas;
  assetForwarderDeployerRoleAccount: RoleAccountPdas;
  deployer: Signer;
  defaultAdminRole: PublicKey;

  constructor(
    provider: anchor.Provider,
    deployer: Signer,
    assetForwarderProgramId?: PublicKey,
    messageHandlerProgramId?: PublicKey,
    multicallProgramId?: PublicKey
  ) {
    this.deployer = deployer;
    this.provider = provider;
    [this.defaultAdminRole] = anchor.web3.PublicKey.findProgramAddressSync(
      [DEFAULT_ROLE_ADMIN_SEED, this.deployer.publicKey.toBuffer()],
      this.asset_forwarder_program.programId
    );

    if (assetForwarderProgramId) {
      this.assetForwarderInstance = new anchor.Program(
        this.asset_forwarder_program.idl,
        assetForwarderProgramId,
        provider
      );
      this.assetForwarderPdas = getAssetForwarderPdas(
        this.assetForwarderInstance
      );
      this.assetForwarderDeployerRoleAccount = getRoleAccountPdas(
        this.assetForwarderInstance,
        this.deployer.publicKey
      );
    }
    if (messageHandlerProgramId) {
      this.messageHandlerInstance = new anchor.Program(
        this.message_handler_program.idl,
        messageHandlerProgramId,
        provider
      );
      this.messageHandlerPdas = getMessageHandlerPdas(
        this.messageHandlerInstance
      );
    }
    if (multicallProgramId)
      this.multicallInstance = new anchor.Program(
        this.multicall_program.idl,
        multicallProgramId,
        provider
      );
  }

  getRandomInt(min: number, max: number): number {
    min = Math.ceil(min);
    max = Math.floor(max);
    return Math.floor(Math.random() * (max - min + 1)) + min;
  }

  getRandomSeed(): Buffer {
    const randomBytes = ethers.randomBytes(this.getRandomInt(6, 16));
    return Buffer.from(randomBytes);
  }

  getNewPdaAccount(
    prefix: Uint8Array[],
    program: anchor.Program
  ): {
    account: PublicKey;
    bump: number;
    seed: Buffer;
  } {
    const seed = this.getRandomSeed();
    const [account, bump] = anchor.web3.PublicKey.findProgramAddressSync(
      [...prefix, seed],
      program.programId
    );
    return {
      bump,
      account,
      seed,
    };
  }

  async createPacketAccount(packet: Buffer): Promise<{
    packetAccount: PublicKey;
    packetSeed: Buffer;
  }> {
    const randomBytes = ethers.randomBytes(this.getRandomInt(6, 16));
    const packetSeed = Buffer.from(randomBytes);
    const [packetAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [PACKET_SEED_PREFIX, packetSeed],
      this.assetForwarderInstance.programId
    );
    await this.assetForwarderInstance.methods
      .initializePacketAccount(packetSeed, null)
      .accounts({
        packetAccount: packetAccount,
        signer: this.deployer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .signers([this.deployer])
      .postInstructions([
        await this.assetForwarderInstance.methods
          .appendPacketAccount(packetSeed, packet)
          .accounts({
            packetAccount: packetAccount,
            signer: this.deployer.publicKey,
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

  async deleteIRelayMessageExecutionInstruction(
    iRelayMessageExecutionSeed: Buffer,
    iRelayMessageExecutionAccount: PublicKey
  ): Promise<anchor.web3.TransactionInstruction> {
    return await this.assetForwarderInstance.methods
      .deleteIRelayMessageExecution(iRelayMessageExecutionSeed)
      .accounts({
        iRelayMessageExecution: iRelayMessageExecutionAccount,
        signer: this.deployer.publicKey,
      })
      .instruction();
  }

  async deletePacketAccountInstruction(
    packetSeed: Buffer,
    packetAccount: PublicKey
  ): Promise<anchor.web3.TransactionInstruction> {
    return await this.assetForwarderInstance.methods
      .deletePacketAccount(packetSeed)
      .accounts({
        packetAccount: packetAccount,
        signer: this.deployer.publicKey,
      })
      .instruction();
  }

  async deletePacketAccount(
    packetSeed: Buffer,
    packetAccount: PublicKey
  ): Promise<string> {
    return await sendAndConfirmTransaction(
      this.provider.connection,
      new Transaction().add(
        await this.deletePacketAccountInstruction(packetSeed, packetAccount)
      ),
      [this.deployer],
      { "commitment": "confirmed" }
    );
  }
}

export class Client extends ArgsClient {
  chainId: string;
  routerMiddlewareBase: string;
  gatewayAuthority: PublicKey;

  constructor(
    provider: anchor.Provider,
    deployer?: Signer,
    assetForwarderProgramId?: PublicKey,
    messageHandlerProgramId?: PublicKey,
    multicallProgramId?: PublicKey
  ) {
    anchor.setProvider(provider);
    super(
      provider,
      deployer,
      assetForwarderProgramId,
      messageHandlerProgramId,
      multicallProgramId
    );
  }

  connect({
    deployer,
    provider,
    assetForwarderProgramId,
    messageHandlerProgramId,
    multicallProgramId,
  }: {
    deployer?: Signer;
    provider?: anchor.Provider;
    assetForwarderProgramId?: PublicKey;
    messageHandlerProgramId?: PublicKey;
    multicallProgramId?: PublicKey;
  }): Client {
    return new Client(
      provider ? provider : this.provider,
      deployer ? deployer : this.deployer,
      assetForwarderProgramId
        ? assetForwarderProgramId
        : this.assetForwarderInstance
        ? this.assetForwarderInstance.programId
        : null,
      messageHandlerProgramId
        ? messageHandlerProgramId
        : this.messageHandlerInstance
        ? this.messageHandlerInstance.programId
        : null,
      multicallProgramId
        ? multicallProgramId
        : this.multicallInstance
        ? this.multicallInstance.programId
        : null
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
    const mintKeyPair = anchor.web3.Keypair.generate();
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
    const signature = await sendAndConfirmTransaction(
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
    assert(mintInfo.decimals.toString() == decimal.toString(), "wrong decimal");
    const tokenMetadata = await getTokenMetadata(
      this.provider.connection,
      mintKeyPair.publicKey
    );
    assert(tokenMetadata.symbol == symbol, "Wrong Symbol");
    assert(tokenMetadata.name == name, "Wrong Name");
    assert(
      (await this.tokenBalance(associatedTokenAddress)).toString() ==
        supply.toString(),
      "Wrong Initial Balance"
    );
    return {
      signature,
      mintKeyPair,
    };
  }

  async initMintableToken(
    symbol: string,
    name: string,
    decimal: number,
    uri: string = ""
  ) {
    const mintKeyPair = anchor.web3.Keypair.generate();
    // https://github.dev/solana-labs/solana-program-library/tree/master/token/program
    const metadata: TokenMetadata = {
      mint: mintKeyPair.publicKey,
      name: name,
      symbol: symbol,
      uri: "routerprotocol.com",
      additionalMetadata: [], //["new-field", "new-value"]
    };
    const mintLen = getMintLen([ExtensionType.MetadataPointer]);
    const metadataLen = TYPE_SIZE + LENGTH_SIZE + pack(metadata).length;
    const mintLamports =
      await this.provider.connection.getMinimumBalanceForRentExemption(
        mintLen + metadataLen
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
      })
    );
    const signature = await sendAndConfirmTransaction(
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
    assert(mintInfo.decimals == decimal, "wrong decimal");
    const tokenMetadata = await getTokenMetadata(
      this.provider.connection,
      mintKeyPair.publicKey
    );
    assert(tokenMetadata.symbol == symbol, "Wrong Symbol");
    assert(tokenMetadata.name == name, "Wrong Name");
    const associateAccount = await this.getOrCreateAssociatedTokenAccount(
      mintKeyPair.publicKey,
      this.deployer.publicKey
    );
    assert(
      (await this.tokenBalance(associateAccount.address)).toString() == "0",
      "Initial Route Balance Is Not Zero"
    );
    return {
      signature,
      mintKeyPair,
    };
  }

  async initMessageHandler() {
    return await this.messageHandlerInstance.methods
      .initialize()
      .accounts({
        messageHandlerAccount:
          this.messageHandlerPdas.messageHandlerAccount.account,
        signer: this.deployer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .signers([this.deployer])
      .rpc({
        commitment: "confirmed",
      });
  }

  // deployer acts as deployer
  async initAssetForwarder(
    chainId: string,
    routerMiddlewareBase: string,
    gatewayAuthority: PublicKey
  ): Promise<string> {
    this.routerMiddlewareBase = routerMiddlewareBase;
    this.chainId = chainId;
    this.gatewayAuthority = gatewayAuthority;
    return await this.assetForwarderInstance.methods
      .initialize(chainId, routerMiddlewareBase, gatewayAuthority)
      .accounts({
        assetForwarderAccount:
          this.assetForwarderPdas.assetForwarderAccount.account,
        signer: this.deployer.publicKey,
        authority: this.assetForwarderPdas.assetForwarderAuthority.account,
        defaultAdminRole: anchor.web3.PublicKey.findProgramAddressSync(
          [
            anchor.utils.bytes.utf8.encode("DEFAULT_ROLE_ADMIN"),
            this.deployer.publicKey.toBuffer(),
          ],
          this.assetForwarderInstance.programId
        )[0],
        systemProgram: SystemProgram.programId,
      })
      .postInstructions([])
      .signers([this.deployer])
      .rpc({
        commitment: "confirmed",
      });
  }

  async tokenBalance(associate_pub_key: PublicKey): Promise<anchor.BN> {
    const associateAccount = await getAccount(
      this.provider.connection,
      associate_pub_key,
      "confirmed",
      TOKEN_2022_PROGRAM_ID
    );
    return new anchor.BN(associateAccount.amount.toString());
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
          defaultAdminRole: this.defaultAdminRole,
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
          defaultAdminRole: this.defaultAdminRole,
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

  //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
  /// Utils
  //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

  async signAndSendVersionedTransaction(
    instructions: TransactionInstruction[],
    opts: {
      computeUints?: number | null;
      computeUnitPrice?: number | bigint | null;
    } | null = null
  ): Promise<string> {
    const { blockhash, lastValidBlockHeight } =
      await this.provider.connection.getLatestBlockhash();
    const pinstructions = [];
    if (opts) {
      if (opts.computeUints)
        pinstructions.push(
          ComputeBudgetProgram.setComputeUnitLimit({
            units: opts.computeUints,
          })
        );
      if (opts.computeUnitPrice)
        pinstructions.push(
          ComputeBudgetProgram.setComputeUnitPrice({
            microLamports: opts.computeUnitPrice,
          })
        );
    }
    const transactionMessage = new TransactionMessage({
      payerKey: this.deployer.publicKey,
      recentBlockhash: blockhash,
      instructions: [...pinstructions, ...instructions],
    }).compileToV0Message(); // Converts the message to V0 (versioned transaction)
    const versionedTx = new VersionedTransaction(transactionMessage);
    versionedTx.sign([this.deployer]);
    return await sendAndConfirmRawTransaction(
      this.provider.connection,
      Buffer.from(versionedTx.serialize()),
      {
        commitment: "confirmed",
      }
    );
  }

  async getTranactionReceipt(
    signature: string
  ): Promise<anchor.web3.TransactionResponse> {
    return await this.provider.connection.getTransaction(signature, {
      "commitment": "confirmed",
    });
  }

  async getOrCreateAssociatedTokenAccount(
    mint: PublicKey,
    owner: PublicKey
  ): Promise<Account> {
    return await getOrCreateAssociatedTokenAccount(
      this.provider.connection,
      this.deployer,
      mint,
      owner,
      true,
      "confirmed",
      {
        commitment: "confirmed",
      },
      TOKEN_2022_PROGRAM_ID
    );
  }

  getAssociatedTokenAccount(
    mint: PublicKey,
    owner: PublicKey,
    programId: PublicKey = TOKEN_2022_PROGRAM_ID
  ): PublicKey {
    return getAssociatedTokenAddressSync(mint, owner, true, programId);
  }

  async getEventByName(signature: string, program: Program, eventName: string) {
    const events = await readEvents(this.provider.connection, signature, [
      program,
    ]);
    return getEvent(events, program.programId, eventName);
  }

  //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
  /// Asset Forwarder Interactions
  //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

  async iDeposit(
    depositData: any,
    dst_token: Buffer,
    recipient: Buffer
  ): Promise<{
    signature: string;
    fundDepositedEvent: any;
  }> {
    const isNative = new PublicKey(0) == depositData.srcToken;
    const signature = await this.assetForwarderInstance.methods
      .iDeposit(depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount:
          this.assetForwarderPdas.assetForwarderAccount.account,
        depositor: this.deployer.publicKey,
        depositorAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                depositData.srcToken,
                this.deployer.publicKey
              )
            ).address
          : null,
        assetForwarderAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                depositData.srcToken,
                this.assetForwarderPdas.assetForwarderAccount.account
              )
            ).address
          : null,
        mint: !isNative ? depositData.srcToken : null,
        tokenProgram: !isNative ? TOKEN_2022_PROGRAM_ID : null,
        associatedTokenProgram: !isNative ? ASSOCIATED_TOKEN_PROGRAM_ID : null,
        systemProgram: SystemProgram.programId,
      })
      .signers([this.deployer])
      .rpc({
        commitment: "confirmed",
      });
    return {
      signature,
      fundDepositedEvent: await this.getEventByName(
        signature,
        this.assetForwarderInstance,
        "FundsDeposited"
      ),
    };
  }

  async iDepositMessage(
    depositData: any,
    dst_token: Buffer,
    recipient: Buffer,
    packet: Buffer
  ): Promise<{
    signature: string;
    packetAccount: PublicKey;
    packetSeed: Buffer;
    fundDepositedMessageEvent: any;
  }> {
    const isNative =
      new PublicKey(0).toString() == depositData.srcToken.toString();
    const { packetAccount, packetSeed } = await this.createPacketAccount(
      packet
    );

    const signature = await this.assetForwarderInstance.methods
      .iDepositMessage(packetSeed, depositData, dst_token, recipient)
      .accounts({
        assetForwarderAccount:
          this.assetForwarderPdas.assetForwarderAccount.account,
        depositor: this.deployer.publicKey,
        depositorAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                depositData.srcToken,
                this.deployer.publicKey
              )
            ).address
          : null,
        assetForwarderAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                depositData.srcToken,
                this.assetForwarderPdas.assetForwarderAccount.account
              )
            ).address
          : null,
        packetAccount,
        mint: !isNative ? depositData.srcToken : null,
        tokenProgram: !isNative ? TOKEN_2022_PROGRAM_ID : null,
        associatedTokenProgram: !isNative ? ASSOCIATED_TOKEN_PROGRAM_ID : null,
        systemProgram: SystemProgram.programId,
      })
      .signers([this.deployer])
      .rpc({
        commitment: "confirmed",
      });
    return {
      signature,
      fundDepositedMessageEvent: await this.getEventByName(
        signature,
        this.assetForwarderInstance,
        "FundsDepositedWithMessage"
      ),
      packetAccount,
      packetSeed,
    };
  }

  async iRelay(
    relayData: any,
    recipient: PublicKey,
    dstToken: PublicKey,
    forwarderEvmAddress: Uint8Array | string
  ): Promise<{
    signature: string;
    iRelayEvent: any;
  }> {
    const recipientAssociateAccountAddress = getAssociatedTokenAddressSync(
      dstToken,
      recipient,
      true,
      TOKEN_2022_PROGRAM_ID,
      ASSOCIATED_TOKEN_PROGRAM_ID
    );
    const msg_hash = getIRelayMsgHash(
      relayData.amount.toNumber(),
      Uint8Array.from(relayData.srcChainId),
      relayData.depositId,
      dstToken,
      recipient,
      this.assetForwarderInstance.programId
    );
    const [msgHashAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [CLAIM_MSG_HASH_SEED_PREFIX, msg_hash],
      this.assetForwarderInstance.programId
    );
    const isNative = new PublicKey(0).toString() == dstToken.toString();
    const signature = await this.assetForwarderInstance.methods
      .iRelay(
        msg_hash,
        relayData,
        Array.from(ethers.getBytes(forwarderEvmAddress))
      )
      .accounts({
        assetForwarderAccount:
          this.assetForwarderPdas.assetForwarderAccount.account,
        depositor: this.deployer.publicKey,
        msgHashAccount,
        depositorAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                dstToken,
                this.deployer.publicKey
              )
            ).address
          : null,
        recipient,
        recipientAssociateToken: !isNative
          ? recipientAssociateAccountAddress
          : null,
        mint: !isNative ? dstToken : null,
        tokenProgram: !isNative ? TOKEN_2022_PROGRAM_ID : null,
        associatedTokenProgram: !isNative ? ASSOCIATED_TOKEN_PROGRAM_ID : null,
        systemProgram: SystemProgram.programId,
      })
      .signers([this.deployer])
      .rpc({
        commitment: "confirmed",
      });
    return {
      signature,
      iRelayEvent: await this.getEventByName(
        signature,
        this.assetForwarderInstance,
        "FundsPaid"
      ),
    };
  }

  async iDepositInfo(
    srcToken: PublicKey,
    feeAmount: anchor.BN,
    depositId: anchor.BN,
    withDraw: boolean,
    decimals?: number | null
  ): Promise<{
    signature: string;
    depositInfoUpdateEvent: any;
  }> {
    const isNative = new PublicKey(0) == srcToken;
    const signature = await this.assetForwarderInstance.methods
      //@ts-ignore
      .iDepositInfo(feeAmount, depositId, withDraw, withDraw ? null : decimals)
      .accounts({
        assetForwarderAccount:
          this.assetForwarderPdas.assetForwarderAccount.account,
        depositor: this.deployer.publicKey,
        depositorAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                srcToken,
                this.deployer.publicKey
              )
            ).address
          : null,
        assetForwarderAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                srcToken,
                this.assetForwarderPdas.assetForwarderAccount.account
              )
            ).address
          : null,
        mint: !isNative ? srcToken : null,
        tokenProgram: !isNative ? TOKEN_2022_PROGRAM_ID : null,
        associatedTokenProgram: !isNative ? ASSOCIATED_TOKEN_PROGRAM_ID : null,
        systemProgram: SystemProgram.programId,
      })
      .signers([this.deployer])
      .rpc({
        commitment: "confirmed",
      });
    return {
      signature,
      depositInfoUpdateEvent: await this.getEventByName(
        signature,
        this.assetForwarderInstance,
        "DepositInfoUpdate"
      ),
    };
  }

  async rescue(
    srcToken: PublicKey,
    amount: anchor.BN,
    recipient: PublicKey,
    programId: PublicKey = TOKEN_PROGRAM_ID,
    decimals?: number | null
  ): Promise<string> {
    const isNative = new PublicKey(0).toString() == srcToken.toString();
    if (amount.toString() == "0" && !isNative)
      amount = await this.tokenBalance(
        this.getAssociatedTokenAccount(
          srcToken,
          this.assetForwarderPdas.assetForwarderAccount.account,
          programId
        )
      );

    return await sendAndConfirmTransaction(
      this.provider.connection,
      new Transaction().add(
        await this.assetForwarderInstance.methods
          .rescue(amount, decimals)
          .accounts({
            assetForwarderAccount:
              this.assetForwarderPdas.assetForwarderAccount.account,
            signer: this.deployer.publicKey,
            recipient,
            recipientAssociateToken: !isNative
              ? this.getAssociatedTokenAccount(srcToken, recipient, programId)
              : null,
            assetForwarderAssociateToken: !isNative
              ? this.getAssociatedTokenAccount(
                  srcToken,
                  this.assetForwarderPdas.assetForwarderAccount.account,
                  programId
                )
              : null,
            mint: !isNative ? srcToken : null,
            tokenProgram: !isNative ? TOKEN_2022_PROGRAM_ID : null,
            defaultAdminAcc: this.defaultAdminRole,
            associatedTokenProgram: !isNative
              ? ASSOCIATED_TOKEN_PROGRAM_ID
              : null,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      ),
      [this.deployer],
      {
        "commitment": "confirmed",
      }
    );
  }

  async pauseOrUnpause(pause: boolean = true): Promise<string> {
    let instruction: TransactionInstruction;
    const [roleAdminAcc] = anchor.web3.PublicKey.findProgramAddressSync(
      [
        anchor.utils.bytes.utf8.encode("PAUSER"),
        ADMIN_SEED,
        this.deployer.publicKey.toBuffer(),
      ],
      this.asset_forwarder_program.programId
    );
    const [roleAcc] = anchor.web3.PublicKey.findProgramAddressSync(
      [
        anchor.utils.bytes.utf8.encode("PAUSER"),
        this.deployer.publicKey.toBuffer(),
      ],
      this.asset_forwarder_program.programId
    );
    let idx = 0;
    // check if default role exist
    try {
      await this.provider.connection.getAccountInfo(this.defaultAdminRole, {
        "commitment": "confirmed",
      });
    } catch (error) {
      idx = 1;
      try {
        await this.provider.connection.getAccountInfo(roleAdminAcc, {
          "commitment": "confirmed",
        });
      } catch (error) {
        idx = 2;
        try {
          await this.provider.connection.getAccountInfo(roleAcc, {
            "commitment": "confirmed",
          });
        } catch (error) {
          throw new Error("Not Authorized");
        }
      }
    }
    if (pause)
      instruction = await this.assetForwarderInstance.methods
        .pause()
        .accounts({
          assetForwarderAccount:
            this.assetForwarderPdas.assetForwarderAccount.account,
          signer: this.deployer.publicKey,
          pauserAcc: idx == 2 ? roleAcc : null,
          pauserRoleAdminAcc: idx == 1 ? roleAdminAcc : null,
          defaultAdminAcc: idx == 0 ? this.defaultAdminRole : null,
          systemProgram: SystemProgram.programId,
        })
        .instruction();
    else
      instruction = await this.assetForwarderInstance.methods
        .unpause()
        .accounts({
          assetForwarderAccount:
            this.assetForwarderPdas.assetForwarderAccount.account,
          signer: this.deployer.publicKey,
          pauserAcc: null,
          pauserRoleAdminAcc: null,
          defaultAdminAcc: this.defaultAdminRole,
          systemProgram: SystemProgram.programId,
        })
        .instruction();
    return await sendAndConfirmTransaction(
      this.provider.connection,
      new Transaction().add(instruction),
      [this.deployer],
      {
        "commitment": "confirmed",
      }
    );
  }

  async iRelayMessage(
    relayData: any,
    remainingAccounts: any[],
    forwarderEvmAddress: Uint8Array | string,
    packet: number[]
  ): Promise<{
    signature: string[];
    fundsPaidWithMessageEvent: any;
  }> {
    const isNative =
      new PublicKey(0).toString() == relayData.dstToken.toString();

    const { account: packetAccount, seed: packetSeed } = this.getNewPdaAccount(
      [PACKET_SEED_PREFIX],
      this.assetForwarderInstance
    );
    const {
      account: iRelayMessageExecutionAccount,
      seed: iRelayMessageExecutionSeed,
    } = this.getNewPdaAccount(
      [I_RELAY_EXECUTION_SEED_PREFIX],
      this.assetForwarderInstance
    );
    const msg_hash = getIRelayMessageMsgHash(
      relayData.amount.toNumber(),
      Uint8Array.from(relayData.srcChainId),
      relayData.depositId,
      relayData.dstToken,
      relayData.handlerProgram,
      relayData.handlerAccount,
      relayData.recipient,
      remainingAccounts.map((ac) => ac.pubkey),
      this.assetForwarderInstance.programId,
      Array.from(Uint8Array.from(packet))
    );
    const [msgHashAccount] = anchor.web3.PublicKey.findProgramAddressSync(
      [CLAIM_MSG_HASH_SEED_PREFIX, msg_hash],
      this.assetForwarderInstance.programId
    );
    const instructions = [];
    instructions.push(
      await this.assetForwarderInstance.methods
        .iRelayMessage(
          iRelayMessageExecutionSeed,
          relayData,
          Array.from(ethers.getBytes(forwarderEvmAddress))
        )
        .accounts({
          assetForwarderAccount:
            this.assetForwarderPdas.assetForwarderAccount.account,
          iRelayMessageExecution: iRelayMessageExecutionAccount,
          depositor: this.deployer.publicKey,
          systemProgram: SystemProgram.programId,
        })
        .remainingAccounts(remainingAccounts)
        .instruction()
    );

    for (let idx = 0; idx < packet.length; idx += 800) {
      instructions.push(
        await this.assetForwarderInstance.methods
          .attachIRelayMessage(
            iRelayMessageExecutionSeed,
            packetSeed,
            Buffer.from(
              packet.slice(
                idx,
                idx + 800 < packet.length ? idx + 800 : packet.length
              )
            )
          )
          .accounts({
            assetForwarderAccount:
              this.assetForwarderPdas.assetForwarderAccount.account,
            iRelayMessageExecution: iRelayMessageExecutionAccount,
            packetAccount,
            signer: this.deployer.publicKey,
            systemProgram: SystemProgram.programId,
          })
          .instruction()
      );
    }

    instructions.push(
      await this.assetForwarderInstance.methods
        .completeIRelayMessage(iRelayMessageExecutionSeed, packetSeed, msg_hash)
        .accounts({
          assetForwarderAccount:
            this.assetForwarderPdas.assetForwarderAccount.account,
          iRelayMessageExecution: iRelayMessageExecutionAccount,
          packetAccount,
          authority: this.assetForwarderPdas.assetForwarderAuthority.account,
          depositor: this.deployer.publicKey,
          msgHashAccount,
          depositorAssociateToken: !isNative
            ? (
                await this.getOrCreateAssociatedTokenAccount(
                  relayData.dstToken,
                  this.deployer.publicKey
                )
              ).address
            : null,
          recipient: relayData.recipient,
          recipientAssociateToken: !isNative
            ? (
                await this.getOrCreateAssociatedTokenAccount(
                  relayData.dstToken,
                  relayData.recipient
                )
              ).address
            : null,
          handlerProgram: this.messageHandlerInstance.programId,
          handlerAccount: this.messageHandlerPdas.messageHandlerAccount.account,
          mint: !isNative ? relayData.dstToken : null,
          tokenProgram: TOKEN_2022_PROGRAM_ID,
          associatedTokenProgram: ASSOCIATED_TOKEN_PROGRAM_ID,
          systemProgram: SystemProgram.programId,
        })
        .remainingAccounts(remainingAccounts)
        .instruction()
    );

    console.log(
      `Sending ${instructions.length} Transactions For IRelayMessage!!`
    );
    const sigs = [];
    for (let idx = 0; idx < instructions.length; idx++) {
      let times = 0;
      while (true) {
        try {
          const signature = await sendAndConfirmTransaction(
            this.provider.connection,
            new Transaction().add(instructions[idx]),
            [this.deployer],
            {
              commitment: "confirmed",
            }
          );
          sigs.push(signature);
          break;
        } catch (err) {
          console.log(`Retrying Sending ${idx} Tx Again!!`);
          if (times >= 5) throw err;
          console.log(err);
          await sleep(times * 1000);
          times++;
          continue;
        }
      }
    }

    return {
      signature: sigs,
      fundsPaidWithMessageEvent: await this.getEventByName(
        sigs[sigs.length - 1],
        this.assetForwarderInstance,
        "FundsPaidWithMessage"
      ),
    };
  }

  async multicall(
    ainstructions: MulticallInstruction[],
    remainingAccounts: AccountMeta[],
    signers?: Keypair[]
  ): Promise<string> {
    const message = new TransactionMessage({
      payerKey: this.deployer.publicKey,
      recentBlockhash: (await this.provider.connection.getLatestBlockhash())
        .blockhash,
      instructions: ainstructions.map((instruction) => {
        return {
          keys: remainingAccounts,
          programId: instruction.programId,
          data: instruction.data,
        };
      }),
    }).compileToV0Message();
    const versionedTx = new VersionedTransaction(message);
    versionedTx.sign([this.deployer, ...(signers || [])]);

    return await sendAndConfirmRawTransaction(
      this.provider.connection,
      Buffer.from(versionedTx.serialize()),
      {
        commitment: "confirmed",
      }
    );
  }
}
