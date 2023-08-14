// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

import "../lib/operations.sol";

/// @title Interface for handler contracts that support deposits and deposit executions.
/// @author Router Protocol.
interface IVoyager {

    event FundsDeposited(
        sendOps ops
    );
    event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress);

    error MessageAlreadyExecuted();
    error InvalidGateway();
    error InvalidRequestSender();
    error InvalidRefundData();
    error InvalidAmount();
    error AmountTooLarge();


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
