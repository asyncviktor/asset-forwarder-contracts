import "@typechain/hardhat";
import { resolve } from "path";
import "@matterlabs/hardhat-zksync-solc";
import "@matterlabs/hardhat-zksync-deploy";
import "@matterlabs/hardhat-zksync-upgradable";
import "@matterlabs/hardhat-zksync-verify";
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
    zkSync: 324,
    zkSyncTestnet: 300,
    arbitrumGoerli: 421613,
    polygonZkEVM: 1101,
    linea: 59144,
    lineaTestnet: 59140,
    fantom_testnet: 4002,
    optimism: 10,
    optimism_kovan: 69,
    fantom: 250,
    harmony: 1666600000,
    cronos: 25,
    aurora: 1313161554,
    sepolia: 11155111,
    base: 8453,
    dogechainTestnet: 568,
    mantleTestnet: 5001,
    scroll: 534352,
    scrollTestnet: 534353
};

// Ensure that we have all the environment variables we need.
const private_key = process.env.USDC_PRIV_KEY;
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
        url = "https://polygon-mainnet.g.alchemy.com/v2/hCz4x1BLpLDP3NoomXivfaqND37qCSgS";
    } else if (network == "mumbai") {
        url = "https://polygon-rpc.com";
    } else if (network == "bsc") {
        url = "https://bsc-dataseed.binance.org/";
    } else if (network == "avalanche") {
        url = "https://api.avax.network/ext/bc/C/rpc";
    } else if (network == "arbitrum") {
        //42161
        url = "https://arbitrum.llamarpc.com";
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
        url = "https://aurora-mainnet.infura.io/v3/fd9c5dbc69de41048405e7072cda9bf9";
    } else if (network == "cronos") {
        url = "https://cronos.w3node.com/a9bec89cdf9b13a5610c9723e1416f5ac888ef987d6a46fceaa4962710488ac7/api";
    } else if (network == "goerli") {
        url = "https://goerli.infura.io/v3/9aa3d95b3bc440fa88ea12eaa4456161";
    } else if (network == "sepolia") {
        url = "https://rpc2.sepolia.org";
    } else if (network == "base") {
        url = "https://mainnet.base.org";
    } else if (network == "dogechainTestnet") {
        url = "https://rpc-testnet.dogechain.dog";
    } else if (network == "mantleTestnet") {
        url = "https://rpc.testnet.mantle.xyz/";
    } else if (network == "scroll") {
        url = "https://rpc.scroll.io";
    } else if (network == "scrollTestnet") {
        url = "https://alpha-rpc.scroll.io/l2";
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
        url
        // gasPrice: network == "bsc" ? 20000000000 : 200000000000,
        // gasPrice: 100_000_000_000
    };
}

