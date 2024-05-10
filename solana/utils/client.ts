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
  sendAndConfirmTransaction,
} from "@solana/web3.js";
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
import { getEvent, readEvents } from "../tests/test-utils/utils";
import {
  AssetForwarderPdas,
  MessageHandlerPdas,
  RoleAccountPdas,
  getAssetForwarderPdas,
  getMessageHandlerPdas,
  getRoleAccountPdas,
  sleep,
} from "./utils";
import { AssetForwarder } from "../target/types/asset_forwarder";
import { MessageHandler } from "../target/types/message_handler";

export class ArgsClient {
  chunkLimit: number = 800;
  signatureValidationLimit: number = 10;

  message_handler_program = anchor.workspace
    .MessageHandler as anchor.Program<MessageHandler>;
  asset_forwarder_program = anchor.workspace
    .AssetForwarder as anchor.Program<AssetForwarder>;

  assetForwarderInstance: Program;
  messageHandlerInstance: Program;
  provider: anchor.Provider;
  assetForwarderPdas: AssetForwarderPdas;
  messageHandlerPdas: MessageHandlerPdas;
  messageHandlerDeployerRoleAccount: RoleAccountPdas;
  assetForwarderDeployerRoleAccount: RoleAccountPdas;
  deployer: Signer;

  constructor(
    provider: anchor.Provider,
    deployer: Signer,
    assetForwarderProgramId?: PublicKey,
    messageHandlerProgramId?: PublicKey
  ) {
    this.deployer = deployer;
    this.provider = provider;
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
      //@ts-ignore
      this.messageHandlerInstance = new anchor.Program(
        this.message_handler_program.idl,
        messageHandlerProgramId,
        provider
      );
      this.messageHandlerPdas = getMessageHandlerPdas(
        this.messageHandlerInstance
      );
    }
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

  getNewPdaAccount(program: anchor.Program): {
    account: PublicKey;
    bump: number;
    seed: Buffer;
  } {
    const seed = this.getRandomSeed();
    const [account, bump] = anchor.web3.PublicKey.findProgramAddressSync(
      [seed],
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
      [packetSeed],
      this.assetForwarderInstance.programId
    );
    await this.assetForwarderInstance.methods
      .initializePacketAccount(packetSeed)
      .accounts({
        packetAccount: packetAccount,
        signer: this.deployer.publicKey,
        systemProgram: SystemProgram.programId,
      })
      .signers([this.deployer])
      .postInstructions([
        await this.assetForwarderInstance.methods
          .updatePacketAccount(packetSeed, packet)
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
  message_handler_program = anchor.workspace
    .MessageHandler as anchor.Program<MessageHandler>;
  asset_forwarder_program = anchor.workspace
    .AssetForwarder as anchor.Program<AssetForwarder>;

  chainId: string;
  routerMiddlewareBase: string;
  gatewayAuthority: PublicKey;

  constructor(
    provider: anchor.Provider,
    deployer: Signer,
    assetForwarderProgramId?: PublicKey,
    messageHandlerProgramId?: PublicKey
  ) {
    anchor.setProvider(provider);
    super(provider, deployer, assetForwarderProgramId, messageHandlerProgramId);
  }

  connect({
    deployer,
    provider,
    assetForwarderProgramId,
    messageHandlerProgramId,
  }: {
    deployer?: Signer;
    provider?: anchor.Provider;
    assetForwarderProgramId?: PublicKey;
    messageHandlerProgramId?: PublicKey;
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
        vault: this.assetForwarderPdas.assetForwarderVaultAccount.account,
        authority: this.assetForwarderPdas.assetForwarderAuthority.account,
        adminPdaAccount: this.assetForwarderDeployerRoleAccount.admin.account,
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

  //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
  /// Utils
  //////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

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
        vault: this.assetForwarderPdas.assetForwarderVaultAccount.account,
        vaultAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                depositData.srcToken,
                this.assetForwarderPdas.assetForwarderVaultAccount.account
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
        vault: this.assetForwarderPdas.assetForwarderVaultAccount.account,
        vaultAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                depositData.srcToken,
                this.assetForwarderPdas.assetForwarderVaultAccount.account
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
    dstToken: PublicKey
  ): Promise<{
    signature: string;
    iRelayEvent: any;
  }> {
    const isNative = new PublicKey(0).toString() == dstToken.toString();
    const signature = await this.assetForwarderInstance.methods
      .iRelay(relayData)
      .accounts({
        assetForwarderAccount:
          this.assetForwarderPdas.assetForwarderAccount.account,
        depositor: this.deployer.publicKey,
        depositorAssociateToken: !isNative
          ? (
              await this.getOrCreateAssociatedTokenAccount(
                dstToken,
                this.deployer.publicKey
              )
            ).address
          : null,
        recipient,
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
        this.asset_forwarder_program,
        "FundsPaid"
      ),
    };
  }
}
