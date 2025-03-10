// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IBlastFewWrapper {

    // Getter function for the `getWrappedToken` mapping
    function getWrappedToken(address user) external view returns (address);
}