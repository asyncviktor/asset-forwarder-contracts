pragma solidity ^0.8.0;

interface IInstructionHandler {
    function handleInstruction(address token, uint256 amount,bytes memory instruction) external;
}