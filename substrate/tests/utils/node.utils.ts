import { ChildProcess, spawn } from "child_process";
import { sleep } from "./utils";
import { ApiPromise, WsProvider, Keyring } from "@polkadot/api";
import { KeyringPair } from "@polkadot/keyring/types";

export class SubstrateNode {
  tmpNodeProcess: ChildProcess;
  keyring = new Keyring({ type: "sr25519" });
  powers: number[] = [4294967296];
  valsetNonce: number = 1;
  chainId: string = "dev_testnet";

  constructor() {}

  public async start(): Promise<ChildProcess> {
    this.tmpNodeProcess = spawn(
      "/Users/priyanshu/Desktop/substrate-contracts-node",
      ["--tmp"],
      {
        detached: true,
        stdio: "ignore",
      }
    );
    this.tmpNodeProcess = await new Promise((resolve, reject) => {
      this.tmpNodeProcess.on("spawn", () => {
        console.log("Child process spawned successfully");
        console.log("PID:", this.tmpNodeProcess.pid);
        this.tmpNodeProcess.unref();
        resolve(this.tmpNodeProcess);
      });
      this.tmpNodeProcess.on("error", (err) => {
        console.error("Error spawning child process:", err);
        reject(err);
      });
    });
    // this.tmpNodeProcess.on("exit", (code, signal) => {
    //   console.log(
    //     `Child process exited with code ${code} and signal ${signal}`
    //   );
    // });
    await sleep(1000); // sleep for 1 sec
    return this.tmpNodeProcess;
  }

  public async connect(): Promise<ApiPromise> {
    const wsProvider = new WsProvider("ws://127.0.0.1:9944");
    return await ApiPromise.create({ provider: wsProvider });
  }

  public stop(): boolean {
    return this.tmpNodeProcess.kill();
  }

  public async getAccounts(): Promise<KeyringPair[]> {
    const accounts = [];
    accounts.push(this.keyring.addFromUri(`//Alice`));
    accounts.push(this.keyring.addFromUri(`//Bob`));

    for (let idx = 0; idx < 8; idx++)
      accounts.push(this.keyring.addFromUri(`//account_${idx}`));
    return accounts;
  }

  public getPowers(): number[] {
    return this.powers;
  }

  public getValsetNonce(): number {
    return this.valsetNonce;
  }

  public getChainId(): string {
    return this.chainId;
  }
}
