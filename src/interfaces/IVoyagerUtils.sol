// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

interface IVoyagerUtils {
    function isContractWhitelisted(
        address contractAddress
    ) external view returns (bool);

    function isBurnable(address tokenAddress) external view returns (bool);

    /// @notice Function to set reserve handler address
    /// @dev Can only be called by the RESOURCE_SETTER
    /// @param reserveAddress Address of reserve handler.
    function setReserve(address reserveAddress) external;

    /// @notice Function to whitelist a token for swaps
    /// @dev Can only be called by the RESOURCE_SETTER
    /// @param contractAddress Address of contract to be called when a deposit is made and a deposited is executed.
    function setResource(address contractAddress, bool isResource) external;

    /// @notice First verifies {contractAddress} is whitelisted, then sets {_burnList}[{contractAddress}]
    /// to true.
    /// @dev Can only be called by the bridge
    /// @param contractAddress Address of contract to be used when making or executing deposits.
    /// @param status Boolean flag to change burnable status.
    function setBurnable(address contractAddress, bool status) external;

    function setLiquidityPool(
        address contractAddress,
        address lpAddress
    ) external;

    /// @notice Sets liquidity pool owner for an existing LP.
    /// @dev Can only be set by the bridge
    /// @param oldOwner Address of the old owner of LP
    /// @param newOwner Address of the new owner for LP
    /// @param tokenAddress Address of ERC20 token
    /// @param lpAddress Address of LP.
    function setLiquidityPoolOwner(
        address oldOwner,
        address newOwner,
        address tokenAddress,
        address lpAddress
    ) external;
}
