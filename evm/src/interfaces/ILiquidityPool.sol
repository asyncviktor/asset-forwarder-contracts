// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

/// @title Interface for handler contracts that support deposits and deposit executions.
/// @author Router Protocol.
interface ILiquidityPool {
    /// @notice Function to stake native tokens on the Voyager
    function stakeNative() external payable;

    /// @notice Staking should be done by using bridge contract.
    /// @param tokenAddress staking token for which liquidity needs to be added.
    /// @param amount Amount that needs to be staked.
    function stake(address tokenAddress, uint256 amount) external;

    /// @notice Staking should be done by using bridge contract.
    /// @param tokenAddress staking token of which liquidity needs to be removed.
    /// @param amount Amount that needs to be unstaked.
    /// @param isNative if the token being unstaked is native token for the chain
    function unstake(
        address tokenAddress,
        uint256 amount,
        bool isNative
    ) external;
}
