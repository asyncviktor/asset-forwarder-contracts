pragma solidity ^0.8.0;


struct sendOps{
    uint256 widgetId;
    bytes32 destChainIdBytes;
    bytes recipient;
    address srcToken;
    uint256 amount;
    uint256 destAmount;
    bytes[] hooks;
}

struct relayOps {
    uint256 amount;
    bytes32 srcChainId;
    uint256 depositId;
    address destToken;
    bytes recipient;
    bytes depositor;
    bytes routerAddress;
    string forwarderRouterAddress;
    bytes hooks;
}


library voyagerSendOps{
    function validateSendOps ( sendOps calldata ops ) internal pure returns  ( bool ) {
        return true;
    }

}

library voyagerRelayOps{

    function genRelayHash( relayOps calldata ops ) internal pure returns ( bytes32 ){
        bytes32 messageHash = keccak256(
            abi.encode(
                ops.amount,
                ops.srcChainId,
                ops.depositId,
                ops.destToken,
                ops.recipient,
                ops.depositor
            )
        );
        return messageHash;
    }
}