import { execSync } from "child_process";
import { NamedAddress } from "../external-bridge/types";
import fs from "fs";
import { formatNamedAddresses } from "./helper";

export async function buildPackage(
  packageDir: string,
  packageName: string,
  namedAddresses: NamedAddress[],
  includedArtifacts: string
): Promise<{
  metadataBytes: string;
  bytecode: string[];
}> {
  const payloadFilePath = await buildPackagePublishPayload(
    packageDir,
    packageName,
    namedAddresses,
    includedArtifacts
  );
  const jsonData = JSON.parse(fs.readFileSync(payloadFilePath, "utf-8"));
  fs.unlinkSync(payloadFilePath); // delete saved json at PAYLOAD_FILE_PATH

  return {
    metadataBytes: jsonData.args[0].value,
    bytecode: jsonData.args[1].value,
  };
}

export async function buildPackagePublishPayload(
  packageDir: string,
  packageName: string,
  namedAddresses: NamedAddress[],
  includedArtifacts: string
) {
  const addressArg = formatNamedAddresses(namedAddresses);
  const payloadFilePath = `build-output-${packageName}-${Date.now()}.json`;
  const buildCommand = `aptos move build-publish-payload --json-output-file ${payloadFilePath} --package-dir ${packageDir} --named-addresses ${addressArg} --included-artifacts ${includedArtifacts}`;
  execSync(buildCommand, { encoding: "utf-8" });
  if (!fs.existsSync(payloadFilePath)) {
    throw new Error(`Build failed with the following command: ${buildCommand}`);
  }
  return payloadFilePath;
}
