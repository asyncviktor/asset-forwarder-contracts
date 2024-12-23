// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;


interface IOkxDex {
    function approveProxy() external view returns (address);
    function _APPROVE_PROXY() external view returns (address);
}
