// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

interface IUsdcDepositAndBurn {
    struct DestDetails {
        string chainId;
        uint32 usdcDomainId;
        address reserveHandlerAddress;
        address destCallerAddress;
    }

    function setDestDetails(DestDetails[] memory destDetails) external;

    function depositAndBurnUsdc(
        bytes32 destChainIdBytes,
        uint256 amount
    ) external;
}
