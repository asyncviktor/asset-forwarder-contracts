import {
  AccountAddress,
  Aptos,
  createObjectAddress,
  createResourceAddress,
  Ed25519Account,
  MoveString,
  MoveVector,
  U64,
  UserTransactionResponse,
} from "@aptos-labs/ts-sdk";
import { NamedAddress } from "../external-bridge/types";
import { buildPackage } from "./build";
import { executeTransaction, getPublishedPackageFromTxOutput } from "./helper";
import { ethers } from "ethers";

export async function buildAndPublishOrUpgradePackage(
  aptos: Aptos,
  packageDir: string,
  deployer: Ed25519Account,
  packageName: string,
  namedDeps: NamedAddress[],
  includedArtifacts: string,
  upgrade: boolean = false,
  expectedCodeAddress?: string
): Promise<{
  result: UserTransactionResponse;
  package_id: string;
}> {
  if (!expectedCodeAddress) {
    const acc = await aptos.account.getAccountInfo({
      accountAddress: deployer.accountAddress,
    });
    const seed = Uint8Array.from([
      ...new MoveString("aptos_framework::object_code_deployment").bcsToBytes(),
      ...new U64(Number(acc.sequence_number) + 1).bcsToBytes(),
    ]);
    expectedCodeAddress = createObjectAddress(
      deployer.accountAddress,
      seed
    ).toString();
  }

  const { metadataBytes, bytecode } = await buildPackage(
    packageDir,
    packageName,
    [
      {
        name: packageName,
        address: expectedCodeAddress,
      },
      ...namedDeps,
    ],
    includedArtifacts
  );
  const functionArguments: Array<any> = [
    MoveVector.U8(metadataBytes),
    new MoveVector(bytecode.map(MoveVector.U8)),
  ];
  if (upgrade) functionArguments.push(AccountAddress.from(expectedCodeAddress));

  const publishExtensionsTxOutput = await executeTransaction({
    aptos,
    sender: deployer,
    data: {
      function: `0x1::object_code_deployment::${
        !upgrade ? "publish" : "upgrade"
      }`,
      functionArguments,
    },
  });
  const packageId = getPublishedPackageFromTxOutput(publishExtensionsTxOutput);
  return {
    result: publishExtensionsTxOutput,
    package_id: packageId,
  };
}
