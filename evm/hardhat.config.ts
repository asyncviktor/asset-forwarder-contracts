import "@nomicfoundation/hardhat-toolbox";
import { resolve } from "path";
import "@matterlabs/hardhat-zksync-solc";
import "@matterlabs/hardhat-zksync-deploy";
import "@matterlabs/hardhat-zksync-upgradable";
import "@matterlabs/hardhat-zksync-verify";
import "@openzeppelin/hardhat-upgrades";
import "./scripts/deployUpgradeableAssetForwarder";

import { config as dotenvConfig } from "dotenv";
import { NetworkUserConfig } from "hardhat/types";

interface HardhatArguments {
  network?: string;
  valsetUpdate?: string;
}

const hardhatArguments: HardhatArguments = process.argv.reduce((acc, arg, index, array) => {
  if (arg.startsWith("--network")) {
      acc.network = array[index + 1];
  }
  if (arg.startsWith("--valset_update")) {
      acc.valsetUpdate = array[index + 1];
  }
  return acc;
}, {} as HardhatArguments);

dotenvConfig({ path: resolve(__dirname, "./.env") });

const chainIds = {
  ganache: 5777,
  goerli: 5,
  hardhat: 7545,
  kovan: 42,
  mainnet: 1,
  rinkeby: 4,
  bscTestnet: 97,
  bsc: 56,
  ropsten: 3,
  mumbai: 80001,
  avalanche: 43114,
  polygon: 137,
  avalancheFujiTestnet: 43113,
  arbitrum: 42161,
  arbitrumGoerli: 421613,
  lineaTestnet: 59140,
  fantom_testnet: 4002,
  optimism: 10,
  optimism_kovan: 69,
  optimismGoerli: 420,
  fantom: 250,
  harmony: 1666600000,
  cronos: 25,
  aurora: 1313161554,
  sepolia: 11155111,
  base: 84531,
  dogechainTestnet: 568,
  mantleTestnet: 5001,
  scrollTestnet: 534353,
  zkSync: 324,
  zkSyncTestnet: 300,
  blastSepoliaTestnet: 168587773,
  blast: 81457,
};

// Ensure that we have all the environment variables we need.
const private_key = process.env.PRIVATE_KEY;
if (!private_key) {
  throw new Error("Please set your PRIVATE_KEY in a .env file");
}

const infuraApiKey = process.env.INFURA_API_KEY;
if (!infuraApiKey) {
  throw new Error("Please set your INFURA_API_KEY in a .env file");
}

function getChainConfig(network: keyof typeof chainIds): NetworkUserConfig {
  let url = "";
  url = "https://" + network + ".infura.io/v3/" + infuraApiKey;
  if (network == "polygon") {
    url =
      "https://polygon-mainnet.g.alchemy.com/v2/hCz4x1BLpLDP3NoomXivfaqND37qCSgS";
  } else if (network == "mumbai") {
    url = "https://polygon-rpc.com";
  } else if (network == "bsc") {
    url = "https://bsc-dataseed.binance.org/";
  } else if (network == "avalanche") {
    url = "https://api.avax.network/ext/bc/C/rpc";
  } else if (network == "arbitrum") {
    //42161
    url =
      "https://arbitrum-mainnet.infura.io/v3/fd9c5dbc69de41048405e7072cda9bf9";
  } else if (network == "optimism") {
    //10
    url = "https://mainnet.optimism.io";
  } else if (network == "fantom") {
    //250
    url = "https://rpc.ankr.com/fantom";
  } else if (network == "mainnet") {
    //1
    url = "https://mainnet.infura.io/v3/0d73cc5bbe184146957a9d00764db99f";
    // console.log(url, process.env.PRIVATE_KEY)
  } else if (network == "harmony") {
    //1
    url = "https://api.harmony.one";
    // console.log(url, process.env.PRIVATE_KEY)
  } else if (network == "aurora") {
    //1
    url =
      "https://aurora-mainnet.infura.io/v3/fd9c5dbc69de41048405e7072cda9bf9";
  } else if (network == "blastSepoliaTestnet") {
    url = "https://sepolia.blast.io";
  } else if (network == "cronos") {
    url =
      "https://cronos.w3node.com/a9bec89cdf9b13a5610c9723e1416f5ac888ef987d6a46fceaa4962710488ac7/api";
  } else if (network == "goerli") {
    url = "https://goerli.infura.io/v3/9aa3d95b3bc440fa88ea12eaa4456161";
  } else if (network == "sepolia") {
    url = "https://rpc2.sepolia.org";
  } else if (network == "base") {
    url = "https://goerli.base.org";
  } else if (network == "dogechainTestnet") {
    url = "https://rpc-testnet.dogechain.dog";
  } else if (network == "mantleTestnet") {
    url = "https://rpc.testnet.mantle.xyz/";
  } else if (network == "scrollTestnet") {
    url = "https://alpha-rpc.scroll.io/l2";
  } else if (network == "optimismGoerli") {
    url = "https://optimism-goerli.publicnode.com";
  }

  return {
    // accounts: {
    //   count: 10,
    //   mnemonic,
    //   path: "m/44'/60'/0'/0",
    //   initialIndex:2,
    // },
    accounts: [`${process.env.PRIVATE_KEY}`],
    chainId: chainIds[network],
    url,
    // gasPrice: network == "bsc" ? 20000000000 : 200000000000,
    // gasPrice: 100_000_000_000
  };
}

