require("dotenv").config();
const config = require("./tron.config.json");
const TronWeb = require("tronweb");
import { Interface } from "ethers";
import * as fs from "fs";
import * as fse from "fs-extra";

export class DeploymentStore {
  storePath: string = `deployment/deployments.json`;

  constructor(storePath?: string) {
    if (storePath) this.storePath = storePath;
    (async () => {
      try {
        const fileExists = await fse.pathExists(this.storePath);
        if (!fileExists) {
          await fse.ensureDir("deployment");
          await fse.writeJSON(this.storePath, {}, { spaces: 2 });
        }
      } catch (error) {
        console.error("Error creating file:", error);
      }
    })();
  }

  async store(
    pkey: string, //primary key
    skey: string, //secondary key
    kname: string, //key name
    proxyAddr: string,
    implementationAddr: string
  ) {
    const deploymentData = await JSON.parse(
      fs.readFileSync(this.storePath, "utf-8")
    );
    if (!deploymentData[pkey]) deploymentData[pkey] = {};

    if (!deploymentData[pkey][skey]) deploymentData[pkey][skey] = {};

    deploymentData[pkey][skey][kname] = {
      proxy: proxyAddr,
      implementation: [implementationAddr],
      creationTime: Date.now(),
      updatedTime: [Date.now()],
    };
    fs.writeFileSync(this.storePath, JSON.stringify(deploymentData));
  }
}

export function parseCommandLineArgs(args: string[]): any {
  const parsedArgs: any = {};
  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg.startsWith("--")) parsedArgs[arg.slice(2)] = args[i + 1];
  }
  return parsedArgs;
}

export class ExtraTronWeb {
  tronWeb: any;
  chainId: string;
  privateKey: string | undefined;
  constructor(net: string) {
    if (net != "shasta" && net != "nile" && net != "mainnet") throw new Error("Invalid network");
    this.privateKey = process.env.PRIVATE_KEY_SHASTA;
    if (!this.privateKey) throw new Error("Add PRIVATE_KEY_SHASTA in .env");

    const { fullNode, solidityNode, eventServer, chainId } = config[net];
    this.tronWeb = new TronWeb(
      fullNode,
      solidityNode,
      eventServer,
      this.privateKey
    );
    this.chainId = chainId;
  }

  fromHex(address: string): string {
    return this.tronWeb.address.fromHex(address);
  }

  toHex(address: string): string {
    return "0x" + this.tronWeb.address.toHex(address).slice(2);
  }

  async wait(txid: string, confirmationCount: number, pollingTime: number) {
    let currentBlockNumber = (await this.tronWeb.trx.getCurrentBlock())
      .block_header.raw_data.number;
    console.log(
      "TxHash: ",
      txid,
      " Waiting for ",
      confirmationCount,
      " number of confirmation!!"
    );
    //TODO: this will timeout after 30000sec
    while (true) {
      try {
        const transaction = await this.tronWeb.trx.getTransactionInfo(txid);
        if (transaction) {
          if (transaction.receipt && transaction.receipt.result == "SUCCESS")
            return transaction; // tx got confirmed
          if (transaction.blockNumber + confirmationCount < currentBlockNumber)
            return transaction;
          await new Promise((resolve) => setTimeout(resolve, pollingTime));
        }
      } catch (err) {
        continue;
      }
    }
  }

  async signUnsignedTx(unsignedTransaction: any): Promise<any> {
    const signedTransaction = await this.tronWeb.trx.sign(
      unsignedTransaction,
      this.privateKey
    );
    // Add the wait method to the prototype of signedTx
    let transactionResult = await this.tronWeb.trx.sendRawTransaction(
      signedTransaction
    );
    transactionResult = {
      ...transactionResult,
      wait: async (confirmationCount = 22, pollingTime = 2000) =>
        this.wait(transactionResult.txid, confirmationCount, pollingTime),
    };
    return transactionResult;
  }

  async deploy(l_args: Object): Promise<any> {
    const unsignedTransaction =
      await this.tronWeb.transactionBuilder.createSmartContract(
        l_args,
        this.tronWeb.defaultAddress.base58 // hexstring or base58
      );

    return await this.signUnsignedTx(unsignedTransaction);
  }

  async upgrade(
    l_args: any,
    proxyAddr: string
  ): Promise<{
    txHash: string;
    impl: string;
  }> {
    const txResponse = await (await this.deploy(l_args)).wait();
    const proxyInstance = this.tronWeb.contract(
      l_args.abi,
      this.fromHex(proxyAddr)
    );
    await proxyInstance
      .upgradeTo(this.fromHex(txResponse.contract_address))
      .send();

    return {
      txHash: txResponse.tx,
      impl: this.toHex(txResponse.contract_address),
    };
  }

  async deployProxy(
    l_args: any,
    parmas: unknown[] = [],
    opts: {
      initializer?: string | false;
      kind?: string;
    } = {}
  ): Promise<{
    impl: string;
    proxy: string;
  }> {
    const ERC1967Proxy = require("@openzeppelin/upgrades-core/artifacts/@openzeppelin/contracts/proxy/ERC1967/ERC1967Proxy.sol/ERC1967Proxy.json");

    //TODO: for now deploying all contract of kind uups
    const impl = await (await this.deploy(l_args)).wait();

    const data = this.getInitializerData(
      new Interface(l_args.abi),
      parmas,
      opts.initializer
    );
    while (true) {
      //temp solution for timeout
      try {
        const proxy = await this.tronWeb.contract().new({
          abi: ERC1967Proxy.abi,
          bytecode: ERC1967Proxy.bytecode,
          feeLimit: l_args.feeLimit,
          userFeePercentage: l_args.userFeePercentage,
          name: `${l_args.name}_Proxy`,
          parameters: [this.toHex(impl.contract_address), data],
        });

        return {
          proxy: this.toHex(proxy.address),
          impl: this.toHex(impl.contract_address),
        };
      } catch (err) {
        continue;
      }
    }
  }

  async deployWithParams(l_args: any, parmas: any[]): Promise<any> {
    return await this.tronWeb.contract().new({
      abi: l_args.abi,
      bytecode: l_args.bytecode,
      feeLimit: l_args.feeLimit,
      userFeePercentage: 100,
      name: l_args.name,
      parameters: parmas,
    });
  }

  getInitializerData(
    contractInterface: Interface,
    args: unknown[],
    initializer?: string | false
  ): string {
    if (initializer === false) {
      return "0x";
    }

    const allowNoInitialization =
      initializer === undefined && args.length === 0;
    initializer = initializer ?? "initialize";

    try {
      const fragment = contractInterface.getFunction(initializer) || "";
      return contractInterface.encodeFunctionData(fragment, args);
    } catch (e: unknown) {
      if (e instanceof Error) {
        if (
          allowNoInitialization &&
          e.message.includes("no matching function")
        ) {
          return "0x";
        }
      }
      throw e;
    }
  }
}
