// import { ReturnNumber, Result } from "@727-ventures/typechain-types";
import { ReturnNumber, Result } from "@dpowxconsensus/typechain-types";
import { ApiPromise } from "@polkadot/api";
import BN from "bn.js";
import { ethers } from "ethers";

export const NATIVE_HEX_ADDRESS = ethers.hexlify(
  Uint8Array.from([
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    0, 0, 0, 0, 0, 0, 0,
  ])
);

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

export function ss558AccountIdFromHexEncodedString(
  api: ApiPromise,
  accountId: string
): string {
  return api.registry.createType("AccountId", accountId).toString();
}

export function getUtf8ToBytes(ut8: string): Array<number | string | BN> {
  return Array.from(Uint8Array.from(Buffer.from(ut8, "utf8")));
}

export function getBytesToUtf8(bytes: Array<number | string | BN>): string {
  const uint8Array = new Uint8Array(
    bytes.map((b) => {
      if (typeof b == "string" || typeof b == "number") {
        return Number(b);
      }
      return b.toNumber();
    })
  );
  const buffer = Buffer.from(uint8Array);
  return buffer.toString("utf8");
}

export function toHex(data: any) {
  return "0x" + Buffer.from(data).toString("hex");
}

export function getUintArray(buffer: any): Array<number | string | BN> {
  return Array.from(
    Uint8Array.from(
      Buffer.from(buffer.startsWith("0x") ? buffer.slice(2) : buffer, "hex")
    )
  );
}

export async function sleep(ms: number = 2000) {
  return new Promise((resolve, reject) => {
    setTimeout(() => {
      resolve(true);
    }, ms);
  });
}