const config = {
    // defaultNetwork: "hardhat",
    // defaultNetwork: "hardhat",
    // defaultNetwork: "zksync",
    defaultNetwork: hardhatArguments.network || "hardhat",

    gasReporter: {
        currency: "USD",
        enabled: true,
        excludeContracts: [],
        src: "./contracts"
    },
    networks: {
        hardhat: {
            accounts: {
                private_key
            },
            chainId: chainIds.hardhat,
            mining: {
                auto: true,
                interval: 100
            }
        },
        ganache1_devnet_alpha: {
            chainId: 7545,
            url: "https://rc-testnet1.routerprotocol.com//",
            accounts: [private_key]
        },
        ganache2_devnet_alpha: {
            chainId: 8545,
            url: "https://rc-testnet2.routerprotocol.com//",
            accounts: [private_key]
        },
        ganache1_multinode: {
            chainId: 6545,
            url: "http://3.7.30.69:7545/",
            accounts: [private_key]
        },
        ganache2_multinode: {
            chainId: 7545,
            url: "https://devnet-ganache2.routerprotocol.com/",
            accounts: [private_key]
        },
        ganache3_multinode: {
            chainId: 8545,
            url: "https://devnet-ganache3.routerprotocol.com/",
            accounts: [private_key]
        },
        ganache1: {
            chainId: 7545,
            url: "http://localhost:7545/",
            accounts: [private_key]
        },
        ganache1_local_docker: {
            chainId: 7545,
            url: "http://host.docker.internal:7545/",
            accounts: [private_key]
        },
        ganache2_local_docker: {
            chainId: 8545,
            url: "http://host.docker.internal:8545/",
            accounts: [private_key]
        },
        ganache2: {
            chainId: 8545,
            url: "http://localhost:8545",
            accounts: [private_key]
        },
        ropsten: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["ropsten"],
            url: "https://ropsten.infura.io/v3/74c8b06d2481408c86fe936c11657def"
        },
        rinkeby: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["rinkeby"],
            url: "https://rinkeby.infura.io/v3/" + infuraApiKey + ""
        },
        bscTestnet: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["bscTestnet"],
            url: "https://data-seed-prebsc-1-s1.binance.org:8545"
        },
        zkSync: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["zkSync"],
            url: "https://mainnet.era.zksync.io",
            ethNetwork: "mainnet",
            symbol: "ETH",
            verifyURL: 'https://explorer.era.zksync.dev/contract_verification',
            zksync: true
        },
        zkSyncTestnet: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["zkSyncTestnet"],
            url: "https://sepolia.era.zksync.dev",
            ethNetwork: "sepolia",
            symbol: "ETH",
            verifyURL: 'https://explorer.sepolia.era.zksync.dev/contract_verification',
            zksync: true
        },
        avalancheFujiTestnet: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: 43113,
            url: "https://api.avax-test.network/ext/bc/C/rpc"
        },
        polygonMumbai: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["mumbai"],
            url: "https://polygon-mumbai.g.alchemy.com/v2/BZ0E4emoGVd4i2_R6I_BcEbqAecpv7Gf"
        },
        base: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["base"],
            url: "https://mainnet.base.org"
        },
        arbitrumGoerli: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["arbitrumGoerli"],
            url: "https://goerli-rollup.arbitrum.io/rpc",
            symbol: "AGOR"
        },
        polygonZkEVM: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["polygonZkEVM"],
            url: "https://rpc.ankr.com/polygon_zkevm",
            symbol: "ETH"
        },
        linea: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["linea"],
            url: "https://rpc.linea.build",
            symbol: "ETH"
        },
        lineaTestnet: {
            saveDeployments: true,
            accounts: [private_key],
            chainId: chainIds["lineaTestnet"],
            url: "https://rpc.goerli.linea.build",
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
        dogechainTestnet: getChainConfig("dogechainTestnet"),
        mantleTestnet: getChainConfig("mantleTestnet"),
        scroll: getChainConfig("scroll"),
        scrollTestnet: getChainConfig("scrollTestnet")
    },
    paths: {
        artifacts: "./artifacts",
        cache: "./cache",
        sources: "./contracts",
        tests: "./test"
        // deploy: "./deploy",
        // deployments: "./deployments",
        // imports: "./imports",
    },
    solidity: {
        version: "0.8.18",
        settings: {
            evmVersion: "london",
            metadata: {
                // Not including the metadata hash
                // https://github.com/paulrberg/solidity-template/issues/31
                bytecodeHash: "none"
            },
            // You should disable the optimizer when debugging
            // https://hardhat.org/hardhat-network/#solidity-optimizer-support
            optimizer: {
                enabled: true,
                runs: 100000000
            }
        }
    },
    zksolc: {
        version: "1.3.19", // optional.
        settings: {
            // compilerPath: "zksolc", // optional. Ignored for compilerSource "docker". Can be used if compiler is located in a specific folder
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
            bsc: "5IJJ2ZZMTM5B47WAXG4TYBFKWNETKH6583",
            optimisticEthereum: "D922B3PHZXNRX6DJIMQEB4MMNBI7KPW7RC",
            polygon: "YBTWTE1HPM8G48435PW911BJWQ954BPP1F",
            avalanche: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
            arbitrumOne: "GQK7DZDU2D7ZY1Q4YY13TXD298PWGHF37S",
            polygonMumbai: "YBTWTE1HPM8G48435PW911BJWQ954BPP1F",
            ropsten: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
            avalancheFujiTestnet: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
            sepolia: "12585f3cbbec4e18acf81cdc798f58a4",
            goerli: "FF9TZXKT2JWZ68M2EJH1FGCX13IB7ZKPUZ",
            dogechainTestnet: "QAE2JD7XIBCYB6Z6GSKNJIHKZ8XGVYM8AI",
            mantleTestnet: "fa7e1f1c-058b-4070-93dc-0fa53c15c2c3",
            scroll: "C5ZKZYYUQU8E6B46ECYCC6SIITW57P64NC",
            linea: "RGH8ZC3AHACS7F38Q32BU5WBZUPK2QRTSM",
            base: "1WEYC7VTN2SMPXT7TRC2YYYN75Z8KJP6Q7",
            polygonZkEVM: "1H5P5D6C9D2QXZUKPGKKQD66DS6JBX4YDQ"
        },
        customChains: [
            {
                network: "dogechainTestnet",
                chainId: 568,
                urls: {
                    apiURL: "https://explorer-testnet.dogechain.dog/api",
                    browserURL: "https://explorer-testnet.dogechain.dog/"
                }
            },
            {
                network: "scrollTestnet",
                chainId: 534353,
                urls: {
                    apiURL: "https://blockscout.scroll.io/api",
                    browserURL: "https://blockscout.scroll.io/"
                }
            },
            {
                network: "scroll",
                chainId: 534352,
                urls: {
                    apiURL: "https://api.scrollscan.com/api",
                    browserURL: "https://api.scrollscan.com/"
                }
            },
            {
                network: "linea",
                chainId: 59144,
                urls: {
                    apiURL: "https://api.lineascan.build/api",
                    browserURL: "https://api.lineascan.build/"
                }
            },
            {
                network: "base",
                chainId: 8453,
                urls: {
                    apiURL: "https://api.basescan.org/api",
                    browserURL: "https://api.basescan.org/"
                }
            },
            {
                network: "mantleTestnet",
                chainId: 5001,
                urls: {
                    apiURL: "https://explorer.testnet.mantle.xyz/api",
                    browserURL: "https://explorer.testnet.mantle.xyz//"
                }
            },
            {
                network: "polygonZkEVM",
                chainId: 1101,
                urls: {
                    apiURL: "https://api-zkevm.polygonscan.com/api",
                    browserURL: "https://zkevm.polygonscan.com/"
                }
            }
        ]
    }
};

export default config;
