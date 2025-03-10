import "@nomicfoundation/hardhat-toolbox";
import { resolve } from "path";
import "@matterlabs/hardhat-zksync-solc";
import "@matterlabs/hardhat-zksync-deploy";
// import "@matterlabs/hardhat-zksync-upgradable";
import "@matterlabs/hardhat-zksync-verify";
import "@openzeppelin/hardhat-upgrades";
import "./scripts/deployUpgradeableAssetForwarder";
import "./scripts/upgradeGateway";
import "./scripts/deployUpgradeableERC20";
import "./scripts/dummy";
import "./scripts/upgradeAssetForwarder";

import { config as dotenvConfig } from "dotenv";
import { NetworkUserConfig } from "hardhat/types";

interface HardhatArguments {
  network?: string;
  valsetUpdate?: string;
}

const hardhatArguments: HardhatArguments = process.argv.reduce(
  (acc, arg, index, array) => {
    if (arg.startsWith("--network")) {
      acc.network = array[index + 1];
    }
    if (arg.startsWith("--valset_update")) {
      acc.valsetUpdate = array[index + 1];
    }
    return acc;
  },
  {} as HardhatArguments,
);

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
  fantom: 250,
  harmony: 1666600000,
  cronos: 25,
  aurora: 1313161554,
  sepolia: 11155111,
  baseTestnet: 84531,
  dogechainTestnet: 568,
  mantleTestnet: 5001,
  scrollTestnet: 534353,
  holeskyTestnet: 17000,
  blastSepoliaTestnet: 168587773,
  vanguardTestnet: 78600,
  katlaTestnet: 167008,
  fireChainTestnet: 997,
  metisSepolia: 59901,
  mordorTestnet: 63,
  polygonZkEVM: 1101,
  linea: 59144,
  base: 8453,
  mantle: 5000,
  scroll: 534352,
  manta: 169,
  rootstock: 30,
  blast: 81457,
  zkSync: 324,
  zkSyncTestnet: 300,
  boba: 288,
  mode: 34443,
  rollux: 570,
  modeTestnet: 919,
  bobaTestnet: 28882,
  rolluxTestnet: 57000,
  vanarTestnet: 78600,
  berachainTestnet: 80085,
  fireTestnet: 997,
  arbitrumSepolia: 421614,
  tenTestnet: 443,
  holeskey: 17000,
  scrollSepolia: 534351,
  amoy: 80002,
  baseSepolia: 84532,
  metis: 1088,
  arthera: 10242,
  oasys: 248,
  saakuru: 7225878,
  bitlayer: 200901,
  taiko: 167000,
  dogeChain: 2000,
  kyoto: 1997,
  oasisSapphire: 23294,
  xLayer: 196,
  fire: 995,
  donatuz: 42026,
  vanar: 2040,
  matchain: 698,
  tangle: 5845,
  movementTestnet: 30732,
  redbellyTestnet: 153,
  shido: 9008,
  odyssey: 153153,
  nahmii: 4061,
  nero: 1689,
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
  } else if (network == "holeskyTestnet") {
    url = " https://ethereum-holesky.publicnode.com";
  } else if (network == "blastSepoliaTestnet") {
    url = "https://sepolia.blast.io";
  } else if (network == "vanguardTestnet") {
    url = "https://rpc-vanguard.vanarchain.com/";
  } else if (network == "katlaTestnet") {
    url = "https://rpc.katla.taiko.xyz";
  } else if (network == "fireChainTestnet") {
    url = "https://rpc-testnet.5ire.network";
  } else if (network == "metisSepolia") {
    url = "https://sepolia.rpc.metisdevops.link/";
  } else if (network == "mordorTestnet") {
    url = "https://rpc.mordor.etccooperative.org";
  } else if (network == "mantle") {
    url = "https://rpc.mantle.xyz";
  } else if (network == "manta") {
    url = "https://1rpc.io/manta";
  } else if (network == "rootstock") {
    url = "https://public-node.rsk.co";
  } else if (network == "scroll") {
    url = "https://rpc.scroll.io";
  } else if (network == "modeTestnet") {
    url = "https://sepolia.mode.network/";
  } else if (network == "bobaTestnet") {
    url = "https://sepolia.boba.network/";
  } else if (network == "baseSepolia") {
    url = "https://sepolia.base.org";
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
  // defaultNetwork: "hardhat",
  // defaultNetwork: "zksync",
  defaultNetwork: hardhatArguments.network || "hardhat",

  gasReporter: {
    currency: "USD",
    enabled: true,
    excludeContracts: [],
    src: "./contracts",
  },
  networks: {
    hardhat: {
      accounts: {
        private_key,
      },
      chainId: chainIds.hardhat,
      mining: {
        auto: true,
        interval: 100,
      },
    },
    ganache1_devnet_alpha: {
      chainId: 7545,
      url: "https://rc-testnet1.routerprotocol.com//",
      accounts: [private_key],
    },
    ganache2_devnet_alpha: {
      chainId: 8545,
      url: "https://rc-testnet2.routerprotocol.com//",
      accounts: [private_key],
    },
    ganache1_multinode: {
      chainId: 6545,
      url: "http://3.7.30.69:7545/",
      accounts: [private_key],
    },
    ganache2_multinode: {
      chainId: 7545,
      url: "https://devnet-ganache2.routerprotocol.com/",
      accounts: [private_key],
    },
    ganache3_multinode: {
      chainId: 8545,
      url: "https://devnet-ganache3.routerprotocol.com/",
      accounts: [private_key],
    },
    ganache1: {
      chainId: 7545,
      url: "http://localhost:7545/",
      accounts: [private_key],
    },
    ganache1_local_docker: {
      chainId: 7545,
      url: "http://host.docker.internal:7545/",
      accounts: [private_key],
    },
    ganache2_local_docker: {
      chainId: 8545,
      url: "http://host.docker.internal:8545/",
      accounts: [private_key],
    },
    ganache2: {
      chainId: 8545,
      url: "http://localhost:8545",
      accounts: [private_key],
    },
    ropsten: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["ropsten"],
      url: "https://ropsten.infura.io/v3/74c8b06d2481408c86fe936c11657def",
    },
    rinkeby: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["rinkeby"],
      url: "https://rinkeby.infura.io/v3/" + infuraApiKey + "",
    },
    bscTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["bscTestnet"],
      url: "https://data-seed-prebsc-1-s1.binance.org:8545",
    },
    avalancheFujiTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: 43113,
      url: "https://api.avax-test.network/ext/bc/C/rpc",
    },
    polygonMumbai: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["mumbai"],
      url: "https://polygon-mumbai.g.alchemy.com/v2/BZ0E4emoGVd4i2_R6I_BcEbqAecpv7Gf",
    },
    baseTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["baseTestnet"],
      url: "https://goerli.base.org",
    },
    base: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["base"],
      url: "https://mainnet.base.org",
    },
    arbitrumGoerli: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["arbitrumGoerli"],
      url: "https://goerli-rollup.arbitrum.io/rpc",
      symbol: "AGOR",
    },
    polygonZkEVM: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["polygonZkEVM"],
      url: "https://rpc.ankr.com/polygon_zkevm",
      symbol: "ETH",
    },
    linea: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["linea"],
      url: "https://rpc.linea.build",
      symbol: "ETH",
    },
    blast: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["blast"],
      url: "https://blast.blockpi.network/v1/rpc/public",
      symbol: "ETH",
    },
    lineaTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["lineaTestnet"],
      url: "https://rpc.goerli.linea.build",
      symbol: "ETH",
    },
    zkSync: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["zkSync"],
      url: "https://mainnet.era.zksync.io",
      ethNetwork: "mainnet",
      symbol: "ETH",
      verifyURL: "https://explorer.era.zksync.dev/contract_verification",
      zksync: true,
    },
    zkSyncTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["zkSyncTestnet"],
      url: "https://sepolia.era.zksync.dev",
      ethNetwork: "sepolia",
      symbol: "ETH",
      verifyURL:
        "https://explorer.sepolia.era.zksync.dev/contract_verification",
      zksync: true,
    },
    vanarTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["vanarTestnet"],
      url: "https://rpc-vanguard.vanarchain.com",
      symbol: "VG",
    },
    berachainTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["berachainTestnet"],
      url: "https://artio.rpc.berachain.com",
      symbol: "BERA",
    },
    fireTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["fireTestnet"],
      url: "https://rpc.ga.5ire.network/",
      symbol: "5ire",
    },
    arbitrumSepolia: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["arbitrumSepolia"],
      url: "https://public.stackup.sh/api/v1/node/arbitrum-sepolia",
      symbol: "ETH",
    },
    tenTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["tenTestnet"],
      url: "https://testnet.ten.xyz/v1/query/address?token=e2312f17aba7bd76608b1dfc253e9096b59ccd4a",
      symbol: "ETH",
    },
    holeskey: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["holeskey"],
      url: "https://ethereum-holesky.blockpi.network/v1/rpc/public",
      symbol: "ETH",
    },
    scrollSepolia: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["scrollSepolia"],
      url: "https://sepolia-rpc.scroll.io",
      symbol: "ETH",
    },
    amoy: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["amoy"],
      url: "https://rpc-amoy.polygon.technology",
      symbol: "MATIC",
    },
    rollux: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["rollux"],
      url: "https://rpc.rollux.com",
      symbol: "SYS",
    },
    saakuruTestnet: {
      url: "https://rpc-testnet.saakuru.network",
      chainId: 247253,
      accounts: [private_key],
      live: true,
      saveDeployments: true,
      gasPrice: 0,
      gas: 30000000,
    },
    heklaTestnet: {
      url: "https://rpc.hekla.taiko.xyz/",
      chainId: 167009,
      accounts: [private_key],
      live: true,
      saveDeployments: true,
    },
    boba: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["boba"],
      url: "https://mainnet.boba.network",
      symbol: "ETH",
    },
    mode: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["mode"],
      url: "https://mainnet.mode.network",
      symbol: "ETH",
    },
    rolluxTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["rolluxTestnet"],
      url: "https://rpc-tanenbaum.rollux.com",
      symbol: "TSYS",
    },
    metis: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["metis"],
      url: "https://metis-mainnet.public.blastapi.io",
      symbol: "METIS",
    },
    arthera: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["arthera"],
      url: "https://rpc.arthera.net",
      symbol: "AA",
    },
    saakuru: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["saakuru"],
      url: "https://rpc.saakuru.network",
      live: true,
      gasPrice: 0,
      symbol: "OAS",
    },
    oasys: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["oasys"],
      url: "https://oasys.blockpi.network/v1/rpc/public",
      symbol: "OAS",
    },
    bitlayer: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["bitlayer"],
      url: "https://rpc.ankr.com/bitlayer",
      symbol: "BTC",
    },
    taiko: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["taiko"],
      url: "https://rpc.taiko.xyz",
      symbol: "ETH",
    },
    dogeChain: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["dogeChain"],
      url: "https://rpc.dogechain.dog",
      symbol: "DOGE",
    },
    kyoto: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["kyoto"],
      url: "https://rpc.kyotochain.io",
      symbol: "KYOTO",
    },
    oasisSapphire: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["oasisSapphire"],
      url: "https://sapphire.oasis.io",
      symbol: "ROSE",
    },
    xLayer: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["xLayer"],
      url: "https://rpc.xlayer.tech",
      symbol: "OKB",
    },
    fire: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["fire"],
      url: "https://rpc.5ire.network",
      symbol: "5ire",
    },
    donatuz: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["donatuz"],
      url: "https://rpc.donatuz.com/",
      symbol: "ETH",
    },
    vanar: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["vanar"],
      url: "https://rpc.vanarchain.com",
      symbol: "VANRY",
    },
    matchain: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["matchain"],
      url: "https://rpc.matchain.io",
      symbol: "BNB",
    },
    tangle: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["tangle"],
      url: "https://rpc.tangle.tools",
      symbol: "TNT",
    },
    movementTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["movementTestnet"],
      url: "https://mevm.devnet.imola.movementnetwork.xyz",
      symbol: "MOVE",
    },
    redbellyTestnet: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["redbellyTestnet"],
      url: "https://governors.testnet.redbelly.network",
      symbol: "RBNT",
    },
    shido: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["shido"],
      url: "https://rpc-delta-nodes.shidoscan.com",
      symbol: "SHIDO",
    },
    odyssey: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["odyssey"],
      url: "https://node.dioneprotocol.com/ext/bc/D/rpc",
      symbol: "DIONE",
    },
    nahmii: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["nahmii"],
      url: "https://rpc.n3.nahmii.io/",
      symbol: "ETH",
    },
    nero: {
      saveDeployments: true,
      accounts: [private_key],
      chainId: chainIds["nero"],
      url: "https://rpc.nerochain.io",
      symbol: "NERO",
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
    dogechainTestnet: getChainConfig("dogechainTestnet"),
    mantleTestnet: getChainConfig("mantleTestnet"),
    scroll: getChainConfig("scroll"),
    manta: getChainConfig("manta"),
    rootstock: getChainConfig("rootstock"),
    mantle: getChainConfig("mantle"),
    scrollTestnet: getChainConfig("scrollTestnet"),
    holeskyTestnet: getChainConfig("holeskyTestnet"),
    blastSepoliaTestnet: getChainConfig("blastSepoliaTestnet"),
    vanguardTestnet: getChainConfig("vanguardTestnet"),
    katlaTestnet: getChainConfig("katlaTestnet"),
    fireChainTestnet: getChainConfig("fireChainTestnet"),
    metisSepolia: getChainConfig("metisSepolia"),
    mordorTestnet: getChainConfig("mordorTestnet"),
    bobaTestnet: getChainConfig("bobaTestnet"),
    modeTestnet: getChainConfig("modeTestnet"),
    baseSepolia: getChainConfig("baseSepolia"),
  },
  paths: {
    artifacts: "./artifacts",
    cache: "./cache",
    sources: "./contracts",
    tests: "./test",
    // deploy: "./deploy",
    // deployments: "./deployments",
    // imports: "./imports",
  },
  solidity: {
    version: "0.8.21",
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
  zksolc: {
    version: "1.4.0", // optional.
    settings: {
      // compilerPath: "zksolc", // optional. Ignored for compilerSource "docker". Can be used if compiler is located in a specific folder
      libraries: {
        "contracts/libraries/ValsetUpdate.sol": {
          ValsetUpdate: "0xc007A913EDA54ee02996F6685e5E24F4fe0FcE7E",
        },
      }, // optional. References to non-inlinable libraries
      missingLibrariesPath:
        "./.zksolc-libraries-cache/missingLibraryDependencies.json", // optional. This path serves as a cache that stores all the libraries that are missing or have dependencies on other libraries. A `hardhat-zksync-deploy` plugin uses this cache later to compile and deploy the libraries, especially when the `deploy-zksync:libraries` task is executed
      isSystem: false, // optional.  Enables Yul instructions available only for zkSync system contracts and libraries
      forceEvmla: false, // optional. Falls back to EVM legacy assembly if there is a bug with Yul
      optimizer: {
        enabled: true, // optional. True by default
        mode: "3", // optional. 3 by default, z to optimize bytecode size
      },
      experimental: {
        dockerImage: "", // deprecated
        tag: "", // deprecated
      },
    },
  },
  typechain: {
    outDir: "typechain",
    target: "ethers-v6",
  },
  etherscan: {
    apiKey: {
      mainnet: "NQ9P4UIK5VU4P3X3EZZ1THKT99QAGJAUUJ",
      aurora: "",
      opera: "UWXM66JSY25DSV1NQQBB5J3ZX6H4AA56NN",
      rootstock: "a0df15f1-05f1-4a12-a946-2d454a913b5d",
      bsc: "5IJJ2ZZMTM5B47WAXG4TYBFKWNETKH6583",
      optimisticEthereum: "D922B3PHZXNRX6DJIMQEB4MMNBI7KPW7RC",
      polygon: "YBTWTE1HPM8G48435PW911BJWQ954BPP1F",
      avalanche: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
      arbitrumOne: "GQK7DZDU2D7ZY1Q4YY13TXD298PWGHF37S",
      polygonMumbai: "YBTWTE1HPM8G48435PW911BJWQ954BPP1F",
      ropsten: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
      avalancheFujiTestnet: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
      sepolia: "NQ9P4UIK5VU4P3X3EZZ1THKT99QAGJAUUJ",
      goerli: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
      dogechainTestnet: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
      mantleTestnet: "fa7e1f1c-058b-4070-93dc-0fa53c15c2c3",
      scrollTestnet: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
      blastSepoliaTestnet: "12585f3cbbec4e18acf81cdc798f58a4",
      holeskyTestnet: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
      vanguardTestnet: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
      katlaTestnet: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
      fireChainTestnet: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
      mordorTestnet: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
      metisSepolia: "metis", // apiKey is not required, just set a placeholder
      scroll: "C5ZKZYYUQU8E6B46ECYCC6SIITW57P64NC",
      linea: "RGH8ZC3AHACS7F38Q32BU5WBZUPK2QRTSM",
      base: "1WEYC7VTN2SMPXT7TRC2YYYN75Z8KJP6Q7",
      blast: "8DEB3KKIWSF66C3HXJVPYKG2R4MUYM199P",
      polygonZkEVM: "1H5P5D6C9D2QXZUKPGKKQD66DS6JBX4YDQ",
      modeTestnet: "12585f3cbbec4e18acf81cdc798f58a4",
      bobaTestnet: "12585f3cbbec4e18acf81cdc798f58a4",
      rolluxTestnet: "12585f3cbbec4e18acf81cdc798f58a4",
      arbitrumSepolia: "GQK7DZDU2D7ZY1Q4YY13TXD298PWGHF37S",
      holeskey: "NQ9P4UIK5VU4P3X3EZZ1THKT99QAGJAUUJ",
      scrollSepolia: "C5ZKZYYUQU8E6B46ECYCC6SIITW57P64NC",
      amoy: "YBTWTE1HPM8G48435PW911BJWQ954BPP1F",
      heklaTestnet: "YBTWTE1HPM8G48435PW911BJWQ954BPP1F",
      baseSepolia: "1WEYC7VTN2SMPXT7TRC2YYYN75Z8KJP6Q7",
      rollux: "12585f3cbbec4e18acf81cdc798f58a4",
      boba: "12585f3cbbec4e18acf81cdc798f58a4",
      mode: "12585f3cbbec4e18acf81cdc798f58a4",
      metis: "12585f3cbbec4e18acf81cdc798f58a4",
      arthera: "12585f3cbbec4e18acf81cdc798f58a4",
      oasys: "12585f3cbbec4e18acf81cdc798f58a4",
      saakuru: "12585f3cbbec4e18acf81cdc798f58a4",
      bitlayer: "12585f3cbbec4e18acf81cdc798f58a4",
      taiko: "NU818T9DKZH456UN1RKZ5XBCNG1XI3IZWI",
      dogeChain: "12585f3cbbec4e18acf81cdc798f58a4",
      kyoto: "12585f3cbbec4e18acf81cdc798f58a4",
      oasisSapphire: "12585f3cbbec4e18acf81cdc798f58a4",
      xLayer: "NU818T9DKZH456UN1RKZ5XBCNG1XI3IZWI",
      fire: "NU818T9DKZH456UN1RKZ5XBCNG1XI3IZWI",
      vanar: "NU818T9DKZH456UN1RKZ5XBCNG1XI3IZWI",
      matchain: "NU818T9DKZH456UN1RKZ5XBCNG1XI3IZWI",
    },
    customChains: [
      {
        network: "modeTestnet",
        chainId: chainIds["modeTestnet"],
        urls: {
          apiURL: "https://sepolia.explorer.mode.network/api",
          browserURL: "https://sepolia.explorer.mode.network/",
        },
      },
      {
        network: "bobaTestnet",
        chainId: chainIds["bobaTestnet"],
        urls: {
          apiURL: "https://explorer.testnet.mantle.xyz//api",
          browserURL: "https://explorer.testnet.mantle.xyz//",
        },
      },
      {
        network: "mordorTestnet",
        chainId: 63,
        urls: {
          apiURL: "https://etc-mordor.blockscout.com/api/",
          browserURL: "https://etc-mordor.blockscout.com/",
        },
      },
      {
        network: "metisSepolia",
        chainId: 59901,
        urls: {
          apiURL: "https://sepolia.explorer.metisdevops.link/api",
          browserURL: "https://sepolia.explorer.metisdevops.link/",
        },
      },
      {
        network: "fireChainTestnet",
        chainId: 997,
        urls: {
          apiURL: "https://explorer.ga.5ire.network/api",
          browserURL: "https://explorer.ga.5ire.network",
        },
      },
      {
        network: "scroll",
        chainId: 534352,
        urls: {
          apiURL: "https://api.scrollscan.com/api",
          browserURL: "https://api.scrollscan.com/",
        },
      },
      {
        network: "linea",
        chainId: 59144,
        urls: {
          apiURL: "https://api.lineascan.build/api",
          browserURL: "https://api.lineascan.build/",
        },
      },
      {
        network: "base",
        chainId: 8453,
        urls: {
          apiURL: "https://api.basescan.org/api",
          browserURL: "https://api.basescan.org/",
        },
      },
      {
        network: "katlaTestnet",
        chainId: 167008,
        urls: {
          apiURL: "https://blockscoutapi.katla.taiko.xyz/api",
          browserURL: "https://explorer.katla.taiko.xyz",
        },
      },
      {
        network: "vanguardTestnet",
        chainId: 78600,
        urls: {
          apiURL: "https://rpc-vanguard.vanarchain.com/api",
          browserURL: "https://explorer-vanguard.vanarchain.com/",
        },
      },
      {
        network: "blastSepoliaTestnet",
        chainId: 168587773,
        urls: {
          apiURL:
            "https://api.routescan.io/v2/network/testnet/evm/168587773/etherscan",
          browserURL: "https://testnet.blastscan.io",
        },
      },
      {
        network: "holeskyTestnet",
        chainId: 17000,
        urls: {
          apiURL: "https://api-holesky.etherscan.io/api",
          browserURL: "https://holesky.beaconcha.in",
        },
      },
      {
        network: "dogechainTestnet",
        chainId: 568,
        urls: {
          apiURL: "https://explorer-testnet.dogechain.dog/api",
          browserURL: "https://explorer-testnet.dogechain.dog/",
        },
      },
      {
        network: "scrollTestnet",
        chainId: 534353,
        urls: {
          apiURL: "https://blockscout.scroll.io/api",
          browserURL: "https://blockscout.scroll.io/",
        },
      },
      {
        network: "scrollSepolia",
        chainId: chainIds["scrollSepolia"],
        urls: {
          apiURL: "https://sepolia.scrollscan.com/api",
          browserURL: "https://sepolia.scrollscan.com/",
        },
      },
      {
        network: "mantleTestnet",
        chainId: 5001,
        urls: {
          apiURL: "https://explorer.testnet.mantle.xyz//api",
          browserURL: "https://explorer.testnet.mantle.xyz//",
        },
      },
      {
        network: "rolluxTestnet",
        chainId: chainIds["rolluxTestnet"],
        urls: {
          apiURL: "https://rollux.tanenbaum.io/api",
          browserURL: "https://rollux.tanenbaum.io/",
        },
      },
      {
        network: "rollux",
        chainId: chainIds["rollux"],
        urls: {
          apiURL: "https://explorer.rollux.com/api",
          browserURL: "https://explorer.rollux.com/",
        },
      },
      {
        network: "boba",
        chainId: chainIds["boba"],
        urls: {
          apiURL:
            "https://api.routescan.io/v2/network/mainnet/evm/288/etherscan",
          browserURL: "https://bobascan.com/",
        },
      },
      {
        network: "mode",
        chainId: chainIds["mode"],
        urls: {
          apiURL: "https://explorer.mode.network/api/",
          browserURL: "https://explorer.mode.network/",
        },
      },
      {
        network: "arbitrumSepolia",
        chainId: chainIds["arbitrumSepolia"],
        urls: {
          apiURL: "https://sepolia.arbiscan.io/api/",
          browserURL: "https://sepolia.arbiscan.io/",
        },
      },
      {
        network: "heklaTestnet",
        chainId: 167009,
        urls: {
          apiURL: "https://sepolia.arbiscan.io/api/",
          browserURL: "https://sepolia.arbiscan.io/",
        },
      },
      {
        network: "amoy",
        chainId: chainIds["amoy"],
        urls: {
          apiURL: "https://api-amoy.polygonscan.com/api",
          browserURL: "https://amoy.polygonscan.com/",
        },
      },
      {
        network: "baseSepolia",
        chainId: chainIds["baseSepolia"],
        urls: {
          apiURL: "https://api-sepolia.basescan.org/api",
          browserURL: "https://sepolia.basescan.org/",
        },
      },
      {
        network: "metis",
        chainId: chainIds["metis"],
        urls: {
          apiURL:
            "https://api.routescan.io/v2/network/mainnet/evm/1088/etherscan",
          browserURL: "https://explorer.metis.io/",
        },
      },
      {
        network: "arthera",
        chainId: chainIds["arthera"],
        urls: {
          apiURL: "https://explorer.mode.network/api/",
          browserURL: "https://explorer.mode.network/",
        },
      },
      {
        network: "saakuru",
        chainId: 7225878,
        urls: {
          apiURL: "https://explorer.saakuru.network/api",
          browserURL: "https://explorer.saakuru.network/",
        },
      },
      {
        network: "oasys",
        chainId: chainIds["oasys"],
        urls: {
          apiURL: "https://explorer.oasys.games/api",
          browserURL: "https://explorer.oasys.games/",
        },
      },
      {
        network: "bitlayer",
        chainId: chainIds["bitlayer"],
        urls: {
          apiURL: "https://api.btrscan.com/scan/api",
          browserURL: "https://www.btrscan.com/",
        },
      },
      {
        network: "taiko",
        chainId: chainIds["taiko"],
        urls: {
          apiURL: "https://api.taikoscan.io/api",
          browserURL: "https://taikoscan.io/",
        },
      },
      {
        network: "dogeChain",
        chainId: chainIds["dogeChain"],
        urls: {
          apiURL: "https://explorer.dogechain.dog/api",
          browserURL: "https://explorer.dogechain.dog",
        },
      },
      {
        network: "kyoto",
        chainId: chainIds["kyoto"],
        urls: {
          apiURL: "https://kyotoscan.io/api/",
          browserURL: "https://kyotoscan.io",
        },
      },
      {
        network: "oasisSapphire",
        chainId: chainIds["oasisSapphire"],
        urls: {
          apiURL: "https://explorer.oasis.io/api",
          browserURL: "https://explorer.oasis.io/",
        },
      },
      {
        network: "xLayer",
        chainId: chainIds["xLayer"],
        urls: {
          apiURL: "https://www.oklink.com/api/v5/explorer/eth/api",
          browserURL: "https://www.okx.com/web3/explorer/xlayer",
        },
      },
      {
        network: "vanar",
        chainId: chainIds["vanar"],
        urls: {
          apiURL: "https://explorer.vanarchain.com/api/v2",
          browserURL: "https://explorer.vanarchain.com/",
        },
      },
      {
        network: "matchain",
        chainId: chainIds["matchain"],
        urls: {
          apiURL: "",
          browserURL: "https://www.matchscan.io/",
        },
      },
      {
        network: "tangle",
        chainId: chainIds["tangle"],
        urls: {
          apiURL: "",
          browserURL: "https://explorer.tangle.tools/",
        },
      },
      {
        network: "movementTestnet",
        chainId: chainIds["movementTestnet"],
        urls: {
          apiURL: "https://explorer.devnet.imola.movementnetwork.xyz/api",
          browserURL: "https://explorer.devnet.imola.movementnetwork.xyz",
        },
      },
      {
        network: "redbellyTestnet",
        chainId: chainIds["redbellyTestnet"],
        urls: {
          apiURL: "https://explorer.testnet.redbelly.network/api",
          browserURL: "https://explorer.testnet.redbelly.network/",
        },
      },
    ],
  },
};

export default config;
