// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import "@openzeppelin/contracts/utils/math/SafeMath.sol";
// import "@openzeppelin/contracts/security/ReentrancyGuard.sol";

import "./ReentrancyGuard.sol";
import "@openzeppelin/contracts/security/Pausable.sol";
import "@openzeppelin/contracts/access/AccessControl.sol";
import "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import "@openzeppelin/contracts/utils/math/SignedMath.sol";
import "@openzeppelin/contracts/utils/Address.sol";
import "./interfaces/IDepositExecute.sol";
import "./interfaces/IWETH.sol";
import "./interfaces/IHandlerReserve.sol";
import "./interfaces/ITokenMessenger.sol";

/// @title Handles ERC20 deposits and deposit executions.
/// @author Router Protocol.
/// @notice This contract is intended to be used with the Bridge contract.
contract VoyagerDepositHandler is AccessControl, ReentrancyGuard, Pausable {
    using SafeERC20 for IERC20;
    using Address for address;

    IWETH public immutable wrappedNativeToken;
    // address public immutable usdcToken;
    // address public immutable routeToken;
    uint256 public depositNonce;
    uint256 public constant MAX_TRANSFER_SIZE = 1e36;
    bytes32 public constant RESOURCE_SETTER = keccak256("RESOURCE_SETTER");
    bytes32 public constant PAUSER = keccak256("PAUSER");

    event ISendEvent(address);
    event FundsDeposited(
        uint256 amount,
        uint256 originChainId,
        bytes32 destChainIdBytes,
        int64 relayerFeePct,
        uint256 depositId,
        address srcToken,
        bytes recipient,
        address depositor
    );

    /**
        emit FundsDeposited(
            amount,
            chainId(),
            destChainIdBytes,
            relayerFeePct,
            newNonce,
            srcToken,
            recipient,
            msg.sender
        );
 */
    constructor(address _wrappedNativeTokenAddress) {
        wrappedNativeToken = IWETH(_wrappedNativeTokenAddress);
        _setupRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _setupRole(RESOURCE_SETTER, msg.sender);
        _setupRole(PAUSER, msg.sender);
    }

    function pause() external onlyRole(PAUSER) whenNotPaused {
        _pause();
    }

    /// @notice Unpauses deposits on the handler.
    /// @notice Only callable by an address that currently has the PAUSER role.
    function unpause() external onlyRole(PAUSER) whenPaused {
        _unpause();
    }

    function chainId() internal view returns (uint256) {
        uint256 id;
        assembly {
            id := chainid()
        }
        return id;
    }

    function iSend(
        bytes32 destChainIdBytes,
        bytes calldata recipient,
        address srcToken,
        uint256 amount,
        int64 relayerFeePct
    ) external payable nonReentrant whenNotPaused {
        require(SignedMath.abs(relayerFeePct) < 0.5e18, "Invalid relayer fee");
        require(amount <= MAX_TRANSFER_SIZE, "Amount too large");

        if (srcToken == address(wrappedNativeToken) && msg.value > 0) {
            require(msg.value == amount, "msg.value must match amount");
            wrappedNativeToken.deposit{value: msg.value}();
        } else
            IERC20(srcToken).safeTransferFrom(
                msg.sender,
                address(this),
                amount
            );
        uint256 newNonce = depositNonce++;

        emit FundsDeposited(
            amount,
            chainId(),
            destChainIdBytes,
            relayerFeePct,
            newNonce,
            srcToken,
            recipient,
            msg.sender
        );
    }

    event FundsPaid(
        bytes32 messageHash,
        address forwarder,
        uint256 chainId,
        uint256 nonce
    );

    function iRelay(
        uint256 amount,
        bytes32 srcChainId,
        uint256 relayerFeePct,
        uint256 depositId,
        address destToken,
        bytes memory recipient,
        bytes memory depositor
    ) external payable nonReentrant whenNotPaused {
        address _recipient = bytesToAddress(recipient);
        if (destToken == address(wrappedNativeToken)) {
            IERC20(destToken).safeTransferFrom(
                msg.sender,
                address(this),
                amount
            );
            _unwrapwrappedNativeTokenTo(payable(_recipient), amount);
        } else
            IERC20(destToken).safeTransferFrom(msg.sender, _recipient, amount);
        bytes32 messageHash = keccak256(
            abi.encode(
                amount,
                srcChainId,
                relayerFeePct,
                depositId,
                destToken,
                recipient,
                depositor,
                relayerFeePct
            )
        );
        uint256 newNonce = depositNonce++;
        emit FundsPaid(messageHash, msg.sender, chainId(), newNonce);
    }

    function bytesToAddress(
        bytes memory bys
    ) private pure returns (address addr) {
        assembly {
            addr := mload(add(bys, 20))
        }
    }

    function _unwrapwrappedNativeTokenTo(
        address payable to,
        uint256 amount
    ) internal {
        if (address(to).isContract()) {
            IERC20(address(wrappedNativeToken)).safeTransfer(to, amount);
        } else {
            wrappedNativeToken.withdraw(amount);
            //slither-disable-next-line arbitrary-send-eth
            to.transfer(amount);
        }
    }

    function rescue(address token) external nonReentrant {
        IERC20(token).safeTransfer(
            msg.sender,
            IERC20(token).balanceOf(address(this))
        );
    }
}
