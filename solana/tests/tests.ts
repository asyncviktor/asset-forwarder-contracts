import { TestClient } from "./test-utils/test_client";
import { initializeTests } from "./initialize";
import { iDepositTests } from "./i_deposit";
import { iDepositMessageTests } from "./i_deposit_message";
import { iDepositInfoTests } from "./i_deposit_info";
import { iRelayTests } from "./i_relay";
import { iReceiveTests } from "./i_receive";
import { iRelayMessageTests } from "./i_relay_message";
import { rescueTests } from "./rescue";
import { multiCallTests } from "./multicall";
import { packetAccountTest } from "./packet_account";
import { localAccountsTests } from "./local_accounts";

describe("test", () => {
  const testClient = new TestClient(5);

  describe("initialize", async () => {
    await initializeTests(
      testClient,
      "solana-localnet",
      "router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt"
    );
  });

  // describe("packet_Account", async () => {
  //   await packetAccountTest(testClient);
  // });

  // describe("i_deposit", async () => {
  //   await iDepositTests(testClient);
  // });

  // describe("i_deposit_message", async () => {
  //   await iDepositMessageTests(testClient);
  // });

  // describe("i_deposit_info", async () => {
  //   await iDepositInfoTests(testClient);
  // });

  // describe("rescue", async () => {
  //   await rescueTests(testClient);
  // });

  // describe("i_relay", async () => {
  //   await iRelayTests(testClient);
  // });

  // describe("i_relay_message", async () => {
  //   await iRelayMessageTests(testClient);
  // });

  // describe("multical", async () => {
  //   await multiCallTests(testClient);
  // });

  // describe("i_receive", async () => {
  //   await iReceiveTests(testClient);
  // });

  describe("dexspan", async () => {
    await localAccountsTests(testClient);
  });
});
