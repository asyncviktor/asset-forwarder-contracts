// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

/// @title Interface for handler contracts that support deposits and deposit executions.
/// @author Router Protocol.
interface IVoyager {
    event FundsDeposited(
        uint256 partnerId,
        uint256 amount,
        bytes32 destChainIdBytes,
        uint256 destAmount,
        uint256 depositId,
        address srcToken,
        bytes recipient,
        address depositor
    );

    event USDCDeposited(
        uint256 partnerId,
        uint256 amount,
        bytes32 destChainIdBytes,
        uint256 depositId,
        uint256 usdcNonce,
        address srcToken,
        bytes recipient,
        address depositor
    );

    event FundsDepositedWithMessage(
        uint256 partnerId,
        uint256 amount,
        bytes32 destChainIdBytes,
        uint256 destAmount,
        uint256 depositId,
        address srcToken,
        bytes recipient,
        address depositor,
        bytes message
    );
    event FundsPaid(
        bytes32 messageHash,
        address forwarder,
        uint256 nonce,
        string forwarderRouterAddress
    );

    event DepositInfoUpdate(
        address srcToken,
        uint256 feeAmount,
        uint256 depositId,
        uint256 eventNonce,
        bool initiatewithdrawal,
        address depositor
    );

    event FundsPaidWithMessage(
        bytes32 messageHash,
        address forwarder,
        uint256 nonce,
        string forwarderRouterAddress,
        bool execFlag,
        bytes execData
    );

    struct DestDetails {
        uint32 domainId;
        uint256 fee;
        bool isSet;
    }

    struct RelayData {
        uint256 amount;
        bytes32 srcChainId;
        uint256 depositId;
        address destToken;
        address recipient;
        bytes depositor;
    }

    struct RelayDataMessage {
        uint256 amount;
        bytes32 srcChainId;
        uint256 depositId;
        address destToken;
        address recipient;
        bytes depositor;
        bytes message;
    }
}
/**
amount :
10000
originChainId :
80001
destChainIdBytes :
3132333231330000000000000000000000000000000000000000000000000000
relayerFeePct :
0
depositId :
0
srcToken :
0x75e6de800d6ecaab76f1a2c704347bbdcffd2ada
recipient :
777000622973412F5EDC6F8EAD3A06CD614F66B0
depositor :
0x777000622973412f5edc6f8ead3a06cd614f66b0
routerMiddleware :
0x777000622973412f5edc6f8ead3a06cd614f66b0

 */
