// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

// import "openzeppelin-contracts/contracts/utils/math/SafeMath.sol";
import "openzeppelin-contracts/contracts/security/Pausable.sol";
import "openzeppelin-contracts/contracts/access/AccessControl.sol";
import "openzeppelin-contracts/contracts/token/ERC20/utils/SafeERC20.sol";
// import "openzeppelin-contracts/contracts/utils/math/SignedMath.sol";
import "./ReentrancyGuard.sol";
import "./interfaces/IVoyager.sol";
import "./interfaces/IVoyagerHooks.sol";
import "./interfaces/IWETH.sol";
import "./lib/operations.sol";

/// @title Handles ERC20 deposits and deposit executions.
/// @author Router Protocol.
/// @notice This contract is intended to be used with the Bridge contract.
contract Voyager is AccessControl, ReentrancyGuard, Pausable, IVoyager {
    using SafeERC20 for IERC20;
    using voyagerRelayOps for relayOps;
    using voyagerSendOps for sendOps;

    string public chainId;
    IWETH public immutable wrappedNativeToken;
    bytes32 public routerMiddlewareBase;
    address public gatewayContract;
    uint256 public depositNonce;
    uint256 public constant MAX_TRANSFER_SIZE = 1e36;
    bytes32 public constant RESOURCE_SETTER = keccak256("RESOURCE_SETTER");
    bytes32 public constant PAUSER = keccak256("PAUSER");
    mapping(bytes32 => bool) public executeRecord;


    constructor(
        address _wrappedNativeTokenAddress,
        address _gatewayContract,
        bytes memory _routerMiddlewareBase,
        string memory _chainId
    ) {
        chainId = _chainId;
        wrappedNativeToken = IWETH(_wrappedNativeTokenAddress);
        gatewayContract = _gatewayContract;
        routerMiddlewareBase = keccak256(_routerMiddlewareBase);

        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _grantRole(RESOURCE_SETTER, msg.sender);
        _grantRole(PAUSER, msg.sender);
    }

    function update(
        address value,
        uint index,
        bytes calldata value2
    ) public onlyRole(RESOURCE_SETTER) {
        if (index == 1) gatewayContract = value;
        else if (index == 2) routerMiddlewareBase = keccak256(value2);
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

    function getChainId() internal view returns (uint256 id) {
        assembly {
            id := chainid()
        }
    }

    function iSend(
        sendOps calldata ops
    ) external payable nonReentrant whenNotPaused {
        if (ops.amount > MAX_TRANSFER_SIZE || ops.destAmount > ops.amount)
            revert AmountTooLarge();

        if (ops.srcToken == address(wrappedNativeToken)) {
            wrappedNativeToken.deposit{value: msg.value}(); // only amount should be deposited
        } else {
            IERC20(ops.srcToken).safeTransferFrom(
                msg.sender,
                address(this),
                    ops.amount
            );
        }

        if ((ops.hooks.length == 3) ){
            // Add registry for Hooks maintained by admin or a role and add validation role over here
            IVoyagerHooks(bytesToAddress(ops.hooks[0])).handleSendOp(ops);

        }

        emit FundsDeposited(
            ops
        );
    }

    function iRelay(
        relayOps calldata ops
    ) external payable nonReentrant whenNotPaused {
        // Check is message is already executed
        bytes32 messageHash = ops.genRelayHash();
        if (executeRecord[messageHash]) revert MessageAlreadyExecuted();
        executeRecord[messageHash] = true;

        address _recipient = bytesToAddress(ops.recipient);

        if (ops.destToken == address(wrappedNativeToken)) {
            if (ops.amount != msg.value) revert InvalidAmount();

            IERC20(ops.destToken).safeTransferFrom(
                msg.sender,
                address(this),
                    ops.amount
            );
            _unwrapwrappedNativeTokenTo(payable(_recipient), ops.amount);
        } else {
            IERC20(ops.destToken).safeTransferFrom(
                msg.sender,
                _recipient,
                ops.amount
            );
        }

        emit FundsPaid(
            messageHash,
            msg.sender,
            ++depositNonce,
            ops.forwarderRouterAddress
        );

        if ((ops.hooks.length != 0)  ){
            // Add registry for Hooks maintained by admin or a role and add validation role over here
            IVoyagerHooks(bytesToAddress(ops.hooks)).handleRelayOp(ops);

        }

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
        if (isContract(to)) {
            IERC20(address(wrappedNativeToken)).safeTransfer(to, amount);
        } else {
            wrappedNativeToken.withdraw(amount);
            //slither-disable-next-line arbitrary-send-eth
            to.transfer(amount);
        }
    }

    function isContract(address addr) internal view returns (bool) {
        uint256 size;
        assembly {
            size := extcodesize(addr)
        }
        return size > 0;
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
