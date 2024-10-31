# Route Token

This contract uses the `RouteToken` trait, which is a `PSP22` fungible token that implements `PSP22`, `AccessControl`, `PSP22Metadata`, `PSP22Mintable`, `PSP22Burnable`, and `Pausable`. The Minter is the only one authorized to create and destroy Route tokens. In this case, only the gateway will have the ability to create and destroy tokens. The deployer will never create or destroy tokens, and if the deployer grants permission to the gateway contract, they will relinquish ownership afterwards.

## Build

To create the gateway, execute the following command.

```sh
cargo contract build --release
```