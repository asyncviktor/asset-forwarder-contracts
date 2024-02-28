require("dotenv").config();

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
  polygonMumbai: 80001,
  avalanche: 43114,
  polygon: 137,
  avalancheFujiTestnet: 43113,
  arbitrum: 42161,
  arbitrum_rinkeby: 421611,
  arbitrumGoerli: 421613,
  arbitrumSepolia: 421614,
  fantom_testnet: 4002,
  optimism: 10,
  optimism_kovan: 69,
  fantom: 250,
  harmony: 1666600000,
  cronos: 25,
  aurora: 1313161554,
  sepolia: 11155111,
  base: 84531,
  dogechainTestnet: 568,
  mantleTestnet: 5001,
  scrollTestnet: 534353,
  lineaTestnet: 59140,
  okx1: 195,
  artheraTestnet: 10243,
  kyotoTestnet: 1998,
  holeskyTestnet: 17000,
  blastSepoliaTestnet: 168587773,
  vgTestnet: 78600,
  katlaTestnet: 167008,
  metisSepolia: 59901,
  mordorTestnet: 63,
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

function getChainConfig(network: keyof typeof chainIds) {
  let url = "",
    api = "",
    explorerUrl = "";
  url = "https://" + network + ".infura.io/v3/" + infuraApiKey;
  switch (network) {
    case "lineaTestnet":
      url = "https://rpc.goerli.linea.build";
      break;
    case "arbitrumGoerli":
      url = "https://goerli-rollup.arbitrum.io/rpc";
      break;
    case "scrollTestnet":
      url = "https://alpha-rpc.scroll.io/l2";
      api = "https://blockscout.scroll.io/api";
      explorerUrl = "https://blockscout.scroll.io/";
      break;
    case "mantleTestnet":
      url = "https://rpc.testnet.mantle.xyz/";
      api = "https://explorer.testnet.mantle.xyz/api";
      explorerUrl = "https://explorer.testnet.mantle.xyz/";
      break;
    case "polygonMumbai":
      url = "https://rpc.ankr.com/polygon";
      break;
    case "okx1":
      url = "https://x1testrpc.okx.com/";
      break;
    case "artheraTestnet":
      url = "https://rpc-test.arthera.net";
      break;
    case "kyotoTestnet":
      url = "https://rpc.testnet.kyotoprotocol.io:8545";
      break;
    case "holeskyTestnet":
      url = "https://ethereum-holesky.publicnode.com";
      api = "https://api-holesky.etherscan.io/api";
      break;
    case "blastSepoliaTestnet":
      url = "https://sepolia.blast.io";
      api =
        "https://api.routescan.io/v2/network/testnet/evm/168587773/etherscan";
      explorerUrl = "https://testnet.blastscan.io/";
      break;
    case "goerli":
      url = "https://goerli.infura.io/v3/91531d5460e34331a77e37156c61e223";
      api = "https://api-goerli.etherscan.io/api";
      explorerUrl = "https://docs.etherscan.io/v/goerli-etherscan/";
      break;
    case "katlaTestnet":
      url = "https://rpc.katla.taiko.xyz";
      api = "https://blockscoutapi.katla.taiko.xyz/api";
      explorerUrl = "https://explorer.katla.taiko.xyz/";
      break;
    case "metisSepolia":
      url = "https://sepolia.rpc.metisdevops.link/";
      api = "https://sepolia.explorer.metisdevops.link/api";
      explorerUrl = "https://sepolia.explorer.metisdevops.link/";
      break;
    case "mordorTestnet":
      url = "https://rpc.mordor.etccooperative.org";
      api = "https://etc-mordor.blockscout.com/api/";
      explorerUrl = "https://etc-mordor.blockscout.com/";
      break;
    default:
      throw new Error("Chain Unknown, Add It in chain.config.ts");
  }

  return {
    accounts: [`${process.env.PRIVATE_KEY}`],
    chainId: chainIds[network],
    url,
    api,
    explorerUrl,
  };
}

export const config = {
  networks: {
    polygonMumbai: getChainConfig("polygonMumbai"),
    mantleTestnet: getChainConfig("mantleTestnet"),
    scrollTestnet: getChainConfig("scrollTestnet"),
    arbitrumGoerli: getChainConfig("arbitrumGoerli"),
    lineaTestnet: getChainConfig("lineaTestnet"),
    okx1: getChainConfig("okx1"),
    artheraTestnet: getChainConfig("artheraTestnet"),
    kyotoTestnet: getChainConfig("kyotoTestnet"),
    holeskyTestnet: getChainConfig("holeskyTestnet"),
    blastSepoliaTestnet: getChainConfig("blastSepoliaTestnet"),
    goerli: getChainConfig("goerli"),
    katlaTestnet: getChainConfig("katlaTestnet"),
    metisSepolia: getChainConfig("metisSepolia"),
    mordorTestnet: getChainConfig("mordorTestnet"),
  },
  etherscan: {
    apiKey: {
      polygonMumbai: "YBTWTE1HPM8G48435PW911BJWQ954BPP1F",
      ropsten: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
      avalancheFujiTestnet: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
      sepolia: "2GCDSTNXT5YGH4NPGI6M97VQIC533R1MBZ",
      goerli: "2GCDSTNXT5YGH4NPGI6M97VQIC533R1MBZ",
      dogechainTestnet: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
      mantleTestnet: "fa7e1f1c-058b-4070-93dc-0fa53c15c2c3",
      scrollTestnet: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
      arbitrumGoerli: "6XEVXPKF5RMB577JNKKHWZ3M72Q7ZN1KN8",
      lineaTestnet: "N6YZUFXQEVHDJ3Z5SEMDIBWVKW96UBX4B8",
      artheraTestnet: "N6YZUFXQEVHDJ3Z5SEMDIBWVKW96UBX4B8",
      kyotoTestnet: "N6YZUFXQEVHDJ3Z5SEMDIBWVKW96UBX4B8",
      holeskyTestnet: "2GCDSTNXT5YGH4NPGI6M97VQIC533R1MBZ",
      blastSepoliaTestnet: "2GCDSTNXT5YGH4NPGI6M97VQIC533R1MBZ",
      katlaTestnet: "2GCDSTNXT5YGH4NPGI6M97VQIC533R1MBZ",
      metisSepolia: "2GCDSTNXT5YGH4NPGI6M97VQIC533R1MBZ",
      mordorTestnet: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
    },
  },
};
