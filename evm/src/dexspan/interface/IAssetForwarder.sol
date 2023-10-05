// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

interface IAssetForwarder {
    function iDepositMessage(
        uint256 partnerId,
        bytes32 destChainIdBytes,
        bytes calldata recipient,
        address srcToken,
        uint256 amount,
        uint256 destAmount,
        bytes memory message
    ) external payable;

     function iDeposit(
        uint256 partnerId,
        bytes32 destChainIdBytes,
        bytes calldata recipient,
        address srcToken,
        uint256 amount,
        uint256 destAmount
    ) external payable;

}
