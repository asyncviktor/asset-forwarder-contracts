// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

/// @title Interface for handler contracts that support deposits and deposit executions.
/// @author Router Protocol.
interface IVoyager {
    event FundsDeposited(
        uint256 amount,
        uint256 originChainId,
        bytes32 destChainIdBytes,
        int64 relayerFeePct,
        uint256 depositId,
        address srcToken,
        bytes recipient,
        address depositor,
        address routerMiddleware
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
}
