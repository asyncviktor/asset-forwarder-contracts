export const CLUSTOR_CONFIG = {
  "devnet": {
    "url": "https://api.devnet.solana.com",
    "chainId": "solana-devnet",
  },
};

export function getClustorConfig(network: string): any {
  if (network != "devnet" && network != "testnet" && network != "mainnet")
    throw new Error("Invalid Clustor, Pass devnet, testnet or mainnet");
  return CLUSTOR_CONFIG[network];
}
