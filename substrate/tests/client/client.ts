import MessageHandler_Factory from "../../types/constructors/message_handler";
import AssetForwarder_Factory from "../../types/constructors/asset_forwarder";
import LpToken_Factory from "../../types/constructors/lp_token";
import Token_Factory from "../../types/constructors/token";
import { ApiPromise, WsProvider, Keyring } from "@polkadot/api";
import { KeyringPair } from "@polkadot/keyring/types";
import { getUtf8ToBytes } from "../testHelpers";
import MessageHandler from "../../types/contracts/message_handler";
import AssetForwarder from "../../types/contracts/asset_forwarder";
import Token from "../../types/contracts/token";

import BN from "bn.js";
import { waitReady } from "@polkadot/wasm-crypto";

export interface TokenInterface {
  name: string;
  decimals: number;
  isMintable: boolean;
  address: string;
  token: Token;
  symbol: string;
}

export type Accounts = {
  alice: KeyringPair;
  bob: KeyringPair;
  charlie: KeyringPair;
  django: KeyringPair;
  eve: KeyringPair;
  frank: KeyringPair;
};

export class Client {
  api: ApiPromise;
  signer: KeyringPair;
  keyring = new Keyring({ type: "sr25519" });
  tokens: { [symbol: string]: TokenInterface }; // {"SYMBOL": {}}

  assetForwarder: AssetForwarder;
  messageHandler: MessageHandler;

  constructor(signer?: KeyringPair) {
    if (signer) this.signer = signer;
  }

  async waitReady() {
    await waitReady();
  }

  async connect(signer?: KeyringPair, url: string = "ws://127.0.0.1:9944") {
    if (signer) this.signer = signer;
    const wsProvider = new WsProvider(url);
    this.api = await ApiPromise.create({ provider: wsProvider });
  }

  async deployAssetForwarder(
    chainId: string,
    routerChainId: string,
    routerMiddlewareBase: string,
    gateway: string
  ) {
    const AssetForwarderFactory = new AssetForwarder_Factory(
      this.api,
      this.signer
    );
    const assetForwarderAddress = (
      await AssetForwarderFactory.new(
        chainId,
        getUtf8ToBytes(routerChainId),
        routerMiddlewareBase,
        gateway
      )
    ).address;
    this.assetForwarder = new AssetForwarder(
      assetForwarderAddress,
      this.signer,
      this.api
    );
  }

  async deployToken(
    name: string,
    symbol: string,
    decimals: number,
    supply: BN | number | string
  ) {
    if (this.tokens && this.tokens[symbol]) return;
    if (!this.tokens) this.tokens = {};
    const TokenFactory = new Token_Factory(this.api, this.signer);
    const tokenAddress = (
      await TokenFactory.new(name, symbol, decimals, supply)
    ).address;
    this.tokens[symbol] = {
      name,
      decimals,
      symbol,
      isMintable: false,
      address: tokenAddress,
      token: new Token(tokenAddress, this.signer, this.api),
    };
  }

  async deployMessageHandler() {
    const MessageHandlerFactory = new MessageHandler_Factory(
      this.api,
      this.signer
    );
    const assetForwarderAddress = (
      await MessageHandlerFactory.new(this.assetForwarder.address)
    ).address;
    this.messageHandler = new MessageHandler(
      assetForwarderAddress,
      this.signer,
      this.api
    );
  }
  async tokenBalanceOf(token: Token, address: string): Promise<BN> {
    return (await token.query.balanceOf(address)).value.ok.rawNumber;
  }

  async nativeBalanceOf(address: string): Promise<BN> {
    return new BN(
      //@ts-ignore
      (await this.api.query.system.account(address)).data.free.toString()
    );
  }

  ////////////////////////////////////////////////////////////
  /// Utils
  ////////////////////////////////////////////////////////////
  public async getTestAccounts(): Promise<Accounts> {
    return {
      alice: this.keyring.addFromUri(`//Alice`),
      bob: this.keyring.addFromUri(`//Bob`),
      charlie: this.keyring.addFromUri(`//Charlie`),
      django: this.keyring.addFromUri(`//Django`),
      eve: this.keyring.addFromUri(`//Eve`),
      frank: this.keyring.addFromUri(`//Frank`),
    };
  }
}
