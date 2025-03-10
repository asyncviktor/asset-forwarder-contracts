// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.18;

import "@openzeppelin/contracts/access/AccessControl.sol";
import "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import "@openzeppelin/contracts/utils/math/Math.sol";
import "@openzeppelin/contracts/security/ReentrancyGuard.sol";

import "./IDexSpan.sol";

contract DexSpanWithFee is AccessControl, ReentrancyGuard {
    using SafeERC20 for IERC20;
    using Math for uint256;

    bytes32 public constant RESOURCE_SETTER = keccak256("RESOURCE_SETTER");
    address public constant NATIVE_ADDRESS =
        0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE;

    IDexSpan public dexspan;

    error InvalidValue();
    error ZeroAddress();
    error NativeTransferFailed();

    constructor(address _dexSpan) {
        dexspan = IDexSpan(_dexSpan);
        _setupRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _setupRole(RESOURCE_SETTER, msg.sender);
    }

    function updateDexspan(address _dexSpan) public onlyRole(RESOURCE_SETTER) {
        dexspan = IDexSpan(_dexSpan);
    }

    function swapInSameChain(
        address[] memory tokens,
        uint256 amount,
        uint256 minReturn,
        uint256[] memory flags,
        bytes[] memory dataTx,
        address recipient,
        uint256 widgetID,
        address partnerAddress,
        uint256 partnerFee
    ) public payable nonReentrant {
        uint256 value = msg.value;
        if (partnerFee > 0) {
            if (address(tokens[0]) == NATIVE_ADDRESS) {
                if (value < partnerFee) revert InvalidValue();
                value -= partnerFee;
                safeTransferNative(partnerAddress, partnerFee);
            } else {
                IERC20(tokens[0]).safeTransferFrom(
                    msg.sender,
                    partnerAddress,
                    partnerFee
                );
                IERC20(tokens[0]).safeTransferFrom(
                    msg.sender,
                    address(dexspan),
                    amount - partnerFee
                );
            }
        }
        dexspan.swapInSameChain{value: value}(
            tokens,
            amount - partnerFee,
            minReturn,
            flags,
            dataTx,
            true,
            recipient,
            widgetID
        );
    }

    function safeTransferNative(address to, uint256 value) internal {
        if (to == address(0)) revert ZeroAddress();
        (bool success, ) = to.call{value: value}(new bytes(0));
        if (!success) revert NativeTransferFailed();
    }

    function rescue(
        address token,
        address recipient,
        uint256 amount
    ) external onlyRole(DEFAULT_ADMIN_ROLE) {
        if (token == NATIVE_ADDRESS) {
            if (amount == 0) amount = address(this).balance;
            safeTransferNative(recipient, amount);
        } else {
            if (amount == 0) amount = IERC20(token).balanceOf(address(this));
            IERC20(token).safeTransfer(recipient, amount);
        }
    }

    receive() external payable {}
}
