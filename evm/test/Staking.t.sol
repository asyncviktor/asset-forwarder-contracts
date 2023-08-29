// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

import "openzeppelin-contracts/contracts/token/ERC20/ERC20.sol";
import "forge-std/Test.sol";
import "forge-std/console.sol";
import "../src/mock/Native.sol";
import "../src/Voyager.sol";
import "../src/ERC20Upgradable.sol";
import "../src/interfaces/IVoyager.sol";

import "../src/mock/Vault.sol";
import "../src/mock/Stake.sol";

contract SequencerStakingTest is Test {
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
    
    Stake public stakingContract;
    Vault public vaultContract;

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

        vaultContract = new Vault(address(voyager));
        stakingContract = new Stake(address(vaultContract));

        vaultContract.setStakingContract(address(stakingContract));
        vaultContract.setContractsOnChain(bytes32("chainid"), address(vaultContract));

        vaultContract.approve(address(token), address(voyager), 10000000000000000);
        vaultContract.approve(address(usdc), address(voyager), 10000000000000000);
        vaultContract.approve(address(native), address(voyager), 10000000000000000);
        vaultContract.approve(address(route), address(voyager), 10000000000000000);

        vaultContract.approve(address(token), address(stakingContract), 10000000000000000);
        vaultContract.approve(address(usdc), address(stakingContract), 10000000000000000);
        vaultContract.approve(address(native), address(stakingContract), 10000000000000000);
        vaultContract.approve(address(route), address(stakingContract), 10000000000000000);

        token.approve(address(voyager), 10000000000000000);
        route.approve(address(voyager), 10000000000000000);
        usdc.approve(address(voyager), 10000000000000000);
        native.approve(address(voyager), 10000000000000000);

        token.transfer(address(voyager), 10000000000000000);
        usdc.transfer(address(voyager), 10000000000000000);
        route.transfer(address(voyager), 10000000000000000);

        token.transfer(address(vaultContract), 10000000000000000);
        usdc.transfer(address(vaultContract), 10000000000000000);
        route.transfer(address(vaultContract), 10000000000000000);
    }

    function testIStakeUSDC() public {
        vaultContract.iStake(bytes32("chainid"), address(usdc), 100000, 10000, address(1));
    }

    function testIStakeToken() public {
        vaultContract.iStake(bytes32("chainid"), address(token), 100000, 10000, address(1));
    }

    function testIStakeNative() public {
        vaultContract.iStake{value: 100000}(bytes32("chainid"), address(native), 100000, 10000, address(1));
    }

    function testIStakeRevertsCase1() public {
        vm.expectRevert();
        vaultContract.iStake{value: 100000}(bytes32("chainid"), address(native), 0, 10000, address(1));
    }

    function testIStakeRevertsCase2() public {
        vm.expectRevert();
        vaultContract.iStake{value: 100000}(bytes32("chainid"), address(native), 10000, 0, address(1));
    }

    function testHandleVoyagerMessage() public {
        //message payload
        bytes memory payload = abi.encode(address(1));

        address recip = address(vaultContract);

        IVoyager.RelayDataMessage memory relayDataMessage = IVoyager
            .RelayDataMessage({
                amount: 10000,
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

        assertEq(stakingContract.stakedBalance(address(1),address(token)), 10000);
        console.log(stakingContract.stakedBalance(address(1),address(token)));
    }

    function testHandleVoyagerMessageReverts() public {
        vm.expectRevert();
        vaultContract.handleVoyagerMessage(address(token), 10000, bytes(""));
    }
}
