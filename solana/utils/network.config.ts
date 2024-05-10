export const CLUSTOR_CONFIG = {
  "solana-devnet": {
    "url": "https://api.devnet.solana.com",
    "chainId": "solana-devnet",
  },
};

export function getClustorConfig(network: string): any {
  if (
    network != "solana-devnet" &&
    network != "solana-testnet" &&
    network != "solana-mainnet"
  )
    throw new Error(
      "Invalid Clustor, Pass solana-devnet, solana-testnet or solana-mainnet"
    );
  return CLUSTOR_CONFIG[network];
}
