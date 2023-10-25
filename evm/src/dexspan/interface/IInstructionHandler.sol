// SPDX-License-Identifier: MIT
pragma solidity 0.8.18;

interface IInstructionHandler {
    function handleInstruction(
        address token,
        uint256 amount,
        bytes memory instruction
    ) external;
}
