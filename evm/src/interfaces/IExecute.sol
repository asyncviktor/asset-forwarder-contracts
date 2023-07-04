// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

/// @title Interface for handler contracts that support deposits and deposit executions.
/// @author Router Protocol.
interface IExecute {
    struct NonReserveExecuteSwapInfo {
        uint256 destStableTokenAmount;
        address destStableTokenAddress;
        uint256 destTokenAmount;
        address destTokenAddress;
        bool isDestNative;
        uint64 depositNonce;
        address[] path;
        address recipient;
        bytes[] dataTx;
        uint256[] flags;
    }

    struct ReserveExecuteSwapInfo {
        uint256 destTokenAmount;
        address destTokenAddress;
        bool isDestNative;
        uint64 depositNonce;
        address recipient;
    }

    struct LPExecuteSwapInfo {
        uint256 destTokenAmount;
        address destTokenAddress;
        uint64 depositNonce;
        address destStableTokenAddress;
        address recipient;
    }

    struct ArbitraryInstruction {
        address senderAddress;
        address destContractAddress;
        bytes data;
    }

    struct UsdcStruct {
        bool isUsdcDeposit;
        bytes message;
        bytes attestation;
    }

    struct ValsetArgs {
        // the validators in this set, represented by an Ethereum address
        address[] validators;
        // the powers of the given validators in the same order as above
        uint64[] powers;
        // the nonce of this validator set
        uint256 valsetNonce;
    }

    // This represents a validator signature
    struct Signature {
        uint8 v;
        bytes32 r;
        bytes32 s;
    }
}
