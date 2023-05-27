// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

/// @title Interface for handler contracts that support deposits and deposit executions.
/// @author Router Protocol.
interface IDepositExecute {
    struct NonReserveSwapInfo {
        uint256 srcTokenAmount;
        uint256 srcStableTokenAmount;
        bytes32 destChainIdBytes;
        address depositor;
        address srcTokenAddress;
        address srcStableTokenAddress;
        bytes[] dataTx;
        address[] path;
        uint256[] flags;
    }

    struct ReserveOrLPSwapInfo {
        uint256 srcStableTokenAmount;
        address srcStableTokenAddress;
        address depositor;
        address srcTokenAddress;
        bytes32 destChainIdBytes;
    }

    struct ExecuteSwapInfo {
        uint256 destStableTokenAmount;
        bytes destStableTokenAddress;
        uint64 depositNonce;
        bool isDestNative;
        bytes destTokenAddress;
        bytes recipient;
        bytes[] dataTx;
        bytes[] path;
        uint256[] flags;
        uint256 destTokenAmount;
        uint256 widgetID;
    }

    struct DepositData {
        address sender;
        address srcStableTokenAddress;
        uint256 srcStableTokenAmount;
    }

    struct NativeTransferParams {
        uint256 routeAmount;
        bytes routeRecipient;
    }

    struct ArbitraryInstruction {
        bytes destContractAddress;
        bytes data;
        uint256 gasLimit;
        uint256 gasPrice;
    }

    // dest details for usdc deposits
    struct DestDetails {
        string chainId;
        uint32 usdcDomainId;
        address reserveHandlerAddress;
        address destCallerAddress;
    }
}