const config = {
  defaultNetwork: "hardhat",

  gasReporter: {
    currency: "USD",
    enabled: true,
    excludeContracts: [],
    src: "./contracts",
  },
  networks: {
    zkSync: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["zkSync"],
      url: "https://mainnet.era.zksync.io",
      ethNetwork: "mainnet",
      symbol: "ETH",
      verifyURL: "https://zksync2-mainnet-explorer.zksync.io/contract_verification",
      zksync: true
    },
    zkSyncTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["zkSyncTestnet"],
      url: "https://sepolia.era.zksync.dev",
      ethNetwork: "sepolia",
      symbol: "ETH",
      verifyURL: "https://explorer.sepolia.era.zksync.dev/contract_verification",
      zksync: true
    },
    blast: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["blast"],
      url: "https://blast.blockpi.network/v1/rpc/public",
      symbol: "ETH"
  },
    kovan: getChainConfig("kovan"),
    polygon: getChainConfig("polygon"),
    bsc: getChainConfig("bsc"),
    avalanche: getChainConfig("avalanche"),
    arbitrum: getChainConfig("arbitrum"),
    fantom: getChainConfig("fantom"),
    optimism: getChainConfig("optimism"),
    mainnet: getChainConfig("mainnet"),
    harmony: getChainConfig("harmony"),
    aurora: getChainConfig("aurora"),
    cronos: getChainConfig("cronos"),
    goerli: getChainConfig("goerli"),
    sepolia: getChainConfig("sepolia"),
    blastSepoliaTestnet: getChainConfig("blastSepoliaTestnet"),
    dogechainTestnet: getChainConfig("dogechainTestnet"),
    mantleTestnet: getChainConfig("mantleTestnet"),
    scrollTestnet: getChainConfig("scrollTestnet"),
    optimismGoerli: getChainConfig("optimismGoerli"),
  },
  solidity: {
    version: "0.8.20",
    settings: {
      evmVersion: "paris",
      metadata: {
        // Not including the metadata hash
        // https://github.com/paulrberg/solidity-template/issues/31
        bytecodeHash: "none",
      },
      // You should disable the optimizer when debugging
      // https://hardhat.org/hardhat-network/#solidity-optimizer-support
      optimizer: {
        enabled: true,
        runs: 999999,
      },
    },
  },
  paths: {
    artifacts: "./artifacts",
    cache: "./cache",
    sources: "./contracts",
    tests: "./test",
  },
  zksolc: {
    version: "1.4.0", // optional.
    settings: {
      // compilerPath: "zksolc", // optional. Ignored for compilerSource "docker". Can be used if compiler is located in a specific folder
      libraries: {}, // optional. References to non-inlinable libraries
      missingLibrariesPath: "./.zksolc-libraries-cache/missingLibraryDependencies.json", // optional. This path serves as a cache that stores all the libraries that are missing or have dependencies on other libraries. A `hardhat-zksync-deploy` plugin uses this cache later to compile and deploy the libraries, especially when the `deploy-zksync:libraries` task is executed
      isSystem: false, // optional.  Enables Yul instructions available only for zkSync system contracts and libraries
      forceEvmla: false, // optional. Falls back to EVM legacy assembly if there is a bug with Yul
      optimizer: {
        enabled: true, // optional. True by default
        mode: "3" // optional. 3 by default, z to optimize bytecode size
      },
      experimental: {
        dockerImage: "", // deprecated
        tag: "" // deprecated
      }
    }
  },
  typechain: {
    outDir: "typechain",
    target: "ethers-v6"
},

  etherscan: {
    apiKey: {
      blastSepoliaTestnet: "12585f3cbbec4e18acf81cdc798f58a4",
      mainnet: "NQ9P4UIK5VU4P3X3EZZ1THKT99QAGJAUUJ",
      zkSyncTestnet: "NQ9P4UIK5VU4P3X3EZZ1THKT99QAGJAUUJ",
      zkSync: "UWXM66JSY25DSV1NQQBB5J3ZX6H4AA56NN"
      blast: "8DEB3KKIWSF66C3HXJVPYKG2R4MUYM199P",
    },
    customChains: [
      {
        network: "zkSyncTestnet",
        chainId: chainIds["zkSyncTestnet"],
        urls: {
          apiURL: "https://explorer.sepolia.era.zksync.dev/contract_verification",
          browserURL: "https://sepolia.explorer.zksync.io/"
        }
      },
      {
        network: "zkSync",
        chainId: chainIds["zkSync"],
        urls: {
            apiURL: "https://zksync2-mainnet-explorer.zksync.io/contract_verification",
            browserURL: "https://explorer.zksync.io/"
        },
      }
      {
        network: "blastSepoliaTestnet",
        chainId: 168587773,
        urls: {
          apiURL: "https://api.routescan.io/v2/network/testnet/evm/168587773/etherscan",
          browserURL: "https://testnet.blastscan.io"
        }
      },
      {
        network: "blast",
        chainId: chainIds["blast"],
        urls: {
          apiURL: "https://api.blastscan.io/api",
          browserURL: "https://api.blastscan.io"
        }
      },
    ]
  },

};

export default config;
