// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "../dexspan/interface/IDexSpan.sol";

/// @title Interface for handler contracts that support deposits and deposit executions.
/// @author Router Protocol.
interface IExternalBridge {
    error InvalidFee();
    error CCTPNotSupported();
    error WrongReturnToken();
    error UnequalLength();
    error InvalidUpdateType();
    error InvalidAmount();

    event iUSDCDeposited(
        uint8 txType,
        uint256 partnerId,
        uint256 amount,
        bytes32 destChainIdBytes,
        uint256 usdcNonce,
        address srcToken,
        bytes32 recipient,
        address depositor,
        bytes data
    );

    struct DestDetails {
        uint32 domainId;
        uint256 baseFee;
        uint256 ataCreationFee;
        bool isSet;
    }

    function iDepositUSDC(
        uint8 txType, // 0: not to solana, 1: to solana but ata exist 2: to solana but ata not exist
        uint256 partnerId,
        bytes32 destChainIdBytes,
        uint256 amount,
        bytes32 recipient,
        bytes memory data
    ) external payable;

    function swapAndIDepositUSDC(
        uint8 txType,
        uint256 partnerId,
        bytes32 destChainIdBytes,
        uint256 amount,
        bytes32 recipient,
        bytes memory data,
        IDexSpan.SwapPayload memory swapPayload
    ) external payable;
}
