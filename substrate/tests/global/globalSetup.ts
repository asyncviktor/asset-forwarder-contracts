// Create a new instance of contract

import { Client } from "../client/client";

// Create a keyring instance
export default async function setupApi(): Promise<void> {
  globalThis.client = new Client();
  await globalThis.client.waitReady();
  globalThis.accounts = await globalThis.client.getTestAccounts();
  await globalThis.client.connect(globalThis.accounts.alice);
}
