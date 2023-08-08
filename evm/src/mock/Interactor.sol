// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract Interactor {
    function handleVoyagerMessage(
        address tokenSent,
        uint256 amount,
        address relayer,
        bytes memory message
    ) public {
        (address stakingContract, bytes memory data) = abi.decode(
            message,
            (address, bytes)
        );

        bytes memory payload = abi.encodeWithSelector(
            0x2d1e0c02,
            data
        );
        (bool success, bytes memory returnData) = address(stakingContract).call(payload);
    }
}
