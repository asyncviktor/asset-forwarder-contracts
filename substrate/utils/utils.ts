import { ethers } from "ethers";
import { ApiPromise } from "@polkadot/api";
import {
  RelayData,
  RelayDataMessage,
} from "../types/types-arguments/asset_forwarder";

export function getMsgHash(
  api: ApiPromise,
  relayData: RelayData,
  contractAddress: string
): string {
  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    ["uint256", "bytes32", "uint256", "string", "string", "string"],
    [
      relayData.amount.toString(),
      toHex(relayData.srcChainId),
      relayData.depositId.toString(),
      ss558AccountIdToHexEncodedString(api, relayData.destToken.toString()),
      toHex(relayData.recipient),
      ss558AccountIdToHexEncodedString(api, contractAddress),
    ]
  );
  return ethers.keccak256(msg);
}

export function getMsgHashWithMessage(
  api: ApiPromise,
  relayData: RelayDataMessage,
  contractAddress: string
): string {
  const abiCoder = new ethers.AbiCoder();
  const msg = abiCoder.encode(
    ["uint256", "bytes32", "uint256", "string", "string", "string", "bytes"],
    [
      relayData.amount.toString(),
      toHex(relayData.srcChainId),
      relayData.depositId.toString(),
      ss558AccountIdToHexEncodedString(api, relayData.destToken.toString()),
      toHex(relayData.recipient),
      ss558AccountIdToHexEncodedString(api, contractAddress),
      toHex(relayData.message),
    ]
  );
  return ethers.keccak256(msg);
}

export function toHex(data: any) {
  return "0x" + Buffer.from(data).toString("hex");
}

export function ss558AccountIdToHexEncodedString(
  api: ApiPromise,
  accountId: string
): string {
  return (
    "0x" +
    Buffer.from(
      api.registry.createType("AccountId", accountId).toU8a()
    ).toString("hex")
  );
}
