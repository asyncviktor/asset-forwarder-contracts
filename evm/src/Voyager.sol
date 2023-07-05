// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

// import "openzeppelin-contracts/contracts/utils/math/SafeMath.sol";
import "openzeppelin-contracts/contracts/security/Pausable.sol";
import "openzeppelin-contracts/contracts/access/AccessControl.sol";
import "openzeppelin-contracts/contracts/token/ERC20/utils/SafeERC20.sol";
// import "openzeppelin-contracts/contracts/utils/math/SignedMath.sol";
import "openzeppelin-contracts/contracts/utils/Address.sol";
import "./ReentrancyGuard.sol";
import "./interfaces/IVoyager.sol";
import "./interfaces/IWETH.sol";

/// @title Handles ERC20 deposits and deposit executions.
/// @author Router Protocol.
/// @notice This contract is intended to be used with the Bridge contract.
contract Voyager is AccessControl, ReentrancyGuard, Pausable, IVoyager {
    using SafeERC20 for IERC20;
    using Address for address;

    string public chainId;
    IWETH public immutable wrappedNativeToken;
    bytes32 public routerMiddlewareBase;
    address public gatewayContract;
    uint256 public depositNonce;
    uint256 public constant MAX_TRANSFER_SIZE = 1e36;
    bytes32 public constant RESOURCE_SETTER = keccak256("RESOURCE_SETTER");
    bytes32 public constant PAUSER = keccak256("PAUSER");
    mapping(bytes32 => bool) public executeRecord;
    uint256 public depositFee;
    uint256 public relayFee;

    error MessageAlreadyExecuted();
    error InvalidGateway();
    error InvalidRequestSender();
    error InvalidRefundData();
    // error InvalidRelayerFee();
    error InvalidAmount();
    error AmountTooLarge();
    error InsufficientDepositFee();
    error InsufficientRelayFee();

    constructor(
        address _wrappedNativeTokenAddress,
        address _gatewayContract,
        bytes memory _routerMiddlewareBase,
        string memory _chainId,
        uint256 _depositFee,
        uint256 _relayFee
    ) {
        chainId = _chainId;
        wrappedNativeToken = IWETH(_wrappedNativeTokenAddress);
        gatewayContract = _gatewayContract;
        routerMiddlewareBase = keccak256(_routerMiddlewareBase);
        depositFee = _depositFee;
        relayFee = _relayFee;

        _setupRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _setupRole(RESOURCE_SETTER, msg.sender);
        _setupRole(PAUSER, msg.sender);
    }

    function update(
        address value,
        uint index,
        bytes calldata value2
    ) public onlyRole(RESOURCE_SETTER) {
        if (index == 1) gatewayContract = value;
        else if (index == 2) routerMiddlewareBase = keccak256(value2);
    }

    function updateFee(
        uint index,
        uint256 fee
    ) public onlyRole(RESOURCE_SETTER) {
        if (index == 1) depositFee = fee;
        else if (index == 2) relayFee = fee;
    }

    function updateChainId(
        string memory _newChainId
    ) public onlyRole(RESOURCE_SETTER) {
        chainId = _newChainId;
    }

    function pause() external onlyRole(PAUSER) whenNotPaused {
        _pause();
    }

    /// @notice Unpauses deposits on the handler.
    /// @notice Only callable by an address that currently has the PAUSER role.
    function unpause() external onlyRole(PAUSER) whenPaused {
        _unpause();
    }

    function getChainId() internal view returns (uint256) {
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
        uint256 _depositFee = depositFee;
        // if (SignedMath.abs(relayerFeePct) > 0.5e18) revert InvalidRelayerFee();
        if (amount > MAX_TRANSFER_SIZE) revert AmountTooLarge();

        if (
            srcToken == address(wrappedNativeToken) && msg.value > _depositFee
        ) {
            if (msg.value != amount + _depositFee) revert InvalidAmount();
            wrappedNativeToken.deposit{value: msg.value}();
        } else {
            if (msg.value != _depositFee) revert InsufficientDepositFee();

            IERC20(srcToken).safeTransferFrom(
                msg.sender,
                address(this),
                amount
            );
        }

        uint256 newNonce = ++depositNonce;

        emit FundsDeposited(
            amount,
            destChainIdBytes,
            relayerFeePct,
            newNonce,
            srcToken,
            recipient,
            msg.sender
        );
    }

    function iRelay(
        RelayData memory relayData
    ) external payable nonReentrant whenNotPaused {
        uint256 _relayFee = relayFee;

        // Check is message is already executed
        bytes32 messageHash = keccak256(
            abi.encode(
                relayData.amount,
                relayData.srcChainId,
                relayData.depositId,
                relayData.destToken,
                relayData.recipient,
                relayData.depositor,
                relayData.relayerFeePct
            )
        );
        if (executeRecord[messageHash]) revert MessageAlreadyExecuted();
        executeRecord[messageHash] = true;

        address _recipient = bytesToAddress(relayData.recipient);

        if (relayData.destToken == address(wrappedNativeToken)) {
            if (relayData.amount + _relayFee != msg.value)
                revert InvalidAmount();

            IERC20(relayData.destToken).safeTransferFrom(
                msg.sender,
                address(this),
                relayData.amount
            );
            _unwrapwrappedNativeTokenTo(payable(_recipient), relayData.amount);
        } else {
            if (msg.value != _relayFee) revert InsufficientRelayFee();

            IERC20(relayData.destToken).safeTransferFrom(
                msg.sender,
                _recipient,
                relayData.amount
            );
        }

        uint256 newNonce = ++depositNonce;
        emit FundsPaid(messageHash, msg.sender, newNonce);
    }

    function iReceive(
        string calldata requestSender,
        bytes memory packet,
        string calldata
    ) external returns (bytes memory) {
        if (msg.sender != address(gatewayContract)) revert InvalidGateway();
        if (routerMiddlewareBase != keccak256(bytes(requestSender)))
            revert InvalidRequestSender();

        uint256 txType = abi.decode(packet, (uint256));

        if (txType == 1) {
            (
                ,
                bytes memory _recipient,
                address[] memory tokens,
                uint256[] memory amounts
            ) = abi.decode(packet, (uint256, bytes, address[], uint256[]));

            address recipient = bytesToAddress(_recipient);
            uint256 count = tokens.length;

            if (count != amounts.length) revert InvalidRefundData();

            for (uint256 i = 0; i < tokens.length; i++) {
                IERC20(tokens[i]).safeTransfer(recipient, amounts[i]);
            }
            return "";
        } else if (txType == 2) {
            (, bytes memory _recipient, address token, uint256 amount) = abi
                .decode(packet, (uint256, bytes, address, uint256));

            address recipient = bytesToAddress(_recipient);
            IERC20(token).safeTransfer(recipient, amount);

            return "";
        }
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

    // TODO: do we need this? We should not have it like this as this will
    // not be decentralized. We should have withdraw fees instead.
    function rescue(
        address token
    ) external onlyRole(DEFAULT_ADMIN_ROLE) nonReentrant {
        IERC20(token).safeTransfer(
            msg.sender,
            IERC20(token).balanceOf(address(this))
        );
    }
}
