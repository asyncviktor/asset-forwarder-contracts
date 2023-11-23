# Near Asset Forwarder

Near Asset Forwarder is a Solidity smart contract that enables trustless cross-chain token transfers from near to other supported chains. Users can deposit ft tokens on the near chain, which are then forwarded to the destination chain by the forwarder.

# Installation and Setup

## Requirements

Please install the following:

- ```sh
    $ curl --proto '=https' --tlsv1.2 https://sh.rustup.rs -sSf | sh
  ```

  Note: Required Cargo Verions: 1.69.0

- ```sh
   yarn install
  ```

## Build Contract

```sh
sh build.sh
```

## Test

#### ╰─ unit test

```sh
yarn test:unit-test
```

#### ╰─ integration test: will test irelay, isend and ireceive

```sh
yarn test:integration-test
```

#### ╰─ integration test: will test only irelay

```sh
yarn test:integration-test:irelay
```

#### ╰─ integration test: will test only isend

```sh
yarn test:integration-test:isend
```

#### ╰─ integration test: will test only ireceive

```sh
yarn test:integration-test:ireceive
```

## Deploy Asset Forwarder:

╰─ ts-node ./scripts/deploy.ts --args "chain_id,middleware_contract,gateway_address" --net

```sh
e.g: ╰─ ts-node ./scripts/deploy.ts --args "testnet,router14hj2tavq8fpesdwxxcu44rty3hh90vhujrvcmstl4zr3txmfvw9s00ztvk,near.gateway.testnet"
```

## Deploy Token:

╰─ ts-node ./scripts/deploy.ts --contract "token" --args "name,symbol,decimal" --net

```sh
e.g: ╰─ ts-node ./scripts/deploy.ts --contract "token" --args "Route,Route,18"
```

## Deploy Message Handler:

╰─ ts-node ./scripts/deploy.ts --contract "message_handler" --args "forwarder_address" --net

```sh
e.g: ╰─ ts-node ./scripts/deploy.ts --contract "message_handler" --args "asset_forwarder1694710665700.powxconsensus.testnet"
```

## Migrate Contract:

╰─ ts-node ./scripts/deploy.ts --contract "contract_name" --address "forwarder_address" --net "testnet or mainnet"

```sh
e.g: ╰─ ts-node ./scripts/migrate.ts --contract "asset_forwarder" --address "asset_forwarder_1700636588749.powxconsensus.testnet"
```

Note:
To deploy or migrate, make sure to specify the NEAR_NETWORK in the .env file as testnet or mainnet, or pass it as `--net` in the CLI.

## Contract Overview

### Roles

- `DEFAULT_ADMIN_ROLE`: This role has full administrative control over the contract. It is granted to the contract deployer.
- `RESOURCE_SETTER`: Addresses with this role can update certain contract parameters, such as gatewayContract and routerMiddlewareBase.
- `PAUSER`: Addresses with this role can pause and unpause the contract.

### Asset Forwarder Entry Points

**`ft_on_transfer`** : For all kind interaction related isend and irelay will done through this

**`For ISend and IRelay`** :

- for non-native token call ft_transfer_call on token contract with args, it will then call ft_on_tansfer for asset forwarder gateway
- for native token directly call ft_on_tansfer on asset forwarder gateway contract with relevant args

E.g: Try Below scripts to interact with forwarder contract:

```sh
ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --type "isend"

ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --type "isend_with_message"

 ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --type "irelay"

 ts-node ./scripts/deposit.relay.ts --contract "asset_forwarder1694710665700.powxconsensus.testnet" --token "token1694100861107.powxconsensus.testnet" --message_handler "message_handler1694711499833.powxconsensus.testnet" --type "irelay_with_messsage"
```
