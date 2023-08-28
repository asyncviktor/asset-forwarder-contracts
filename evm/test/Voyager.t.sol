// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

import "openzeppelin-contracts/contracts/token/ERC20/ERC20.sol";
import "forge-std/Test.sol";
import "../src/mock/Native.sol";
import "../src/Voyager.sol";
import "../src/ERC20Upgradable.sol";
import "../src/interfaces/IVoyager.sol";

import "../src/mock/Interactor.sol";
import "../src/mock/Dummy.sol";

contract VoyagerTest is Test {
    Voyager public voyager;
    string public chainId;
    UpgradeableERC20 public token;
    UpgradeableERC20 public route;
    UpgradeableERC20 public usdc;
    Native public native;
    address public tokenAddress;
    address public gatewayContract;
    address public routerMiddleware;
    uint256 public depositFee;
    uint256 public relayFee;

    Interactor public interactor;
    Dummy public dummy;

    event ISendEvent(address);
    error MessageAlreadyExecuted();
    error InvalidGateway();
    error InvalidRequestSender();
    error InvalidRefundData();
    error InvalidRelayerFee();
    error InvalidAmount();
    error AmountTooLarge();

    address public recipient;

    function setUp() public {
        chainId = "80001";
        token = new UpgradeableERC20();
        token.initialize("TEST1", "TEST1");
        route = new UpgradeableERC20();
        route.initialize("TEST1", "TEST1");
        usdc = new UpgradeableERC20();
        usdc.initialize("TEST1", "TEST1");

        UpgradeableERC20 token2 = new UpgradeableERC20();
        token2.initialize("TEST2", "TEST2");

        gatewayContract = address(this);
        routerMiddleware = address(2);
        native = new Native("Test2", "TEST", 18);
        depositFee = 1000000000000000000;
        relayFee = 1000000000000000000;

        voyager = new Voyager(
            address(native),
            gatewayContract,
            address(native), // usdc
            address(native), // tokenmessager
            bytes("routerMiddlewareAddress"),
            chainId,
            0
        );

        interactor = new Interactor();
        dummy = new Dummy();

        token.approve(address(voyager), 10000000000000000);
        route.approve(address(voyager), 10000000000000000);
        usdc.approve(address(voyager), 10000000000000000);
        native.approve(address(voyager), 10000000000000000);
        token.transfer(address(voyager), 10000000000000000);
        usdc.transfer(address(voyager), 10000000000000000);
        route.transfer(address(voyager), 10000000000000000);
    }

    function testUpdateGateway() public {
        voyager.update(
            address(3), 
            1,
            bytes("routerMiddlewareAddress")
        );

        assertEq(voyager.gatewayContract(), address(3));
    }

    function testUpdateGatewayReverts() public {
        vm.startPrank(msg.sender);
        vm.expectRevert();
        voyager.update(
            address(3), 
            1,
            bytes("routerMiddlewareAddress")
        );
        vm.stopPrank();
    }

    function testUpdateChainID() public {
        voyager.updateChainId(
            "43113"
        );

        assertEq(voyager.chainId(), "43113");
    }

    function testUpdateChainIDReverts() public {
        vm.startPrank(msg.sender);
        vm.expectRevert();
        voyager.updateChainId(
            "43113"
        );
        vm.stopPrank();
    }

    function testIDeposit() public {
        voyager.iDeposit{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(token),
            100000,
            1000
        );
    }

    function testIDepositRoute() public {
        voyager.iDeposit{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(route),
            100000,
            10000
        );
    }

    function testIDepositUsdc() public {
        // log("TEST");
        voyager.iDeposit{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(usdc),
            100000,
            1000
        );
    }

    function testIDepositNative() public {
        voyager.iDeposit{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(native),
            100000,
            1000
        );
    }

    function testIDepositRevertsCase1() public {
        vm.expectRevert(AmountTooLarge.selector);
        voyager.iDeposit{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(route),
            1e37,
            10000
        );
    }

    function testIDepositRevertsCase2() public {
        vm.expectRevert(AmountTooLarge.selector);
        voyager.iDeposit{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(route),
            1000,
            1000000
        );
    }

    function testIDepositRevertsCase3() public {
        vm.expectRevert(InvalidAmount.selector);
        voyager.iDeposit{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(native),
            1e36,
            1000000
        );
    }


    function testIRelayRevertsCase1() public {
        IVoyager.RelayData memory relayData = IVoyager.RelayData({
            amount: 1000,
            srcChainId: bytes32("chainId"),
            depositId: 1,
            destToken: address(token),
            recipient: 0x777000622973412F5edc6F8EAd3A06CD614f66b0,
            depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0")
        });
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
        vm.expectRevert(MessageAlreadyExecuted.selector);
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
    }

    function testIRelayRevertsCase2() public {
        IVoyager.RelayData memory relayData = IVoyager.RelayData({
            amount: 100000,
            srcChainId: bytes32("chainId"),
            depositId: 1,
            destToken: address(native),
            recipient: 0x777000622973412F5edc6F8EAd3A06CD614f66b0,
            depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0")
        });
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
        vm.expectRevert(MessageAlreadyExecuted.selector);
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
    }

    function testIRelayRevertsCase3() public {
        IVoyager.RelayData memory relayData = IVoyager.RelayData({
            amount: 1000,
            srcChainId: bytes32("chainId"),
            depositId: 1,
            destToken: address(native),
            recipient: 0x777000622973412F5edc6F8EAd3A06CD614f66b0,
            depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0")
        });
        vm.expectRevert(InvalidAmount.selector);
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
    }

    function testIRelay() public {
        IVoyager.RelayData memory relayData = IVoyager.RelayData({
            amount: 100000,
            srcChainId: bytes32("chainId"),
            depositId: 1,
            destToken: address(token),
            recipient: 0x777000622973412F5edc6F8EAd3A06CD614f66b0,
            depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0")
        });
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
    }

    function testIRelayNative() public {
        IVoyager.RelayData memory relayData = IVoyager.RelayData({
            amount: 100000,
            srcChainId: bytes32("chainId"),
            depositId: 1,
            destToken: address(native),
            recipient: 0x777000622973412F5edc6F8EAd3A06CD614f66b0,
            depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0")
        });
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
    }

    function testIRelayUSDC() public {
        IVoyager.RelayData memory relayData = IVoyager.RelayData({
            amount: 100000,
            srcChainId: bytes32("chainId"),
            depositId: 1,
            destToken: address(usdc),
            recipient: 0x777000622973412F5edc6F8EAd3A06CD614f66b0,
            depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0")
        });
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
    }

    function testIRelayRoute() public {
        IVoyager.RelayData memory relayData = IVoyager.RelayData({
            amount: 100000,
            srcChainId: bytes32("chainId"),
            depositId: 1,
            destToken: address(route),
            recipient: 0x777000622973412F5edc6F8EAd3A06CD614f66b0,
            depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0")
        });
        voyager.iRelay{value: 100000}(
            relayData,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
    }

    function testIRecieve() public {
        address[] memory tokens = new address[](2);
        uint[] memory amounts = new uint[](2);

        amounts[0] = 1000;
        amounts[1] = 1000;

        tokens[0] = address(route);
        tokens[1] = address(usdc);

        bytes memory packet = abi.encode(
            bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0"),
            tokens,
            amounts
        );
        voyager.iReceive("routerMiddlewareAddress", packet, "chainId");
    }

    function testIRecieveReverts() public {
        address[] memory tokens = new address[](2);
        uint[] memory amounts = new uint[](1);

        amounts[0] = 1000;

        tokens[0] = address(route);
        tokens[1] = address(usdc);

        bytes memory packet = abi.encode(
            address(0x777000622973412F5edc6F8EAd3A06CD614f66b0),
            tokens,
            amounts
        );
        vm.startPrank(msg.sender);
        vm.expectRevert(InvalidGateway.selector);
        voyager.iReceive("routerMiddlewareAddress", packet, "chainId");
        vm.stopPrank();

        vm.expectRevert(InvalidRequestSender.selector);
        voyager.iReceive("routerMiddleware", packet, "chainId");

        vm.expectRevert(InvalidRefundData.selector);
        voyager.iReceive("routerMiddlewareAddress", packet, "chainId");
    }

    function testIDepositMessage() public {
        voyager.iDepositMessage(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(token),
            100000,
            1000,
            bytes("chainId")
        );
    }

    function testIDepositMessageRoute() public {
        voyager.iDepositMessage(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(route),
            100000,
            1000,
            bytes("chainId")
        );
    }

    function testIDepositMessageUSDC() public {
        voyager.iDepositMessage(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(usdc),
            100000,
            1000,
            bytes("chainId")
        );
    }

    function testIDepositMessageNative() public {
        voyager.iDepositMessage{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(native),
            100000,
            1000,
            bytes("chainId")
        );
    }

    function testIDepositMessageRevertsCase1() public {
        vm.expectRevert(AmountTooLarge.selector);
        voyager.iDepositMessage(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(route),
            1e37,
            1000,
            bytes("chainId")
        );
    }

    function testIDepositMessageRevertsCase2() public {
        vm.expectRevert(AmountTooLarge.selector);
        voyager.iDepositMessage(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(route),
            100000,
            10000000,
            bytes("chainId")
        );
    }

    function testIDepositMessageRevertsCase3() public {
        vm.expectRevert(InvalidAmount.selector);
        voyager.iDepositMessage{value: 100000}(
            1,
            bytes32("chainId"),
            bytes("1231232132132132"),
            address(native),
            1e36,
            10000000,
            bytes("chainId")
        );
    }

    //Test relay message being executed on dummy contracts
    function testIRelayMessage() public {
        //message payload
        bytes memory payload = abi.encode(address(dummy), bytes("message"));

        address recip = address(interactor);

        IVoyager.RelayDataMessage memory relayDataMessage = IVoyager
            .RelayDataMessage({
                amount: 1000,
                srcChainId: bytes32("chainId"),
                depositId: 1,
                destToken: address(token),
                recipient: recip,
                depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0"),
                message: payload
            });
        voyager.iRelayMessage{value: 100000}(
            relayDataMessage,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );

        //expect balance of interactor contract to be destination amount
        uint interactorTokenBalance = token.balanceOf(recip);
        assertEq(interactorTokenBalance, 1000);

        //expect count of dummy contract to be incremented
        uint count = dummy.count();
        assertEq(count, 1);
    }

    function testIRelayMessageNative() public {
        //message payload
        bytes memory payload = abi.encode(address(dummy), bytes("message"));

        address recip = address(interactor);

        IVoyager.RelayDataMessage memory relayDataMessage = IVoyager
            .RelayDataMessage({
                amount: 100000,
                srcChainId: bytes32("chainId"),
                depositId: 1,
                destToken: address(native),
                recipient: recip,
                depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0"),
                message: payload
            });
        voyager.iRelayMessage{value: 100000}(
            relayDataMessage,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );

        //expect balance of interactor contract to be destination amount
        uint interactorTokenBalance = native.balanceOf(recip);
        assertEq(interactorTokenBalance, 100000);

        //expect count of dummy contract to be incremented
        uint count = dummy.count();
        assertEq(count, 1);
    }

    function testIRelayMessageRevertsCase1() public {
        //message payload
        bytes memory payload = abi.encode(address(dummy), bytes("message"));

        address recip = address(interactor);

        IVoyager.RelayDataMessage memory relayDataMessage = IVoyager
            .RelayDataMessage({
                amount: 1000,
                srcChainId: bytes32("chainId"),
                depositId: 1,
                destToken: address(token),
                recipient: recip,
                depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0"),
                message: payload
            });
        voyager.iRelayMessage{value: 100000}(
            relayDataMessage,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );

        //checking retry to be reverted
        vm.expectRevert(MessageAlreadyExecuted.selector);
        voyager.iRelayMessage{value: 100000}(
            relayDataMessage,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );

        //expect balance of interactor contract to be destination amount
        uint interactorTokenBalance = token.balanceOf(recip);
        assertEq(interactorTokenBalance, 1000);

        //expect count of dummy contract to be incremented
        uint count = dummy.count();
        assertEq(count, 1);
    }

    function testIRelayMessageRevertsCase2() public {
        //message payload
        bytes memory payload = abi.encode(address(dummy), bytes("message"));

        address recip = address(interactor);

        IVoyager.RelayDataMessage memory relayDataMessage = IVoyager
            .RelayDataMessage({
                amount: 1000,
                srcChainId: bytes32("chainId"),
                depositId: 1,
                destToken: address(native),
                recipient: recip,
                depositor: bytes("0x777000622973412F5edc6F8EAd3A06CD614f66b0"),
                message: payload
            });

        vm.expectRevert(InvalidAmount.selector);
        voyager.iRelayMessage{value: 100000}(
            relayDataMessage,
            "router1apapk9zfz3rp4x87fsm6h0s3zd0wlmkz0fx8tx"
        );
    }
}
