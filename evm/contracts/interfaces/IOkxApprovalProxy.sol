// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IOkxApprovalProxy {
    function tokenApprove() external view returns (address);
}