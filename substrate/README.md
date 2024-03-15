# Router Substrate Asset Forwarder Contracts

## Please use the following instruction to setup

### Build

```sh
sh build.sh
```

### Generate Types

```sh
yarn types
```

### Deploy Asset Forwarder

```sh
ts-node ./scripts/deploy.ts --args "aleph-testnet,router12fykm2xhg5ces2vmf4q2aem8c958exv3v0wmvrspa8zucrdwjedsjnnxzt,5EbbMgLUKNYNjLeoYpwBDMRmeXCQMuUQpbfykvPiLo3mzCa1" --net aleph-testnet
```

### Deploy Message Handler

```sh
ts-node ./scripts/deploy.ts --contract "message_handler" --args "5EbbMgLUKNYNjLeoYpwBDMRmeXCQMuUQpbfykvPiLo3mzCa1" --net aleph-testnet
```

### Deploy Token

```sh
ts-node ./scripts/deploy.ts --contract "token" --args "Route,Route,18" --net aleph-testnet
```

### Deploy LpToken

```sh
ts-node ./scripts/deploy.ts --contract "lp_token" --args "Route,Route,18" --net aleph-testnet
```

## Interact With AssetForwarder

### IDeposit

```sh
ts-node ./scripts/deposit.relay.ts --contract "5Ef6LavuSbs2KZwwR1oSP23a3EdruPLLwLak7XE8vnhsjcQc" --token "5CEusSo7LDnczZjWrf3kDAUWwfHFM8R4Rnq2S7EsvptLpfPu" --type "isend" --net aleph-testnet
```

### IDepositMessage

```sh
ts-node ./scripts/deposit.relay.ts --contract "5Ef6LavuSbs2KZwwR1oSP23a3EdruPLLwLak7XE8vnhsjcQc" --token "5CEusSo7LDnczZjWrf3kDAUWwfHFM8R4Rnq2S7EsvptLpfPu" --type "isend_with_message" --net aleph-testnet
```

### ISendDepositInfo

```sh
ts-node ./scripts/deposit.relay.ts --contract "5Ef6LavuSbs2KZwwR1oSP23a3EdruPLLwLak7XE8vnhsjcQc" --token "5CEusSo7LDnczZjWrf3kDAUWwfHFM8R4Rnq2S7EsvptLpfPu" --type "isend_info_update" --net aleph-testnet
```

### IRelay

```sh
ts-node ./scripts/deposit.relay.ts --contract "5Ef6LavuSbs2KZwwR1oSP23a3EdruPLLwLak7XE8vnhsjcQc" --token "5CEusSo7LDnczZjWrf3kDAUWwfHFM8R4Rnq2S7EsvptLpfPu" --type "irelay" --net aleph-testnet
```

### IRelayMessage

```sh
 ts-node ./scripts/deposit.relay.ts --contract "5Ef6LavuSbs2KZwwR1oSP23a3EdruPLLwLak7XE8vnhsjcQc" --token "5CEusSo7LDnczZjWrf3kDAUWwfHFM8R4Rnq2S7EsvptLpfPu" --message_handler "5EJQJFYJK6WxixZdRSMgYkxTqgEwdbpUNDc4uZXeGKzTuMWG" --type "irelay_with_message" --net aleph-testnet
```

Note: While interacting with dapp from other chain to aleph zero pass hex formated address instead of SS558 format

## To Get hex address from SS558

```ts
function ss558AccountIdToHexEncodedString(
  api: ApiPromise,
  accountId: string
): string {
  return (
    "0x" +
    Buffer.from(
      api.registry.createType("AccountId", accountId).toU8a()
    ).toString("hex")
  );
}
```

## To Get SS558 address from Hex

```ts
function ss558AccountIdFromHexEncodedString(
  api: ApiPromise,
  accountId: string
): string {
  return api.registry.createType("AccountId", accountId).toString();
}
```
