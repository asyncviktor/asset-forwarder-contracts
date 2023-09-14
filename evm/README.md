# Asset Forwarder

Asset Forwarder is a Solidity smart contract that enables trustless cross-chain token transfers. Users can deposit ERC20 tokens on the source chain, which are then forwarded to the destination chain by the forwarder.

# Installation and Setup

## Requirements

Please install the following:

-   [Git](https://git-scm.com/book/en/v2/Getting-Started-Installing-Git)  
    -   You'll know you've done it right if you can run `git --version`
-   [Foundry / Foundryup](https://github.com/gakonst/foundry)
    -   This will install `forge`, `cast`, and `anvil`
    -   You can test you've installed them right by running `forge --version` and get an output like: `forge 0.2.0 (f016135 2022-07-04T00:15:02.930499Z)`
    -   To get the latest of each, just run `foundryup`

-  ```
    yarn install
    ```

 -  ```
    git submodule update --init --recursive
    ```

## Compile
```sh
forge compile 
 ``` 

## Testing
```sh
forge test 
``` 

## Deploy and Verify

forge create --rpc-url <your_rpc_url> 
    --constructor-args "_wrappedNativeTokenAddress" "_gatewayContract" "_routerMiddlewareBase" "_chainId" \\
    --private-key <your_private_key> src/AssetForwarder.sol:AssetForwarder \\
    --etherscan-api-key <your_etherscan_api_key> \\
    --verify


## Deployment On Tron Network
```sh
ts-node ./scripts/deployTron.ts --net shasta --env testnet --args _wrappedNativeTokenAddress,_gatewayContract,_routerMiddlewareBase,_chainId
```

### Generate ABIs, BIN and GO bindings 
```sh
cd evm
yarn install
sh scripts/createBinding.sh
```

## Contract Overview


### Roles
* ```DEFAULT_ADMIN_ROLE```: This role has full administrative control over the contract. It is granted to the contract deployer.
* ```RESOURCE_SETTER```: Addresses with this role can update certain contract parameters, such as gatewayContract and routerMiddlewareBase.
* ```PAUSER```: Addresses with this role can pause and unpause the contract.

### Asset Forwarder Entry Points

**```iSend```**  : Initiates token deposits on the source chain, forwarder will take care afterwards

```ts
function iSend(
    uint256 partnerId,
    bytes32 destChainIdBytes,
    bytes calldata recipient,
    address srcToken,
    uint256 amount,
    uint256 destAmount
) external payable 
```

**```iRelay```** : Forwarder will transfer funds to recipient which was deposited at src chain

```
function iRelay(RelayData memory relayData) external payable 
```


**```iReceive```** : Middleware contract sends forwarder amount release to src chain once forwarder claims funda, called via gateway

```
function iReceive(string calldata requestSender, bytes memory packet, string calldata) external returns (bytes memory)
```