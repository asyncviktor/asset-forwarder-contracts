// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

interface IUsdcMinter {
    function mintUsdcToReserveHandler(
        bytes memory message,
        bytes calldata attestation
    ) external;
}
