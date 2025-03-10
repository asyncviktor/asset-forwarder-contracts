// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.0;

import "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import "@routerprotocol/evm-gateway-contracts/contracts/IGateway.sol";
import "@openzeppelin/contracts/access/AccessControl.sol";

contract RouteTransferWrapper is AccessControl {
    using SafeERC20 for IERC20;

    IERC20 public immutable ROUTE_TOKEN;
    IGateway public gatewayContract;
    address public assetvault;
    mapping(string => bytes) public requestPackets;
    mapping(string => uint256) public fees;

    constructor(
        address routeToken,
        address _gatewayContract,
        address _assetvault,
        string memory feePayerAddress
    ) {
        ROUTE_TOKEN = IERC20(routeToken);
        gatewayContract = IGateway(_gatewayContract);
        gatewayContract.setDappMetadata(feePayerAddress);
        assetvault = _assetvault;
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    function update(
        uint8 index,
        address _assetvault,
        string memory _string,
        string memory chainId,
        uint256 feeAmount
    ) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (index == 0) {
            assetvault = _assetvault;
        } else if (index == 1) {
            bytes memory empty = "";
            bytes memory requestPacket = abi.encode(_string, empty);
            requestPackets[chainId] = requestPacket;
            fees[chainId] = feeAmount;
        }
    }

    function deposit(
        uint256 _amount,
        string memory destChainId,
        string calldata routeRecipient,
        bytes memory requestMetadata
    ) external payable {
        ROUTE_TOKEN.safeTransferFrom(msg.sender, address(this), _amount);

        uint256 fee = fees[destChainId];
        assert(_amount > fee);
        _amount -= fee;
        ROUTE_TOKEN.safeIncreaseAllowance(assetvault, _amount);
        bytes memory requestPacket = requestPackets[destChainId];
        assert(requestPacket.length != 0);
        gatewayContract.iSend{value: msg.value}(
            1,
            _amount,
            routeRecipient,
            destChainId,
            requestMetadata,
            requestPacket
        );
        // emit DepositCalled(msg.sender, _amount, destChainId, requestMetadata, routeRecipient);
    }

    function withdrawFee(
        address tokenAddress,
        address payable recipient,
        uint256 gasLimit,
        uint256 amount
    ) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (
            tokenAddress != address(0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE)
        ) {
            (bool success, ) = tokenAddress.call{gas: gasLimit}(
                abi.encodeWithSignature(
                    "transfer(address,uint256)",
                    recipient,
                    amount
                )
            );
            require(success, "Failed to send Tokens!");
        } else {
            (bool success, ) = recipient.call{gas: gasLimit, value: amount}("");
            require(success, "Failed to send Eth!");
        }
    }

    function setDappMetadata(string memory feePayer) external payable {
        gatewayContract.setDappMetadata{value: msg.value}(feePayer);
    }

    function getRequestMetadata(
        uint64 destGasLimit,
        uint64 destGasPrice,
        uint64 ackGasLimit,
        uint64 ackGasPrice,
        uint128 relayerFees,
        uint8 ackType,
        bool isReadCall,
        string memory asmAddress
    ) public pure returns (bytes memory) {
        return
            abi.encodePacked(
                destGasLimit,
                destGasPrice,
                ackGasLimit,
                ackGasPrice,
                relayerFees,
                ackType,
                isReadCall,
                asmAddress
            );
    }
}
