import {
  Aptos,
  Ed25519Account,
  Event,
  InputGenerateTransactionPayloadData,
  UserTransactionResponse,
} from "@aptos-labs/ts-sdk";
import { NamedAddress } from "../external-bridge/types";

export function getEventByType(
  txOutput: UserTransactionResponse,
  eventType: string
): Event {
  const event = txOutput.events.find((e: any) => e.type === eventType);
  return event;
}

export function normalizeAddress(address: string): string {
  if (address.length < 66) {
    return `0x${address.replace("0x", "").padStart(64, "0")}`;
  }
  return address;
}

export function formatNamedAddresses(namedAddresses: NamedAddress[]): string {
  return namedAddresses
    .map(({ name, address }) => `${name}=${address}`)
    .join(",");
}

export async function executeTransaction({
  aptos,
  sender,
  data,
}: {
  aptos: Aptos;
  sender: Ed25519Account;
  data: InputGenerateTransactionPayloadData;
}): Promise<UserTransactionResponse> {
  const transaction = await aptos.transaction.build.simple({
    sender: sender.accountAddress,
    data,
  });
  const response = await aptos.signAndSubmitTransaction({
    signer: sender,
    transaction,
  });
  const txOutput = await aptos.waitForTransaction({
    transactionHash: response.hash,
  });
  if (!txOutput.success) {
    console.error(txOutput);
    throw new Error("Unexpected transaction failure");
  }
  return txOutput as UserTransactionResponse;
}

export function getPublishedPackageFromTxOutput(
  txOutput: UserTransactionResponse
): string {
  const rawCodeAddress = getEventByType(txOutput, "0x1::code::PublishPackage")
    .data.code_address;
  return normalizeAddress(rawCodeAddress);
}
