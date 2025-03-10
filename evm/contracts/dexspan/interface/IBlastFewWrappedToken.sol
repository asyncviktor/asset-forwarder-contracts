// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IBlastFewWrappedToken {
     // Function to unwrap a specific amount to a specified address
    function unwrapTo(uint256 amount, address to) external returns (uint256);

    // Function to unwrap a specific amount to the caller's address
    function unwrap(uint256 amount) external returns (uint256);

}