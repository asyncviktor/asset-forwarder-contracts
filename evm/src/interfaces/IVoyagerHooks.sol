pragma solidity ^0.8.0;

import "../lib/operations.sol";

interface IVoyagerHooks {

    function handleSendOp ( sendOps calldata ops ) external;

    function handleRelayOp ( relayOps calldata ops ) external;

}
