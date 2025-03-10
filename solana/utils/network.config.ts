export const CLUSTOR_CONFIG = {
  "solana-devnet": {
    "url": "https://api.devnet.solana.com",
    "chainId": "solana-devnet",
  },
  "solana": {
    "url": "https://api.mainnet-beta.solana.com",
    "chainId": "solana",
  },
};

export function getClustorConfig(network: string): any {
  if (
    network != "solana-devnet" &&
    network != "solana-testnet" &&
    network != "solana"
  )
    throw new Error(
      "Invalid Clustor, Pass solana-devnet, solana-testnet or solana"
    );
  return CLUSTOR_CONFIG[network];
}
