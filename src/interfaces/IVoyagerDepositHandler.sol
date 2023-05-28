// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

interface IVoyagerDepositHandler {
    function transferRouteToken(
        bytes32 destChainIdBytes,
        uint256 routeAmount,
        bytes memory recipient,
        uint256 widgetId
    ) external payable;

    function transferNativeToken(
        bytes32 destChainIdBytes,
        uint256 srcTokenAmount,
        bytes memory recipient,
        uint256 widgetId
    ) external payable;

    function transferReserveToken(
        bytes32 destChainIdBytes,
        address srcTokenAddress,
        uint256 srcTokenAmount,
        bytes memory recipient,
        uint256 widgetId
    ) external payable;

    function depositReserveToken(
        bool isSourceNative,
        bytes memory swapData,
        bytes memory executeData
    ) external payable;

    function depositReseveTokenAndExecute(
        bool isSourceNative,
        bytes memory swapData,
        bytes memory executeData,
        bytes memory arbitraryData
    ) external payable;

    function depositLPToken(
        bytes memory swapData,
        bytes memory executeData
    ) external payable;

    function depositLPTokenAndExecute(
        bytes memory swapData,
        bytes memory executeData,
        bytes memory arbitraryData
    ) external payable;

    function depositNonReserveToken(
        bool isSourceNative,
        bytes memory swapData,
        bytes memory executeData
    ) external payable;

    function depositNonReserveTokenAndExecute(
        bool isSourceNative,
        bytes memory swapData,
        bytes memory executeData,
        bytes memory arbitraryData
    ) external payable;
}
