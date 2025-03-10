import fs from "fs";

async function fixJsonFile(filePath: string) {
  let content = fs.readFileSync(filePath, "utf-8");
  content = content.replace(/,\s*}/g, "}");
  fs.writeFileSync(filePath, content, "utf-8");
}

function fixContractInfo(contractFileName: string) {
  // Read files
  const contractAbi = fs.readFileSync(
    `${__dirname}/../artifacts/${contractFileName}.json`,
    "utf8"
  );
  const contractFile = fs.readFileSync(
    `${__dirname}/../artifacts/${contractFileName}.contract`,
    "utf8"
  );
  // Stringify contents
  const contractAbiStringified = JSON.stringify(contractAbi);
  const contractFileStringified = JSON.stringify(contractFile);
  // Write to a new file
  fs.writeFileSync(
    `${__dirname}/../types/contract-info/${contractFileName}.ts`,
    `export const ContractAbi = ${contractAbiStringified};\nexport const ContractFile = ${contractFileStringified};`
  );
}

export default async function main(): Promise<void> {
  // to fix issue that @727-ventures/typechain-types creates
  fixJsonFile(`${__dirname}/../types/data/token.json`);
  fixJsonFile(`${__dirname}/../types/data/asset_forwarder.json`);
  fixJsonFile(`${__dirname}/../types/data/lp_token.json`);
  fixJsonFile(`${__dirname}/../types/data/message_handler.json`);

  // Read files
  fixContractInfo("token");
  fixContractInfo("asset_forwarder");
  fixContractInfo("message_handler");
  fixContractInfo("lp_token");
}

main()
  .then(() => {})
  .catch(console.log);
