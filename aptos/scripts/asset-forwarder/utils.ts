import {
  AccountAddress,
  AnyNumber,
  MoveVector,
  U256,
  U32,
  U64,
} from "@aptos-labs/ts-sdk";
import { ethers } from "ethers";

export function getIReceivePacket(
  recipient: string,
  tokens: string[],
  amounts: number[]
): string {
  const data = new Uint8Array(
    32 + 4 + tokens.length * 32 + 4 + amounts.length * 32
  );
  let offset = 0;
  data.set(AccountAddress.from(recipient).bcsToBytes(), offset);
  offset += 32;
  data.set(new U32(tokens.length).bcsToBytes(), offset);
  offset += 4;
  for (const t of tokens) {
    data.set(AccountAddress.from(t).bcsToBytes(), offset);
    offset += 32;
  }
  data.set(new U32(amounts.length).bcsToBytes(), offset);
  offset += 4;
  for (const a of amounts) {
    data.set(new U64(a).bcsToBytes(), offset);
    offset += 8;
  }
  return ethers.hexlify(data);
}

// public fun get_i_relay_msg_hash(
// ): vector<u8> {
//   vector::append(&mut writer, bcs::to_bytes(&deposit_id));
//   vector::append(&mut writer, bcs::to_bytes(&dest_token));
//   vector::append(&mut writer, bcs::to_bytes(&recipient));
//   vector::append(&mut writer, bcs::to_bytes(&@asset_forwarder));
//   if (option::is_some(&message)) {
//       vector::append(&mut writer, bcs::to_bytes(&option::extract(&mut message)));
//   };
//   aptos_hash::keccak256(writer)
// }

export function getIRelayMessageHash(
  amount: AnyNumber,
  src_chain_id: string,
  deposit_id: AnyNumber,
  dest_token: string,
  recipient: string,
  package_id: string,
  message: string | null
): string {
  let data = [];
  data.push(...new U64(amount).bcsToBytes());
  data.push(
    ...MoveVector.U8(ethers.encodeBytes32String(src_chain_id)).bcsToBytes()
  );
  data.push(...new U256(deposit_id).bcsToBytes());
  data.push(...AccountAddress.from(dest_token).bcsToBytes());
  data.push(...AccountAddress.from(recipient).bcsToBytes());
  data.push(...AccountAddress.from(package_id).bcsToBytes());
  if (message)
    data.push(...MoveVector.U8(ethers.getBytes(message)).bcsToBytes());
  return ethers.keccak256(ethers.hexlify(Uint8Array.from(data)));
}
