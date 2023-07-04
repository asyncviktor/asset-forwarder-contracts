// SPDX-License-Identifier: MIT
pragma solidity ^0.8.4;

interface IMessageTransmitter {
    function receiveMessage(
        bytes memory _message,
        bytes calldata _attestation
    ) external returns (bool);
}
