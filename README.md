# Asset Forwarder Contracts

Solidity contracts for forwarding ERC-20 and native assets between EVM chains. The repository contains `VoyagerDepositHandler`, a lightweight event-driven handler that accepts deposits on a source chain and lets a forwarder deliver the corresponding asset on a destination chain.

> **Status:** This repository is an early-stage implementation. It has no test suite or deployment scripts, and the contracts should not be used in production without a security review. In particular, `iRelay` and `rescue` currently have no role-based access restrictions.

## How it works

The forwarding flow has two on-chain steps connected by an off-chain relayer or forwarder:

1. A user calls `iSend` on the source chain. The handler takes custody of the requested ERC-20 tokens, or wraps the supplied native currency when the configured wrapped-native token is selected.
2. The handler emits `FundsDeposited`, containing the amount, source and destination chain identifiers, recipient, token, fee percentage, depositor, and deposit nonce.
3. An off-chain service observes the event and coordinates delivery on the destination chain.
4. A funded forwarder approves the destination handler and calls `iRelay`. The handler transfers the destination token to the recipient and emits `FundsPaid`.

When the destination token is the configured wrapped-native token, externally owned recipients receive unwrapped native currency. Contract recipients receive the wrapped token to avoid invoking an arbitrary payable fallback during delivery.

## Main contract

### `VoyagerDepositHandler`

The handler provides:

- ERC-20 and wrapped-native deposits through `iSend`
- destination-chain payouts through `iRelay`
- monotonically increasing deposit and payout nonces
- pausing controlled by accounts with the `PAUSER` role
- reentrancy protection on deposit, relay, and rescue operations
- a maximum transfer size of `1e36` token units
- validation that the absolute relayer fee percentage is below 50%, represented with 18-decimal fixed-point precision

The deployer receives `DEFAULT_ADMIN_ROLE`, `RESOURCE_SETTER`, and `PAUSER`. The constructor requires the wrapped-native token contract address for the deployment chain.

## Repository layout

```text
contracts/
├── VoyagerDepositHandler.sol   # Deposit and payout handler
├── ReentrancyGuard.sol         # Local reentrancy guard
└── interfaces/                 # WETH and integration interfaces
scripts/
├── compileAbiBin.js            # Extracts ABI and bytecode from Hardhat artifacts
└── createBinding.sh            # Generates Go bindings with abigen
hardhat.config.ts               # Compiler and network configuration
```

## Getting started

### Prerequisites

- Node.js and Yarn Classic
- an EVM private key for Hardhat network configuration
- an Infura API key
- Go Ethereum's `abigen` command only if generating Go bindings

### Install

```bash
yarn install
```

Create a `.env` file in the repository root:

```dotenv
PRIVATE_KEY=your_private_key_without_the_0x_prefix
INFURA_API_KEY=your_infura_api_key
```

The current Hardhat configuration requires both variables even when compiling or using the local Hardhat network. Use a development-only private key and never commit `.env`.

### Compile

```bash
yarn compile
```

The project uses Solidity `0.8.10`, targets the London EVM, enables the optimizer, and generates ethers-v5 TypeChain bindings in `typechain/`.

### Test and quality checks

```bash
yarn test
yarn lint
yarn coverage
```

There are currently no tests under `test/`, so `yarn test` only verifies that the Hardhat test command starts successfully. New contract behavior should be accompanied by unit and integration tests before deployment.

### Generate Go bindings

With `abigen` available on your `PATH`:

```bash
./scripts/createBinding.sh
```

Generated ABI, bytecode, and Go packages are written below `build/bindings/`.

## Supported network configuration

`hardhat.config.ts` includes configurations for local Router/Ganache environments and several public EVM networks, including Ethereum, Polygon, BNB Chain, Avalanche, Arbitrum, Optimism, Fantom, Harmony, Aurora, Cronos, Base, Goerli, and Sepolia.

Some configured networks are deprecated testnets or use legacy endpoints. Review the RPC URL, chain ID, account, and explorer settings before running any deployment or transaction command. This repository does not currently include a deployment task.

## Security considerations

- `rescue(address token)` transfers the handler's full balance of that token to its caller and is currently callable by any address.
- `iRelay` is permissionless; its caller supplies the payout tokens, but downstream systems must independently prevent replay or duplicate fulfillment.
- `FundsDeposited` is an event signal, not an on-chain cross-chain message or proof. The off-chain forwarding service is responsible for validation and delivery.
- The handler assumes standard ERC-20 behavior through OpenZeppelin's `SafeERC20`; fee-on-transfer and rebasing assets may not preserve the requested amount.
- Pausing affects `iSend` and `iRelay`, but does not restrict `rescue`.
- Always verify the wrapped-native token address for each target chain before deployment.

## License

Source files contain their applicable SPDX license identifiers. `VoyagerDepositHandler.sol` and the interfaces use MIT, while the local `ReentrancyGuard.sol` uses AGPL-3.0-only.
