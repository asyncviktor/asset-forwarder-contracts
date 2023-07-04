// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

/// @title Interface for handler contracts that support deposits and deposit executions.
/// @author Router Protocol.
interface IDepositExecute {
    event FundsDeposited(
        uint256 amount,
        uint256 originChainId,
        bytes32 destChainIdBytes,
        int64 relayerFeePct,
        uint256 depositId,
        address srcToken,
        bytes recipient,
        address depositor
    );
    event FundsPaid(
        bytes32 messageHash,
        address forwarder,
        uint256 chainId,
        uint256 nonce,
        bytes routerAddress
    );

    struct RelayData {
        uint256 amount;
        bytes32 srcChainId;
        uint256 relayerFeePct;
        uint256 depositId;
        address destToken;
        bytes recipient;
        bytes depositor;
        bytes routerAddress;
    }
}
