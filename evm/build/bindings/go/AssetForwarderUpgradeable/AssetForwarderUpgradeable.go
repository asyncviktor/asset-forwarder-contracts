// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package AssetForwarderUpgradeable

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// IAssetForwarderDepositData is an auto generated low-level Go binding around an user-defined struct.
type IAssetForwarderDepositData struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestAmount       *big.Int
	SrcToken         common.Address
	RefundRecipient  common.Address
	DestChainIdBytes [32]byte
}

// IAssetForwarderRelayData is an auto generated low-level Go binding around an user-defined struct.
type IAssetForwarderRelayData struct {
	Amount     *big.Int
	SrcChainId [32]byte
	DepositId  *big.Int
	DestToken  common.Address
	Recipient  common.Address
}

// IAssetForwarderRelayDataMessage is an auto generated low-level Go binding around an user-defined struct.
type IAssetForwarderRelayDataMessage struct {
	Amount     *big.Int
	SrcChainId [32]byte
	DepositId  *big.Int
	DestToken  common.Address
	Recipient  common.Address
	Message    []byte
}

// AssetForwarderUpgradeableMetaData contains all meta data concerning the AssetForwarderUpgradeable contract.
var AssetForwarderUpgradeableMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MAX_TRANSFER_SIZE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MIN_GAS_THRESHHOLD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PAUSER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RESOURCE_SETTER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"communityPause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"depositNonce\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"executeRecord\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"gatewayContract\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"iDeposit\",\"inputs\":[{\"name\":\"depositData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.DepositData\",\"components\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"refundRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"destToken\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iDepositInfoUpdate\",\"inputs\":[{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"initiatewithdrawal\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iDepositMessage\",\"inputs\":[{\"name\":\"depositData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.DepositData\",\"components\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"refundRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"destToken\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"message\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iReceive\",\"inputs\":[{\"name\":\"requestSender\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"packet\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"iRelay\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.RelayData\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iRelayBatched\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple[]\",\"internalType\":\"structIAssetForwarder.RelayData[]\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iRelayMessage\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.RelayDataMessage\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"message\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iRelayMessageBatched\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple[]\",\"internalType\":\"structIAssetForwarder.RelayDataMessage[]\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"message\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_gatewayContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_routerMiddlewareBase\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_minGasThreshhold\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_depositNonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isCommunityPauseEnabled\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pauseStakeAmountMax\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pauseStakeAmountMin\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"rescue\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"routerMiddlewareBase\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"toggleCommunityPause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"totalStakedAmount\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"update\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_gatewayContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"minPauseStakeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxPauseStakeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeTo\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"withdrawStakeAmount\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AdminChanged\",\"inputs\":[{\"name\":\"previousAdmin\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"newAdmin\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"BeaconUpgraded\",\"inputs\":[{\"name\":\"beacon\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CommunityPaused\",\"inputs\":[{\"name\":\"pauser\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"stakedAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"DepositInfoUpdate\",\"inputs\":[{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"eventNonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"initiatewithdrawal\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsDeposited\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"destToken\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsDepositedWithMessage\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"destToken\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"message\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsPaid\",\"inputs\":[{\"name\":\"messageHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"forwarder\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsPaidWithMessage\",\"inputs\":[{\"name\":\"messageHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"forwarder\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"execFlag\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"execData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AmountTooLarge\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAmount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidFee\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidGateway\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRefundData\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRequestSender\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MessageAlreadyExecuted\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MessageExcecutionFailedWithLowGas\",\"inputs\":[]}]",
	Bin: "0x60a0604052306080523480156200001557600080fd5b506200002062000026565b620000e7565b600054610100900460ff1615620000935760405162461bcd60e51b815260206004820152602760248201527f496e697469616c697a61626c653a20636f6e747261637420697320696e697469604482015266616c697a696e6760c81b606482015260840160405180910390fd5b60005460ff90811614620000e5576000805460ff191660ff9081179091556040519081527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b565b60805161540c6200011f6000396000818161156a0152818161161a015281816117a601528181611856015261199b015261540c6000f3fe6080604052600436106102a05760003560e01c80637a4e4ecf1161016e578063d9dc8694116100cb578063eb0cde1d1161007f578063f452ed4d11610064578063f452ed4d146106fe578063f627df9414610711578063fd5ad37c1461072657600080fd5b8063eb0cde1d14610694578063f215f148146106e757600080fd5b8063ddd224f1116100b0578063ddd224f11461063a578063de35f5cb1461065d578063e8668c521461067457600080fd5b8063d9dc8694146105d2578063db618e2a1461060657600080fd5b8063ad7c17ee11610122578063c44e947e11610107578063c44e947e14610588578063cc2205ea1461059f578063d547741f146105b257600080fd5b8063ad7c17ee1461055e578063b19941a91461057157600080fd5b80638a27fecb116101535780638a27fecb146104e157806391d14854146104f6578063a217fddf1461054957600080fd5b80637a4e4ecf146104ac5780638456cb59146104cc57600080fd5b80634463182f1161021c5780635ac62700116101d057806364778c1f116101b557806364778c1f1461047e5780636696821b146104915780636fb003da1461049957600080fd5b80635ac62700146104465780635c975abb1461046657600080fd5b80634f1ef286116102015780634f1ef2861461040757806352d1902d1461041a578063567e98f91461042f57600080fd5b80634463182f146103d55780634b7b9476146103f057600080fd5b8063248a9ca31161027357806336568abe1161025857806336568abe146103805780633659cfe6146103a05780633f4ba83a146103c057600080fd5b8063248a9ca3146103225780632f2ff15d1461036057600080fd5b806301ffc9a7146102a55780630421caf0146102da57806311a4c778146102ef5780631aa6485a14610302575b600080fd5b3480156102b157600080fd5b506102c56102c0366004614502565b610757565b60405190151581526020015b60405180910390f35b6102ed6102e836600461470f565b6107f0565b005b6102ed6102fd36600461485b565b610985565b34801561030e57600080fd5b506102ed61031d36600461495a565b61104f565b34801561032e57600080fd5b5061035261033d3660046149ef565b60009081526097602052604090206001015490565b6040519081526020016102d1565b34801561036c57600080fd5b506102ed61037b366004614a08565b611471565b34801561038c57600080fd5b506102ed61039b366004614a08565b61149b565b3480156103ac57600080fd5b506102ed6103bb366004614a38565b611553565b3480156103cc57600080fd5b506102ed611755565b3480156103e157600080fd5b50610167546102c59060ff1681565b3480156103fc57600080fd5b506103526101635481565b6102ed610415366004614a55565b61178f565b34801561042657600080fd5b50610352611981565b34801561043b57600080fd5b506103526101665481565b34801561045257600080fd5b506102ed610461366004614aa5565b611a6d565b34801561047257600080fd5b5060335460ff166102c5565b6102ed61048c366004614b96565b611be3565b6102ed611eee565b6102ed6104a7366004614bb2565b6120b2565b3480156104b857600080fd5b506102ed6104c7366004614be7565b612500565b3480156104d857600080fd5b506102ed6126a2565b3480156104ed57600080fd5b506102ed6126dc565b34801561050257600080fd5b506102c5610511366004614a08565b600091825260976020908152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b34801561055557600080fd5b50610352600081565b6102ed61056c366004614c21565b6127ba565b34801561057d57600080fd5b506103526101645481565b34801561059457600080fd5b5061035261015f5481565b6102ed6105ad366004614c6b565b6129c3565b3480156105be57600080fd5b506102ed6105cd366004614a08565b612dce565b3480156105de57600080fd5b506103527f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b34801561061257600080fd5b506103527f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b34801561064657600080fd5b506103526ec097ce7bc90715b34b9f100000000081565b34801561066957600080fd5b506103526101615481565b34801561068057600080fd5b506102ed61068f366004614d05565b612df3565b3480156106a057600080fd5b50610160546106c29073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff90911681526020016102d1565b3480156106f357600080fd5b506103526101655481565b6102ed61070c366004614d79565b61307c565b34801561071d57600080fd5b506102ed61320a565b34801561073257600080fd5b506102c56107413660046149ef565b6101626020526000908152604090205460ff1681565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b0000000000000000000000000000000000000000000000000000000014806107ea57507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b6107f8613249565b6108006132be565b6ec097ce7bc90715b34b9f10000000008460200151111561084d576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b610884846060015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b156108cb57348460200151146108c6576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b610900565b61090033308660200151876060015173ffffffffffffffffffffffffffffffffffffffff1661332d909392919063ffffffff16565b7f3dbc28a2fa93575c89d951d683c45ddb951a2ecf6bc9b9704a61589fa0fcb70f846000015185602001518660a0015187604001516101616000815461094590614e1e565b918290555060608a015160808b015160405161096c979695949392918b918d908c90614ec4565b60405180910390a161097f600161012d55565b50505050565b61098d613249565b6109956132be565b8051600090815b81811015610fd8576ec097ce7bc90715b34b9f10000000008482815181106109c6576109c6614f56565b6020026020010151600001511115610a0a576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6000848281518110610a1e57610a1e614f56565b602002602001015160000151858381518110610a3c57610a3c614f56565b602002602001015160200151868481518110610a5a57610a5a614f56565b602002602001015160400151878581518110610a7857610a78614f56565b602002602001015160600151888681518110610a9657610a96614f56565b602002602001015160800151308a8881518110610ab557610ab5614f56565b602002602001015160a00151604051602001610ad79796959493929190614f85565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016290935291205490915060ff1615610b2c5750610fc6565b60008181526101626020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790558451610bb790869084908110610b7c57610b7c614f56565b60200260200101516060015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b15610c4a5734858381518110610bcf57610bcf614f56565b60200260200101516000015185610be69190614fe5565b1115610c1e576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b848281518110610c3057610c30614f56565b60200260200101516000015184610c479190614fe5565b93505b610c5f858381518110610b7c57610b7c614f56565b15610d16576000858381518110610c7857610c78614f56565b60200260200101516080015173ffffffffffffffffffffffffffffffffffffffff16868481518110610cac57610cac614f56565b602090810291909101015151604051600081818185875af1925050503d8060008114610cf4576040519150601f19603f3d011682016040523d82523d6000602084013e610cf9565b606091505b5090915050600181151514610d1057610d10614ff8565b50610d9a565b610d9a33868481518110610d2c57610d2c614f56565b602002602001015160800151878581518110610d4a57610d4a614f56565b602002602001015160000151888681518110610d6857610d68614f56565b60200260200101516060015173ffffffffffffffffffffffffffffffffffffffff1661332d909392919063ffffffff16565b60606000610dc5878581518110610db357610db3614f56565b6020026020010151608001513b151590565b8015610def57506000878581518110610de057610de0614f56565b602002602001015160a0015151115b15610f6f57868481518110610e0657610e06614f56565b60200260200101516080015173ffffffffffffffffffffffffffffffffffffffff165a63d00a2d5f60e01b898781518110610e4357610e43614f56565b6020026020010151606001518a8881518110610e6157610e61614f56565b6020026020010151600001518b8981518110610e7f57610e7f614f56565b602002602001015160a00151604051602401610e9d93929190615027565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff00000000000000000000000000000000000000000000000000000000909416939093179092529051610f269190615065565b60006040518083038160008787f1925050503d8060008114610f64576040519150601f19603f3d011682016040523d82523d6000602084013e610f69565b606091505b50925090505b7f21937deaa62558dad619c8d730a7d1d7ef41731fc194c32973511e1455cb37ad833361016160008154610fa290614e1e565b9182905550604051610fba9392919086908890615081565b60405180910390a15050505b80610fd081614e1e565b91505061099c565b508134111561103f57600033610fee84346150c4565b604051600081818185875af1925050503d806000811461102a576040519150601f19603f3d011682016040523d82523d6000602084013e61102f565b606091505b505090508061103d57600080fd5b505b505061104c600161012d55565b50565b6101605473ffffffffffffffffffffffffffffffffffffffff1633146110a1576040517ffc9dfe8500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b84846040516110b19291906150d7565b604051809103902061015f54146110f4576040517f23dfe1fb00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008060008580602001905181019061110d919061514d565b92509250925060008251905081518114611153576040517f94809d2700000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60005b81811015611465576111aa84828151811061117357611173614f56565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b6113c55773a614f803b6fd780986a42c78ec9c7f77e6ded13c73ffffffffffffffffffffffffffffffffffffffff168482815181106111eb576111eb614f56565b602002602001015173ffffffffffffffffffffffffffffffffffffffff160361136357600084828151811061122257611222614f56565b602002602001015173ffffffffffffffffffffffffffffffffffffffff168685848151811061125357611253614f56565b602090810291909101015160405173ffffffffffffffffffffffffffffffffffffffff90921660248301526044820152606401604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb00000000000000000000000000000000000000000000000000000000179052516113079190615065565b6000604051808303816000865af19150503d8060008114611344576040519150601f19603f3d011682016040523d82523d6000602084013e611349565b606091505b509091505060018115151461135d57600080fd5b50611453565b6113c08584838151811061137957611379614f56565b602002602001015186848151811061139357611393614f56565b602002602001015173ffffffffffffffffffffffffffffffffffffffff166134119092919063ffffffff16565b611453565b60008573ffffffffffffffffffffffffffffffffffffffff168483815181106113f0576113f0614f56565b602002602001015160405160006040518083038185875af1925050503d8060008114611438576040519150601f19603f3d011682016040523d82523d6000602084013e61143d565b606091505b509091505060018115151461145157600080fd5b505b8061145d81614e1e565b915050611156565b50505050505050505050565b60008281526097602052604090206001015461148c81613467565b6114968383613471565b505050565b73ffffffffffffffffffffffffffffffffffffffff81163314611545576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b61154f8282613565565b5050565b73ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000163003611618576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f64656c656761746563616c6c0000000000000000000000000000000000000000606482015260840161153c565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1661168d7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc5473ffffffffffffffffffffffffffffffffffffffff1690565b73ffffffffffffffffffffffffffffffffffffffff1614611730576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f6163746976652070726f78790000000000000000000000000000000000000000606482015260840161153c565b61173981613620565b6040805160008082526020820190925261104c9183919061362b565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c61177f81613467565b61178761382a565b61104c613896565b73ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000163003611854576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f64656c656761746563616c6c0000000000000000000000000000000000000000606482015260840161153c565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff166118c97f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc5473ffffffffffffffffffffffffffffffffffffffff1690565b73ffffffffffffffffffffffffffffffffffffffff161461196c576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f6163746976652070726f78790000000000000000000000000000000000000000606482015260840161153c565b61197582613620565b61154f8282600161362b565b60003073ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000001614611a48576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152603860248201527f555550535570677261646561626c653a206d757374206e6f742062652063616c60448201527f6c6564207468726f7567682064656c656761746563616c6c0000000000000000606482015260840161153c565b507f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc90565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078611a9781613467565b86600103611ae55761016080547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff8816179055611bda565b86600203611b0f578484604051611afd9291906150d7565b60405190819003902061015f55611bda565b86600303611bda5781831115611bcd576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152604560248201527f6d696e50617573655374616b65416d6f756e74206d757374206265206c65737360448201527f207468616e206f7220657175616c20746f206d617850617573655374616b654160648201527f6d6f756e74000000000000000000000000000000000000000000000000000000608482015260a40161153c565b6101648390556101658290555b50505050505050565b611beb613249565b611bf36132be565b80516ec097ce7bc90715b34b9f10000000001015611c3d576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b80516020808301516040808501516060808701516080808901518551978801989098529386019490945284015273ffffffffffffffffffffffffffffffffffffffff9182169083015290911660a08201523060c082015260009060e001604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016290935291205490915060ff1615611d1b576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008181526101626020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556060820151611d8b9073ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b15611e465781513414611dca576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6080820151825160405160009273ffffffffffffffffffffffffffffffffffffffff1691908381818185875af1925050503d8060008114611e27576040519150601f19603f3d011682016040523d82523d6000602084013e611e2c565b606091505b5090915050600181151514611e4057600080fd5b50611e77565b608082015182516060840151611e779273ffffffffffffffffffffffffffffffffffffffff9091169133919061332d565b7f0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464813361016160008154611eaa90614e1e565b91829055506040805193845273ffffffffffffffffffffffffffffffffffffffff90921660208401529082015260600160405180910390a15061104c600161012d55565b611ef66132be565b6101675460ff16611f63576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601b60248201527f436f6d6d756e6974792070617573652069732064697361626c65640000000000604482015260640161153c565b6101645415801590611f7757506101655415155b611fdd576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601660248201527f536574205374616b6520416d6f756e742052616e676500000000000000000000604482015260640161153c565b610164543410158015611ff35750610165543411155b612059576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601960248201527f5374616b6520616d6f756e74206f7574206f662072616e676500000000000000604482015260640161153c565b6000346101665461206a9190614fe5565b610166819055905061207a613913565b60405134815233907f9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d9060200160405180910390a250565b6120ba613249565b6120c26132be565b80516ec097ce7bc90715b34b9f1000000000101561210c576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b80516020808301516040808501516060860151608087015160a0880151935160009761213f979096953092909101614f85565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016290935291205490915060ff16156121c0576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008181526101626020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016600117905560608201516122309073ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b156122eb578151341461226f576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6080820151825160405160009273ffffffffffffffffffffffffffffffffffffffff1691908381818185875af1925050503d80600081146122cc576040519150601f19603f3d011682016040523d82523d6000602084013e6122d1565b606091505b50909150506001811515146122e557600080fd5b5061231c565b60808201518251606084015161231c9273ffffffffffffffffffffffffffffffffffffffff9091169133919061332d565b6060600061232e84608001513b151590565b801561233f575060008460a0015151115b1561249f57836080015173ffffffffffffffffffffffffffffffffffffffff1663d00a2d5f60e01b856060015186600001518760a0015160405160240161238893929190615027565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff000000000000000000000000000000000000000000000000000000009094169390931790925290516124119190615065565b6000604051808303816000865af19150503d806000811461244e576040519150601f19603f3d011682016040523d82523d6000602084013e612453565b606091505b5092509050801580156124685750610163545a105b1561249f576040517f9e82ca7900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f21937deaa62558dad619c8d730a7d1d7ef41731fc194c32973511e1455cb37ad8333610161600081546124d290614e1e565b91829055506040516124ea9392919086908890615081565b60405180910390a150505061104c600161012d55565b600061250b81613467565b612513613249565b73eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff8416036125a557604051600090339084908381818185875af1925050503d8060008114612586576040519150601f19603f3d011682016040523d82523d6000602084013e61258b565b606091505b509091505060018115151461259f57600080fd5b50612697565b6040513360248201526044810183905273ffffffffffffffffffffffffffffffffffffffff841690606401604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb00000000000000000000000000000000000000000000000000000000179052516126519190615065565b6000604051808303816000865af19150503d806000811461268e576040519150601f19603f3d011682016040523d82523d6000602084013e612693565b606091505b5050505b611496600161012d55565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c6126cc81613467565b6126d46132be565b61104c613913565b60006126e781613467565b61016654471015612754576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601260248201527f496e73756666696369656e742066756e64730000000000000000000000000000604482015260640161153c565b6101668054600091829055604051909190339083908381818185875af1925050503d80600081146127a1576040519150601f19603f3d011682016040523d82523d6000602084013e6127a6565b606091505b509091505060018115151461149657600080fd5b6127c2613249565b6127ca6132be565b80156128615734156127db57600080fd5b7f86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1846000846101616000815461281090614e1e565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152600160808201523360a082015260c00160405180910390a16129b8565b6ec097ce7bc90715b34b9f10000000008311156128aa576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b73eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff85160361291957348314612914576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61293b565b61293b73ffffffffffffffffffffffffffffffffffffffff851633308661332d565b7f86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b18484846101616000815461296f90614e1e565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152600060808201523360a082015260c00161096c565b61097f600161012d55565b6129cb613249565b6129d36132be565b8051600090815b81811015610fd8576ec097ce7bc90715b34b9f1000000000848281518110612a0457612a04614f56565b6020026020010151600001511115612a48576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6000848281518110612a5c57612a5c614f56565b602002602001015160000151858381518110612a7a57612a7a614f56565b602002602001015160200151868481518110612a9857612a98614f56565b602002602001015160400151878581518110612ab657612ab6614f56565b602002602001015160600151888681518110612ad457612ad4614f56565b60200260200101516080015130604051602001612b35969594939291909586526020860194909452604085019290925273ffffffffffffffffffffffffffffffffffffffff908116606085015290811660808401521660a082015260c00190565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016290935291205490915060ff1615612b8a5750612dbc565b60008181526101626020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790558451612bda90869084908110610b7c57610b7c614f56565b15612c6d5734858381518110612bf257612bf2614f56565b60200260200101516000015185612c099190614fe5565b1115612c41576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b848281518110612c5357612c53614f56565b60200260200101516000015184612c6a9190614fe5565b93505b612c82858381518110610b7c57610b7c614f56565b15612d39576000858381518110612c9b57612c9b614f56565b60200260200101516080015173ffffffffffffffffffffffffffffffffffffffff16868481518110612ccf57612ccf614f56565b602090810291909101015151604051600081818185875af1925050503d8060008114612d17576040519150601f19603f3d011682016040523d82523d6000602084013e612d1c565b606091505b5090915050600181151514612d3357612d33614ff8565b50612d4f565b612d4f33868481518110610d2c57610d2c614f56565b7f0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464813361016160008154612d8290614e1e565b91829055506040805193845273ffffffffffffffffffffffffffffffffffffffff90921660208401529082015260600160405180910390a1505b80612dc681614e1e565b9150506129da565b600082815260976020526040902060010154612de981613467565b6114968383613565565b600054610100900460ff1615808015612e135750600054600160ff909116105b80612e2d5750303b158015612e2d575060005460ff166001145b612eb9576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602e60248201527f496e697469616c697a61626c653a20636f6e747261637420697320616c72656160448201527f647920696e697469616c697a6564000000000000000000000000000000000000606482015260840161153c565b600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790558015612f1757600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790555b612f1f61396e565b612f27613a0d565b612f2f613aa4565b61016080547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff87161790558351602085012061015f55610163839055612f8c600033613471565b612fb67f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07833613471565b612fe07f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c33613471565b61016182905561016780547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055801561307557600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff169055604051600181527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b5050505050565b613084613249565b61308c6132be565b6ec097ce7bc90715b34b9f1000000000836020015111156130d9576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b613110836060015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b156131575734836020015114613152576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61318c565b61318c33308560200151866060015173ffffffffffffffffffffffffffffffffffffffff1661332d909392919063ffffffff16565b7f6f223106c8e3df857d691613d18d1478cc7c629a1fdf16c7b461d36729fcc7ad836000015184602001518560a001518660400151610161600081546131d190614e1e565b9182905550606089015160808a01516040516131f797969594939291908a908c9061521c565b60405180910390a1611496600161012d55565b600061321581613467565b5061016780547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00811660ff90911615179055565b600261012d54036132b6576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c00604482015260640161153c565b600261012d55565b60335460ff161561332b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a2070617573656400000000000000000000000000000000604482015260640161153c565b565b60405173ffffffffffffffffffffffffffffffffffffffff8085166024830152831660448201526064810182905261097f9085907f23b872dd00000000000000000000000000000000000000000000000000000000906084015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090931692909217909152613b43565b600161012d55565b60405173ffffffffffffffffffffffffffffffffffffffff83166024820152604481018290526114969084907fa9059cbb0000000000000000000000000000000000000000000000000000000090606401613387565b61104c8133613c52565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1661154f57600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556135073390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff161561154f57600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b600061154f81613467565b7f4910fdfa16fed3260ed0e7147f7cc6da11a60208b5b9406d12a635614ffd91435460ff161561365e5761149683613d0c565b8273ffffffffffffffffffffffffffffffffffffffff166352d1902d6040518163ffffffff1660e01b8152600401602060405180830381865afa9250505080156136e3575060408051601f3d9081017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe01682019092526136e091810190615299565b60015b61376f576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602e60248201527f45524331393637557067726164653a206e657720696d706c656d656e7461746960448201527f6f6e206973206e6f742055555053000000000000000000000000000000000000606482015260840161153c565b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc811461381e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602960248201527f45524331393637557067726164653a20756e737570706f727465642070726f7860448201527f6961626c65555549440000000000000000000000000000000000000000000000606482015260840161153c565b50611496838383613e16565b60335460ff1661332b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601460248201527f5061757361626c653a206e6f7420706175736564000000000000000000000000604482015260640161153c565b61389e61382a565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b61391b6132be565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a2586138e93390565b600054610100900460ff16613a05576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e67000000000000000000000000000000000000000000606482015260840161153c565b61332b613e3b565b600054610100900460ff1661332b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e67000000000000000000000000000000000000000000606482015260840161153c565b600054610100900460ff16613b3b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e67000000000000000000000000000000000000000000606482015260840161153c565b61332b613ed2565b6000613ba5826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff16613f939092919063ffffffff16565b9050805160001480613bc6575080806020019051810190613bc691906152b2565b611496576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f74207375636365656400000000000000000000000000000000000000000000606482015260840161153c565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1661154f57613c9281613faa565b613c9d836020613fc9565b604051602001613cae9291906152cf565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a000000000000000000000000000000000000000000000000000000000825261153c91600401615350565b73ffffffffffffffffffffffffffffffffffffffff81163b613db0576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602d60248201527f455243313936373a206e657720696d706c656d656e746174696f6e206973206e60448201527f6f74206120636f6e747261637400000000000000000000000000000000000000606482015260840161153c565b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc80547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff92909216919091179055565b613e1f83614213565b600082511180613e2c5750805b156114965761097f8383614260565b600054610100900460ff16613409576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e67000000000000000000000000000000000000000000606482015260840161153c565b600054610100900460ff16613f69576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e67000000000000000000000000000000000000000000606482015260840161153c565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6060613fa28484600085614285565b949350505050565b60606107ea73ffffffffffffffffffffffffffffffffffffffff831660145b60606000613fd8836002615363565b613fe3906002614fe5565b67ffffffffffffffff811115613ffb57613ffb614544565b6040519080825280601f01601f191660200182016040528015614025576020820181803683370190505b5090507f30000000000000000000000000000000000000000000000000000000000000008160008151811061405c5761405c614f56565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f7800000000000000000000000000000000000000000000000000000000000000816001815181106140bf576140bf614f56565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060006140fb846002615363565b614106906001614fe5565b90505b60018111156141a3577f303132333435363738396162636465660000000000000000000000000000000085600f166010811061414757614147614f56565b1a60f81b82828151811061415d5761415d614f56565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c9361419c8161537a565b9050614109565b50831561420c576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e74604482015260640161153c565b9392505050565b61421c81613d0c565b60405173ffffffffffffffffffffffffffffffffffffffff8216907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b90600090a250565b606061420c83836040518060600160405280602781526020016153b06027913961439e565b606082471015614317576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c0000000000000000000000000000000000000000000000000000606482015260840161153c565b6000808673ffffffffffffffffffffffffffffffffffffffff1685876040516143409190615065565b60006040518083038185875af1925050503d806000811461437d576040519150601f19603f3d011682016040523d82523d6000602084013e614382565b606091505b509150915061439387838387614423565b979650505050505050565b60606000808573ffffffffffffffffffffffffffffffffffffffff16856040516143c89190615065565b600060405180830381855af49150503d8060008114614403576040519150601f19603f3d011682016040523d82523d6000602084013e614408565b606091505b509150915061441986838387614423565b9695505050505050565b606083156144b95782516000036144b25773ffffffffffffffffffffffffffffffffffffffff85163b6144b2576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e7472616374000000604482015260640161153c565b5081613fa2565b613fa283838151156144ce5781518083602001fd5b806040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161153c9190615350565b60006020828403121561451457600080fd5b81357fffffffff000000000000000000000000000000000000000000000000000000008116811461420c57600080fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b60405160c0810167ffffffffffffffff8111828210171561459657614596614544565b60405290565b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff811182821017156145e3576145e3614544565b604052919050565b73ffffffffffffffffffffffffffffffffffffffff8116811461104c57600080fd5b600060c0828403121561461f57600080fd5b614627614573565b9050813581526020820135602082015260408201356040820152606082013561464f816145eb565b60608201526080820135614662816145eb565b8060808301525060a082013560a082015292915050565b600067ffffffffffffffff83111561469357614693614544565b6146c460207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f8601160161459c565b90508281528383830111156146d857600080fd5b828260208301376000602084830101529392505050565b600082601f83011261470057600080fd5b61420c83833560208501614679565b600080600080610120858703121561472657600080fd5b614730868661460d565b935060c085013567ffffffffffffffff8082111561474d57600080fd5b614759888389016146ef565b945060e087013591508082111561476f57600080fd5b61477b888389016146ef565b935061010087013591508082111561479257600080fd5b5061479f878288016146ef565b91505092959194509250565b600067ffffffffffffffff8211156147c5576147c5614544565b5060051b60200190565b600060c082840312156147e157600080fd5b6147e9614573565b90508135815260208201356020820152604082013560408201526060820135614811816145eb565b60608201526080820135614824816145eb565b608082015260a082013567ffffffffffffffff81111561484357600080fd5b61484f848285016146ef565b60a08301525092915050565b6000602080838503121561486e57600080fd5b823567ffffffffffffffff8082111561488657600080fd5b818501915085601f83011261489a57600080fd5b81356148ad6148a8826147ab565b61459c565b81815260059190911b830184019084810190888311156148cc57600080fd5b8585015b83811015614904578035858111156148e85760008081fd5b6148f68b89838a01016147cf565b8452509186019186016148d0565b5098975050505050505050565b60008083601f84011261492357600080fd5b50813567ffffffffffffffff81111561493b57600080fd5b60208301915083602082850101111561495357600080fd5b9250929050565b60008060008060006060868803121561497257600080fd5b853567ffffffffffffffff8082111561498a57600080fd5b61499689838a01614911565b909750955060208801359150808211156149af57600080fd5b6149bb89838a016146ef565b945060408801359150808211156149d157600080fd5b506149de88828901614911565b969995985093965092949392505050565b600060208284031215614a0157600080fd5b5035919050565b60008060408385031215614a1b57600080fd5b823591506020830135614a2d816145eb565b809150509250929050565b600060208284031215614a4a57600080fd5b813561420c816145eb565b60008060408385031215614a6857600080fd5b8235614a73816145eb565b9150602083013567ffffffffffffffff811115614a8f57600080fd5b614a9b858286016146ef565b9150509250929050565b60008060008060008060a08789031215614abe57600080fd5b863595506020870135614ad0816145eb565b9450604087013567ffffffffffffffff811115614aec57600080fd5b614af889828a01614911565b979a9699509760608101359660809091013595509350505050565b600060a08284031215614b2557600080fd5b60405160a0810181811067ffffffffffffffff82111715614b4857614b48614544565b80604052508091508235815260208301356020820152604083013560408201526060830135614b76816145eb565b60608201526080830135614b89816145eb565b6080919091015292915050565b600060a08284031215614ba857600080fd5b61420c8383614b13565b600060208284031215614bc457600080fd5b813567ffffffffffffffff811115614bdb57600080fd5b613fa2848285016147cf565b60008060408385031215614bfa57600080fd5b8235614c05816145eb565b946020939093013593505050565b801515811461104c57600080fd5b60008060008060808587031215614c3757600080fd5b8435614c42816145eb565b935060208501359250604085013591506060850135614c6081614c13565b939692955090935050565b60006020808385031215614c7e57600080fd5b823567ffffffffffffffff811115614c9557600080fd5b8301601f81018513614ca657600080fd5b8035614cb46148a8826147ab565b81815260a09182028301840191848201919088841115614cd357600080fd5b938501935b83851015614cf957614cea8986614b13565b83529384019391850191614cd8565b50979650505050505050565b60008060008060808587031215614d1b57600080fd5b8435614d26816145eb565b9350602085013567ffffffffffffffff811115614d4257600080fd5b8501601f81018713614d5357600080fd5b614d6287823560208401614679565b949794965050505060408301359260600135919050565b60008060006101008486031215614d8f57600080fd5b614d99858561460d565b925060c084013567ffffffffffffffff80821115614db657600080fd5b614dc2878388016146ef565b935060e0860135915080821115614dd857600080fd5b50614de5868287016146ef565b9150509250925092565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203614e4f57614e4f614def565b5060010190565b60005b83811015614e71578181015183820152602001614e59565b50506000910152565b60008151808452614e92816020860160208601614e56565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b60006101408c83528b60208401528a604084015289606084015288608084015273ffffffffffffffffffffffffffffffffffffffff80891660a08501528160c0850152614f1382850189614e7a565b90871660e08501528381036101008501529050614f308186614e7a565b9050828103610120840152614f458185614e7a565b9d9c50505050505050505050505050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b878152866020820152856040820152600073ffffffffffffffffffffffffffffffffffffffff8087166060840152808616608084015280851660a08401525060e060c0830152614fd860e0830184614e7a565b9998505050505050505050565b808201808211156107ea576107ea614def565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052600160045260246000fd5b73ffffffffffffffffffffffffffffffffffffffff8416815282602082015260606040820152600061505c6060830184614e7a565b95945050505050565b60008251615077818460208701614e56565b9190910192915050565b85815273ffffffffffffffffffffffffffffffffffffffff85166020820152836040820152821515606082015260a06080820152600061439360a0830184614e7a565b818103818111156107ea576107ea614def565b8183823760009101908152919050565b600082601f8301126150f857600080fd5b815160206151086148a8836147ab565b82815260059290921b8401810191818101908684111561512757600080fd5b8286015b84811015615142578051835291830191830161512b565b509695505050505050565b60008060006060848603121561516257600080fd5b835161516d816145eb565b8093505060208085015167ffffffffffffffff8082111561518d57600080fd5b818701915087601f8301126151a157600080fd5b81516151af6148a8826147ab565b81815260059190911b8301840190848101908a8311156151ce57600080fd5b938501935b828510156151f55784516151e6816145eb565b825293850193908501906151d3565b60408a0151909750945050508083111561520e57600080fd5b5050614de5868287016150e7565b60006101208b83528a602084015289604084015288606084015287608084015273ffffffffffffffffffffffffffffffffffffffff80881660a085015280871660c0850152508060e084015261527481840186614e7a565b90508281036101008401526152898185614e7a565b9c9b505050505050505050505050565b6000602082840312156152ab57600080fd5b5051919050565b6000602082840312156152c457600080fd5b815161420c81614c13565b7f416363657373436f6e74726f6c3a206163636f756e7420000000000000000000815260008351615307816017850160208801614e56565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351615344816028840160208801614e56565b01602801949350505050565b60208152600061420c6020830184614e7a565b80820281158282048414176107ea576107ea614def565b60008161538957615389614def565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fe416464726573733a206c6f772d6c6576656c2064656c65676174652063616c6c206661696c6564a2646970667358221220ee8dc48672501c86b16319b1f4827af8641b8f81e73a9a6fbf725f551897695c64736f6c63430008150033",
}

// AssetForwarderUpgradeableABI is the input ABI used to generate the binding from.
// Deprecated: Use AssetForwarderUpgradeableMetaData.ABI instead.
var AssetForwarderUpgradeableABI = AssetForwarderUpgradeableMetaData.ABI

// AssetForwarderUpgradeableBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use AssetForwarderUpgradeableMetaData.Bin instead.
var AssetForwarderUpgradeableBin = AssetForwarderUpgradeableMetaData.Bin

// DeployAssetForwarderUpgradeable deploys a new Ethereum contract, binding an instance of AssetForwarderUpgradeable to it.
func DeployAssetForwarderUpgradeable(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *AssetForwarderUpgradeable, error) {
	parsed, err := AssetForwarderUpgradeableMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(AssetForwarderUpgradeableBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &AssetForwarderUpgradeable{AssetForwarderUpgradeableCaller: AssetForwarderUpgradeableCaller{contract: contract}, AssetForwarderUpgradeableTransactor: AssetForwarderUpgradeableTransactor{contract: contract}, AssetForwarderUpgradeableFilterer: AssetForwarderUpgradeableFilterer{contract: contract}}, nil
}

// AssetForwarderUpgradeable is an auto generated Go binding around an Ethereum contract.
type AssetForwarderUpgradeable struct {
	AssetForwarderUpgradeableCaller     // Read-only binding to the contract
	AssetForwarderUpgradeableTransactor // Write-only binding to the contract
	AssetForwarderUpgradeableFilterer   // Log filterer for contract events
}

// AssetForwarderUpgradeableCaller is an auto generated read-only Go binding around an Ethereum contract.
type AssetForwarderUpgradeableCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AssetForwarderUpgradeableTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AssetForwarderUpgradeableTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AssetForwarderUpgradeableFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AssetForwarderUpgradeableFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AssetForwarderUpgradeableSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AssetForwarderUpgradeableSession struct {
	Contract     *AssetForwarderUpgradeable // Generic contract binding to set the session for
	CallOpts     bind.CallOpts              // Call options to use throughout this session
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// AssetForwarderUpgradeableCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AssetForwarderUpgradeableCallerSession struct {
	Contract *AssetForwarderUpgradeableCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                    // Call options to use throughout this session
}

// AssetForwarderUpgradeableTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AssetForwarderUpgradeableTransactorSession struct {
	Contract     *AssetForwarderUpgradeableTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                    // Transaction auth options to use throughout this session
}

// AssetForwarderUpgradeableRaw is an auto generated low-level Go binding around an Ethereum contract.
type AssetForwarderUpgradeableRaw struct {
	Contract *AssetForwarderUpgradeable // Generic contract binding to access the raw methods on
}

// AssetForwarderUpgradeableCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AssetForwarderUpgradeableCallerRaw struct {
	Contract *AssetForwarderUpgradeableCaller // Generic read-only contract binding to access the raw methods on
}

// AssetForwarderUpgradeableTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AssetForwarderUpgradeableTransactorRaw struct {
	Contract *AssetForwarderUpgradeableTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAssetForwarderUpgradeable creates a new instance of AssetForwarderUpgradeable, bound to a specific deployed contract.
func NewAssetForwarderUpgradeable(address common.Address, backend bind.ContractBackend) (*AssetForwarderUpgradeable, error) {
	contract, err := bindAssetForwarderUpgradeable(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeable{AssetForwarderUpgradeableCaller: AssetForwarderUpgradeableCaller{contract: contract}, AssetForwarderUpgradeableTransactor: AssetForwarderUpgradeableTransactor{contract: contract}, AssetForwarderUpgradeableFilterer: AssetForwarderUpgradeableFilterer{contract: contract}}, nil
}

// NewAssetForwarderUpgradeableCaller creates a new read-only instance of AssetForwarderUpgradeable, bound to a specific deployed contract.
func NewAssetForwarderUpgradeableCaller(address common.Address, caller bind.ContractCaller) (*AssetForwarderUpgradeableCaller, error) {
	contract, err := bindAssetForwarderUpgradeable(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableCaller{contract: contract}, nil
}

// NewAssetForwarderUpgradeableTransactor creates a new write-only instance of AssetForwarderUpgradeable, bound to a specific deployed contract.
func NewAssetForwarderUpgradeableTransactor(address common.Address, transactor bind.ContractTransactor) (*AssetForwarderUpgradeableTransactor, error) {
	contract, err := bindAssetForwarderUpgradeable(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableTransactor{contract: contract}, nil
}

// NewAssetForwarderUpgradeableFilterer creates a new log filterer instance of AssetForwarderUpgradeable, bound to a specific deployed contract.
func NewAssetForwarderUpgradeableFilterer(address common.Address, filterer bind.ContractFilterer) (*AssetForwarderUpgradeableFilterer, error) {
	contract, err := bindAssetForwarderUpgradeable(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableFilterer{contract: contract}, nil
}

// bindAssetForwarderUpgradeable binds a generic wrapper to an already deployed contract.
func bindAssetForwarderUpgradeable(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AssetForwarderUpgradeableMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AssetForwarderUpgradeable.Contract.AssetForwarderUpgradeableCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.AssetForwarderUpgradeableTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.AssetForwarderUpgradeableTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AssetForwarderUpgradeable.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.DEFAULTADMINROLE(&_AssetForwarderUpgradeable.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.DEFAULTADMINROLE(&_AssetForwarderUpgradeable.CallOpts)
}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) MAXTRANSFERSIZE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "MAX_TRANSFER_SIZE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) MAXTRANSFERSIZE() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.MAXTRANSFERSIZE(&_AssetForwarderUpgradeable.CallOpts)
}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) MAXTRANSFERSIZE() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.MAXTRANSFERSIZE(&_AssetForwarderUpgradeable.CallOpts)
}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) MINGASTHRESHHOLD(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "MIN_GAS_THRESHHOLD")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) MINGASTHRESHHOLD() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.MINGASTHRESHHOLD(&_AssetForwarderUpgradeable.CallOpts)
}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) MINGASTHRESHHOLD() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.MINGASTHRESHHOLD(&_AssetForwarderUpgradeable.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) PAUSER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "PAUSER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) PAUSER() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.PAUSER(&_AssetForwarderUpgradeable.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) PAUSER() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.PAUSER(&_AssetForwarderUpgradeable.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) RESOURCESETTER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "RESOURCE_SETTER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) RESOURCESETTER() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.RESOURCESETTER(&_AssetForwarderUpgradeable.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) RESOURCESETTER() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.RESOURCESETTER(&_AssetForwarderUpgradeable.CallOpts)
}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) DepositNonce(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "depositNonce")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) DepositNonce() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.DepositNonce(&_AssetForwarderUpgradeable.CallOpts)
}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) DepositNonce() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.DepositNonce(&_AssetForwarderUpgradeable.CallOpts)
}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) ExecuteRecord(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "executeRecord", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) ExecuteRecord(arg0 [32]byte) (bool, error) {
	return _AssetForwarderUpgradeable.Contract.ExecuteRecord(&_AssetForwarderUpgradeable.CallOpts, arg0)
}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) ExecuteRecord(arg0 [32]byte) (bool, error) {
	return _AssetForwarderUpgradeable.Contract.ExecuteRecord(&_AssetForwarderUpgradeable.CallOpts, arg0)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) GatewayContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "gatewayContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) GatewayContract() (common.Address, error) {
	return _AssetForwarderUpgradeable.Contract.GatewayContract(&_AssetForwarderUpgradeable.CallOpts)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) GatewayContract() (common.Address, error) {
	return _AssetForwarderUpgradeable.Contract.GatewayContract(&_AssetForwarderUpgradeable.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.GetRoleAdmin(&_AssetForwarderUpgradeable.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.GetRoleAdmin(&_AssetForwarderUpgradeable.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _AssetForwarderUpgradeable.Contract.HasRole(&_AssetForwarderUpgradeable.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _AssetForwarderUpgradeable.Contract.HasRole(&_AssetForwarderUpgradeable.CallOpts, role, account)
}

// IsCommunityPauseEnabled is a free data retrieval call binding the contract method 0x4463182f.
//
// Solidity: function isCommunityPauseEnabled() view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) IsCommunityPauseEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "isCommunityPauseEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsCommunityPauseEnabled is a free data retrieval call binding the contract method 0x4463182f.
//
// Solidity: function isCommunityPauseEnabled() view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IsCommunityPauseEnabled() (bool, error) {
	return _AssetForwarderUpgradeable.Contract.IsCommunityPauseEnabled(&_AssetForwarderUpgradeable.CallOpts)
}

// IsCommunityPauseEnabled is a free data retrieval call binding the contract method 0x4463182f.
//
// Solidity: function isCommunityPauseEnabled() view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) IsCommunityPauseEnabled() (bool, error) {
	return _AssetForwarderUpgradeable.Contract.IsCommunityPauseEnabled(&_AssetForwarderUpgradeable.CallOpts)
}

// PauseStakeAmountMax is a free data retrieval call binding the contract method 0xf215f148.
//
// Solidity: function pauseStakeAmountMax() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) PauseStakeAmountMax(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "pauseStakeAmountMax")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PauseStakeAmountMax is a free data retrieval call binding the contract method 0xf215f148.
//
// Solidity: function pauseStakeAmountMax() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) PauseStakeAmountMax() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.PauseStakeAmountMax(&_AssetForwarderUpgradeable.CallOpts)
}

// PauseStakeAmountMax is a free data retrieval call binding the contract method 0xf215f148.
//
// Solidity: function pauseStakeAmountMax() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) PauseStakeAmountMax() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.PauseStakeAmountMax(&_AssetForwarderUpgradeable.CallOpts)
}

// PauseStakeAmountMin is a free data retrieval call binding the contract method 0xb19941a9.
//
// Solidity: function pauseStakeAmountMin() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) PauseStakeAmountMin(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "pauseStakeAmountMin")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PauseStakeAmountMin is a free data retrieval call binding the contract method 0xb19941a9.
//
// Solidity: function pauseStakeAmountMin() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) PauseStakeAmountMin() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.PauseStakeAmountMin(&_AssetForwarderUpgradeable.CallOpts)
}

// PauseStakeAmountMin is a free data retrieval call binding the contract method 0xb19941a9.
//
// Solidity: function pauseStakeAmountMin() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) PauseStakeAmountMin() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.PauseStakeAmountMin(&_AssetForwarderUpgradeable.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Paused() (bool, error) {
	return _AssetForwarderUpgradeable.Contract.Paused(&_AssetForwarderUpgradeable.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) Paused() (bool, error) {
	return _AssetForwarderUpgradeable.Contract.Paused(&_AssetForwarderUpgradeable.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) ProxiableUUID() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.ProxiableUUID(&_AssetForwarderUpgradeable.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) ProxiableUUID() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.ProxiableUUID(&_AssetForwarderUpgradeable.CallOpts)
}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) RouterMiddlewareBase(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "routerMiddlewareBase")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) RouterMiddlewareBase() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.RouterMiddlewareBase(&_AssetForwarderUpgradeable.CallOpts)
}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) RouterMiddlewareBase() ([32]byte, error) {
	return _AssetForwarderUpgradeable.Contract.RouterMiddlewareBase(&_AssetForwarderUpgradeable.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _AssetForwarderUpgradeable.Contract.SupportsInterface(&_AssetForwarderUpgradeable.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _AssetForwarderUpgradeable.Contract.SupportsInterface(&_AssetForwarderUpgradeable.CallOpts, interfaceId)
}

// TotalStakedAmount is a free data retrieval call binding the contract method 0x567e98f9.
//
// Solidity: function totalStakedAmount() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) TotalStakedAmount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "totalStakedAmount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalStakedAmount is a free data retrieval call binding the contract method 0x567e98f9.
//
// Solidity: function totalStakedAmount() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) TotalStakedAmount() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.TotalStakedAmount(&_AssetForwarderUpgradeable.CallOpts)
}

// TotalStakedAmount is a free data retrieval call binding the contract method 0x567e98f9.
//
// Solidity: function totalStakedAmount() view returns(uint256)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) TotalStakedAmount() (*big.Int, error) {
	return _AssetForwarderUpgradeable.Contract.TotalStakedAmount(&_AssetForwarderUpgradeable.CallOpts)
}

// CommunityPause is a paid mutator transaction binding the contract method 0x6696821b.
//
// Solidity: function communityPause() payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) CommunityPause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "communityPause")
}

// CommunityPause is a paid mutator transaction binding the contract method 0x6696821b.
//
// Solidity: function communityPause() payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) CommunityPause() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.CommunityPause(&_AssetForwarderUpgradeable.TransactOpts)
}

// CommunityPause is a paid mutator transaction binding the contract method 0x6696821b.
//
// Solidity: function communityPause() payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) CommunityPause() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.CommunityPause(&_AssetForwarderUpgradeable.TransactOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.GrantRole(&_AssetForwarderUpgradeable.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.GrantRole(&_AssetForwarderUpgradeable.TransactOpts, role, account)
}

// IDeposit is a paid mutator transaction binding the contract method 0xf452ed4d.
//
// Solidity: function iDeposit((uint256,uint256,uint256,address,address,bytes32) depositData, bytes destToken, bytes recipient) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) IDeposit(opts *bind.TransactOpts, depositData IAssetForwarderDepositData, destToken []byte, recipient []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "iDeposit", depositData, destToken, recipient)
}

// IDeposit is a paid mutator transaction binding the contract method 0xf452ed4d.
//
// Solidity: function iDeposit((uint256,uint256,uint256,address,address,bytes32) depositData, bytes destToken, bytes recipient) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IDeposit(depositData IAssetForwarderDepositData, destToken []byte, recipient []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IDeposit(&_AssetForwarderUpgradeable.TransactOpts, depositData, destToken, recipient)
}

// IDeposit is a paid mutator transaction binding the contract method 0xf452ed4d.
//
// Solidity: function iDeposit((uint256,uint256,uint256,address,address,bytes32) depositData, bytes destToken, bytes recipient) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) IDeposit(depositData IAssetForwarderDepositData, destToken []byte, recipient []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IDeposit(&_AssetForwarderUpgradeable.TransactOpts, depositData, destToken, recipient)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) IDepositInfoUpdate(opts *bind.TransactOpts, srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "iDepositInfoUpdate", srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IDepositInfoUpdate(srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IDepositInfoUpdate(&_AssetForwarderUpgradeable.TransactOpts, srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) IDepositInfoUpdate(srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IDepositInfoUpdate(&_AssetForwarderUpgradeable.TransactOpts, srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x0421caf0.
//
// Solidity: function iDepositMessage((uint256,uint256,uint256,address,address,bytes32) depositData, bytes destToken, bytes recipient, bytes message) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) IDepositMessage(opts *bind.TransactOpts, depositData IAssetForwarderDepositData, destToken []byte, recipient []byte, message []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "iDepositMessage", depositData, destToken, recipient, message)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x0421caf0.
//
// Solidity: function iDepositMessage((uint256,uint256,uint256,address,address,bytes32) depositData, bytes destToken, bytes recipient, bytes message) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IDepositMessage(depositData IAssetForwarderDepositData, destToken []byte, recipient []byte, message []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IDepositMessage(&_AssetForwarderUpgradeable.TransactOpts, depositData, destToken, recipient, message)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x0421caf0.
//
// Solidity: function iDepositMessage((uint256,uint256,uint256,address,address,bytes32) depositData, bytes destToken, bytes recipient, bytes message) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) IDepositMessage(depositData IAssetForwarderDepositData, destToken []byte, recipient []byte, message []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IDepositMessage(&_AssetForwarderUpgradeable.TransactOpts, depositData, destToken, recipient, message)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) IReceive(opts *bind.TransactOpts, requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "iReceive", requestSender, packet, arg2)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IReceive(requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IReceive(&_AssetForwarderUpgradeable.TransactOpts, requestSender, packet, arg2)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) IReceive(requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IReceive(&_AssetForwarderUpgradeable.TransactOpts, requestSender, packet, arg2)
}

// IRelay is a paid mutator transaction binding the contract method 0x64778c1f.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address) relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) IRelay(opts *bind.TransactOpts, relayData IAssetForwarderRelayData) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "iRelay", relayData)
}

// IRelay is a paid mutator transaction binding the contract method 0x64778c1f.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address) relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IRelay(relayData IAssetForwarderRelayData) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IRelay(&_AssetForwarderUpgradeable.TransactOpts, relayData)
}

// IRelay is a paid mutator transaction binding the contract method 0x64778c1f.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address) relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) IRelay(relayData IAssetForwarderRelayData) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IRelay(&_AssetForwarderUpgradeable.TransactOpts, relayData)
}

// IRelayBatched is a paid mutator transaction binding the contract method 0xcc2205ea.
//
// Solidity: function iRelayBatched((uint256,bytes32,uint256,address,address)[] relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) IRelayBatched(opts *bind.TransactOpts, relayData []IAssetForwarderRelayData) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "iRelayBatched", relayData)
}

// IRelayBatched is a paid mutator transaction binding the contract method 0xcc2205ea.
//
// Solidity: function iRelayBatched((uint256,bytes32,uint256,address,address)[] relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IRelayBatched(relayData []IAssetForwarderRelayData) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IRelayBatched(&_AssetForwarderUpgradeable.TransactOpts, relayData)
}

// IRelayBatched is a paid mutator transaction binding the contract method 0xcc2205ea.
//
// Solidity: function iRelayBatched((uint256,bytes32,uint256,address,address)[] relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) IRelayBatched(relayData []IAssetForwarderRelayData) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IRelayBatched(&_AssetForwarderUpgradeable.TransactOpts, relayData)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x6fb003da.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes) relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) IRelayMessage(opts *bind.TransactOpts, relayData IAssetForwarderRelayDataMessage) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "iRelayMessage", relayData)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x6fb003da.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes) relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IRelayMessage(relayData IAssetForwarderRelayDataMessage) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IRelayMessage(&_AssetForwarderUpgradeable.TransactOpts, relayData)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x6fb003da.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes) relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) IRelayMessage(relayData IAssetForwarderRelayDataMessage) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IRelayMessage(&_AssetForwarderUpgradeable.TransactOpts, relayData)
}

// IRelayMessageBatched is a paid mutator transaction binding the contract method 0x11a4c778.
//
// Solidity: function iRelayMessageBatched((uint256,bytes32,uint256,address,address,bytes)[] relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) IRelayMessageBatched(opts *bind.TransactOpts, relayData []IAssetForwarderRelayDataMessage) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "iRelayMessageBatched", relayData)
}

// IRelayMessageBatched is a paid mutator transaction binding the contract method 0x11a4c778.
//
// Solidity: function iRelayMessageBatched((uint256,bytes32,uint256,address,address,bytes)[] relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) IRelayMessageBatched(relayData []IAssetForwarderRelayDataMessage) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IRelayMessageBatched(&_AssetForwarderUpgradeable.TransactOpts, relayData)
}

// IRelayMessageBatched is a paid mutator transaction binding the contract method 0x11a4c778.
//
// Solidity: function iRelayMessageBatched((uint256,bytes32,uint256,address,address,bytes)[] relayData) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) IRelayMessageBatched(relayData []IAssetForwarderRelayDataMessage) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.IRelayMessageBatched(&_AssetForwarderUpgradeable.TransactOpts, relayData)
}

// Initialize is a paid mutator transaction binding the contract method 0xe8668c52.
//
// Solidity: function initialize(address _gatewayContract, string _routerMiddlewareBase, uint256 _minGasThreshhold, uint256 _depositNonce) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) Initialize(opts *bind.TransactOpts, _gatewayContract common.Address, _routerMiddlewareBase string, _minGasThreshhold *big.Int, _depositNonce *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "initialize", _gatewayContract, _routerMiddlewareBase, _minGasThreshhold, _depositNonce)
}

// Initialize is a paid mutator transaction binding the contract method 0xe8668c52.
//
// Solidity: function initialize(address _gatewayContract, string _routerMiddlewareBase, uint256 _minGasThreshhold, uint256 _depositNonce) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Initialize(_gatewayContract common.Address, _routerMiddlewareBase string, _minGasThreshhold *big.Int, _depositNonce *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Initialize(&_AssetForwarderUpgradeable.TransactOpts, _gatewayContract, _routerMiddlewareBase, _minGasThreshhold, _depositNonce)
}

// Initialize is a paid mutator transaction binding the contract method 0xe8668c52.
//
// Solidity: function initialize(address _gatewayContract, string _routerMiddlewareBase, uint256 _minGasThreshhold, uint256 _depositNonce) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) Initialize(_gatewayContract common.Address, _routerMiddlewareBase string, _minGasThreshhold *big.Int, _depositNonce *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Initialize(&_AssetForwarderUpgradeable.TransactOpts, _gatewayContract, _routerMiddlewareBase, _minGasThreshhold, _depositNonce)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Pause() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Pause(&_AssetForwarderUpgradeable.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) Pause() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Pause(&_AssetForwarderUpgradeable.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.RenounceRole(&_AssetForwarderUpgradeable.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.RenounceRole(&_AssetForwarderUpgradeable.TransactOpts, role, account)
}

// Rescue is a paid mutator transaction binding the contract method 0x7a4e4ecf.
//
// Solidity: function rescue(address token, uint256 amount) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) Rescue(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "rescue", token, amount)
}

// Rescue is a paid mutator transaction binding the contract method 0x7a4e4ecf.
//
// Solidity: function rescue(address token, uint256 amount) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Rescue(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Rescue(&_AssetForwarderUpgradeable.TransactOpts, token, amount)
}

// Rescue is a paid mutator transaction binding the contract method 0x7a4e4ecf.
//
// Solidity: function rescue(address token, uint256 amount) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) Rescue(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Rescue(&_AssetForwarderUpgradeable.TransactOpts, token, amount)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.RevokeRole(&_AssetForwarderUpgradeable.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.RevokeRole(&_AssetForwarderUpgradeable.TransactOpts, role, account)
}

// ToggleCommunityPause is a paid mutator transaction binding the contract method 0xf627df94.
//
// Solidity: function toggleCommunityPause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) ToggleCommunityPause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "toggleCommunityPause")
}

// ToggleCommunityPause is a paid mutator transaction binding the contract method 0xf627df94.
//
// Solidity: function toggleCommunityPause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) ToggleCommunityPause() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.ToggleCommunityPause(&_AssetForwarderUpgradeable.TransactOpts)
}

// ToggleCommunityPause is a paid mutator transaction binding the contract method 0xf627df94.
//
// Solidity: function toggleCommunityPause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) ToggleCommunityPause() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.ToggleCommunityPause(&_AssetForwarderUpgradeable.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Unpause() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Unpause(&_AssetForwarderUpgradeable.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) Unpause() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Unpause(&_AssetForwarderUpgradeable.TransactOpts)
}

// Update is a paid mutator transaction binding the contract method 0x5ac62700.
//
// Solidity: function update(uint256 index, address _gatewayContract, bytes _routerMiddlewareBase, uint256 minPauseStakeAmount, uint256 maxPauseStakeAmount) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) Update(opts *bind.TransactOpts, index *big.Int, _gatewayContract common.Address, _routerMiddlewareBase []byte, minPauseStakeAmount *big.Int, maxPauseStakeAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "update", index, _gatewayContract, _routerMiddlewareBase, minPauseStakeAmount, maxPauseStakeAmount)
}

// Update is a paid mutator transaction binding the contract method 0x5ac62700.
//
// Solidity: function update(uint256 index, address _gatewayContract, bytes _routerMiddlewareBase, uint256 minPauseStakeAmount, uint256 maxPauseStakeAmount) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Update(index *big.Int, _gatewayContract common.Address, _routerMiddlewareBase []byte, minPauseStakeAmount *big.Int, maxPauseStakeAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Update(&_AssetForwarderUpgradeable.TransactOpts, index, _gatewayContract, _routerMiddlewareBase, minPauseStakeAmount, maxPauseStakeAmount)
}

// Update is a paid mutator transaction binding the contract method 0x5ac62700.
//
// Solidity: function update(uint256 index, address _gatewayContract, bytes _routerMiddlewareBase, uint256 minPauseStakeAmount, uint256 maxPauseStakeAmount) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) Update(index *big.Int, _gatewayContract common.Address, _routerMiddlewareBase []byte, minPauseStakeAmount *big.Int, maxPauseStakeAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Update(&_AssetForwarderUpgradeable.TransactOpts, index, _gatewayContract, _routerMiddlewareBase, minPauseStakeAmount, maxPauseStakeAmount)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) UpgradeTo(opts *bind.TransactOpts, newImplementation common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "upgradeTo", newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.UpgradeTo(&_AssetForwarderUpgradeable.TransactOpts, newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.UpgradeTo(&_AssetForwarderUpgradeable.TransactOpts, newImplementation)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.UpgradeToAndCall(&_AssetForwarderUpgradeable.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.UpgradeToAndCall(&_AssetForwarderUpgradeable.TransactOpts, newImplementation, data)
}

// WithdrawStakeAmount is a paid mutator transaction binding the contract method 0x8a27fecb.
//
// Solidity: function withdrawStakeAmount() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) WithdrawStakeAmount(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "withdrawStakeAmount")
}

// WithdrawStakeAmount is a paid mutator transaction binding the contract method 0x8a27fecb.
//
// Solidity: function withdrawStakeAmount() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) WithdrawStakeAmount() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.WithdrawStakeAmount(&_AssetForwarderUpgradeable.TransactOpts)
}

// WithdrawStakeAmount is a paid mutator transaction binding the contract method 0x8a27fecb.
//
// Solidity: function withdrawStakeAmount() returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) WithdrawStakeAmount() (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.WithdrawStakeAmount(&_AssetForwarderUpgradeable.TransactOpts)
}

// AssetForwarderUpgradeableAdminChangedIterator is returned from FilterAdminChanged and is used to iterate over the raw logs and unpacked data for AdminChanged events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableAdminChangedIterator struct {
	Event *AssetForwarderUpgradeableAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableAdminChanged represents a AdminChanged event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableAdminChanged struct {
	PreviousAdmin common.Address
	NewAdmin      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAdminChanged is a free log retrieval operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterAdminChanged(opts *bind.FilterOpts) (*AssetForwarderUpgradeableAdminChangedIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableAdminChangedIterator{contract: _AssetForwarderUpgradeable.contract, event: "AdminChanged", logs: logs, sub: sub}, nil
}

// WatchAdminChanged is a free log subscription operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchAdminChanged(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableAdminChanged) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableAdminChanged)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "AdminChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAdminChanged is a log parse operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseAdminChanged(log types.Log) (*AssetForwarderUpgradeableAdminChanged, error) {
	event := new(AssetForwarderUpgradeableAdminChanged)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "AdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableBeaconUpgradedIterator is returned from FilterBeaconUpgraded and is used to iterate over the raw logs and unpacked data for BeaconUpgraded events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableBeaconUpgradedIterator struct {
	Event *AssetForwarderUpgradeableBeaconUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableBeaconUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableBeaconUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableBeaconUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableBeaconUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableBeaconUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableBeaconUpgraded represents a BeaconUpgraded event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableBeaconUpgraded struct {
	Beacon common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBeaconUpgraded is a free log retrieval operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterBeaconUpgraded(opts *bind.FilterOpts, beacon []common.Address) (*AssetForwarderUpgradeableBeaconUpgradedIterator, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableBeaconUpgradedIterator{contract: _AssetForwarderUpgradeable.contract, event: "BeaconUpgraded", logs: logs, sub: sub}, nil
}

// WatchBeaconUpgraded is a free log subscription operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchBeaconUpgraded(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableBeaconUpgraded, beacon []common.Address) (event.Subscription, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableBeaconUpgraded)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBeaconUpgraded is a log parse operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseBeaconUpgraded(log types.Log) (*AssetForwarderUpgradeableBeaconUpgraded, error) {
	event := new(AssetForwarderUpgradeableBeaconUpgraded)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableCommunityPausedIterator is returned from FilterCommunityPaused and is used to iterate over the raw logs and unpacked data for CommunityPaused events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableCommunityPausedIterator struct {
	Event *AssetForwarderUpgradeableCommunityPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableCommunityPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableCommunityPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableCommunityPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableCommunityPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableCommunityPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableCommunityPaused represents a CommunityPaused event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableCommunityPaused struct {
	Pauser       common.Address
	StakedAmount *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCommunityPaused is a free log retrieval operation binding the contract event 0x9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d.
//
// Solidity: event CommunityPaused(address indexed pauser, uint256 stakedAmount)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterCommunityPaused(opts *bind.FilterOpts, pauser []common.Address) (*AssetForwarderUpgradeableCommunityPausedIterator, error) {

	var pauserRule []interface{}
	for _, pauserItem := range pauser {
		pauserRule = append(pauserRule, pauserItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "CommunityPaused", pauserRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableCommunityPausedIterator{contract: _AssetForwarderUpgradeable.contract, event: "CommunityPaused", logs: logs, sub: sub}, nil
}

// WatchCommunityPaused is a free log subscription operation binding the contract event 0x9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d.
//
// Solidity: event CommunityPaused(address indexed pauser, uint256 stakedAmount)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchCommunityPaused(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableCommunityPaused, pauser []common.Address) (event.Subscription, error) {

	var pauserRule []interface{}
	for _, pauserItem := range pauser {
		pauserRule = append(pauserRule, pauserItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "CommunityPaused", pauserRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableCommunityPaused)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "CommunityPaused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCommunityPaused is a log parse operation binding the contract event 0x9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d.
//
// Solidity: event CommunityPaused(address indexed pauser, uint256 stakedAmount)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseCommunityPaused(log types.Log) (*AssetForwarderUpgradeableCommunityPaused, error) {
	event := new(AssetForwarderUpgradeableCommunityPaused)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "CommunityPaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableDepositInfoUpdateIterator is returned from FilterDepositInfoUpdate and is used to iterate over the raw logs and unpacked data for DepositInfoUpdate events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableDepositInfoUpdateIterator struct {
	Event *AssetForwarderUpgradeableDepositInfoUpdate // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableDepositInfoUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableDepositInfoUpdate)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableDepositInfoUpdate)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableDepositInfoUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableDepositInfoUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableDepositInfoUpdate represents a DepositInfoUpdate event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableDepositInfoUpdate struct {
	SrcToken           common.Address
	FeeAmount          *big.Int
	DepositId          *big.Int
	EventNonce         *big.Int
	Initiatewithdrawal bool
	Depositor          common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterDepositInfoUpdate is a free log retrieval operation binding the contract event 0x86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal, address depositor)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterDepositInfoUpdate(opts *bind.FilterOpts) (*AssetForwarderUpgradeableDepositInfoUpdateIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "DepositInfoUpdate")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableDepositInfoUpdateIterator{contract: _AssetForwarderUpgradeable.contract, event: "DepositInfoUpdate", logs: logs, sub: sub}, nil
}

// WatchDepositInfoUpdate is a free log subscription operation binding the contract event 0x86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal, address depositor)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchDepositInfoUpdate(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableDepositInfoUpdate) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "DepositInfoUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableDepositInfoUpdate)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "DepositInfoUpdate", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDepositInfoUpdate is a log parse operation binding the contract event 0x86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal, address depositor)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseDepositInfoUpdate(log types.Log) (*AssetForwarderUpgradeableDepositInfoUpdate, error) {
	event := new(AssetForwarderUpgradeableDepositInfoUpdate)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "DepositInfoUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableFundsDepositedIterator is returned from FilterFundsDeposited and is used to iterate over the raw logs and unpacked data for FundsDeposited events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableFundsDepositedIterator struct {
	Event *AssetForwarderUpgradeableFundsDeposited // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableFundsDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableFundsDeposited)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableFundsDeposited)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableFundsDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableFundsDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableFundsDeposited represents a FundsDeposited event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableFundsDeposited struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DestAmount       *big.Int
	DepositId        *big.Int
	SrcToken         common.Address
	Depositor        common.Address
	Recipient        []byte
	DestToken        []byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFundsDeposited is a free log retrieval operation binding the contract event 0x6f223106c8e3df857d691613d18d1478cc7c629a1fdf16c7b461d36729fcc7ad.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, address depositor, bytes recipient, bytes destToken)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterFundsDeposited(opts *bind.FilterOpts) (*AssetForwarderUpgradeableFundsDepositedIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableFundsDepositedIterator{contract: _AssetForwarderUpgradeable.contract, event: "FundsDeposited", logs: logs, sub: sub}, nil
}

// WatchFundsDeposited is a free log subscription operation binding the contract event 0x6f223106c8e3df857d691613d18d1478cc7c629a1fdf16c7b461d36729fcc7ad.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, address depositor, bytes recipient, bytes destToken)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchFundsDeposited(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableFundsDeposited) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableFundsDeposited)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFundsDeposited is a log parse operation binding the contract event 0x6f223106c8e3df857d691613d18d1478cc7c629a1fdf16c7b461d36729fcc7ad.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, address depositor, bytes recipient, bytes destToken)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseFundsDeposited(log types.Log) (*AssetForwarderUpgradeableFundsDeposited, error) {
	event := new(AssetForwarderUpgradeableFundsDeposited)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableFundsDepositedWithMessageIterator is returned from FilterFundsDepositedWithMessage and is used to iterate over the raw logs and unpacked data for FundsDepositedWithMessage events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableFundsDepositedWithMessageIterator struct {
	Event *AssetForwarderUpgradeableFundsDepositedWithMessage // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableFundsDepositedWithMessageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableFundsDepositedWithMessage)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableFundsDepositedWithMessage)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableFundsDepositedWithMessageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableFundsDepositedWithMessageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableFundsDepositedWithMessage represents a FundsDepositedWithMessage event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableFundsDepositedWithMessage struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DestAmount       *big.Int
	DepositId        *big.Int
	SrcToken         common.Address
	Recipient        []byte
	Depositor        common.Address
	DestToken        []byte
	Message          []byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFundsDepositedWithMessage is a free log retrieval operation binding the contract event 0x3dbc28a2fa93575c89d951d683c45ddb951a2ecf6bc9b9704a61589fa0fcb70f.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes destToken, bytes message)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterFundsDepositedWithMessage(opts *bind.FilterOpts) (*AssetForwarderUpgradeableFundsDepositedWithMessageIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "FundsDepositedWithMessage")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableFundsDepositedWithMessageIterator{contract: _AssetForwarderUpgradeable.contract, event: "FundsDepositedWithMessage", logs: logs, sub: sub}, nil
}

// WatchFundsDepositedWithMessage is a free log subscription operation binding the contract event 0x3dbc28a2fa93575c89d951d683c45ddb951a2ecf6bc9b9704a61589fa0fcb70f.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes destToken, bytes message)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchFundsDepositedWithMessage(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableFundsDepositedWithMessage) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "FundsDepositedWithMessage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableFundsDepositedWithMessage)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "FundsDepositedWithMessage", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFundsDepositedWithMessage is a log parse operation binding the contract event 0x3dbc28a2fa93575c89d951d683c45ddb951a2ecf6bc9b9704a61589fa0fcb70f.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes destToken, bytes message)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseFundsDepositedWithMessage(log types.Log) (*AssetForwarderUpgradeableFundsDepositedWithMessage, error) {
	event := new(AssetForwarderUpgradeableFundsDepositedWithMessage)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "FundsDepositedWithMessage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableFundsPaidIterator is returned from FilterFundsPaid and is used to iterate over the raw logs and unpacked data for FundsPaid events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableFundsPaidIterator struct {
	Event *AssetForwarderUpgradeableFundsPaid // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableFundsPaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableFundsPaid)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableFundsPaid)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableFundsPaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableFundsPaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableFundsPaid represents a FundsPaid event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableFundsPaid struct {
	MessageHash [32]byte
	Forwarder   common.Address
	Nonce       *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFundsPaid is a free log retrieval operation binding the contract event 0x0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterFundsPaid(opts *bind.FilterOpts) (*AssetForwarderUpgradeableFundsPaidIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableFundsPaidIterator{contract: _AssetForwarderUpgradeable.contract, event: "FundsPaid", logs: logs, sub: sub}, nil
}

// WatchFundsPaid is a free log subscription operation binding the contract event 0x0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchFundsPaid(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableFundsPaid) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableFundsPaid)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "FundsPaid", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFundsPaid is a log parse operation binding the contract event 0x0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseFundsPaid(log types.Log) (*AssetForwarderUpgradeableFundsPaid, error) {
	event := new(AssetForwarderUpgradeableFundsPaid)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "FundsPaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableFundsPaidWithMessageIterator is returned from FilterFundsPaidWithMessage and is used to iterate over the raw logs and unpacked data for FundsPaidWithMessage events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableFundsPaidWithMessageIterator struct {
	Event *AssetForwarderUpgradeableFundsPaidWithMessage // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableFundsPaidWithMessageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableFundsPaidWithMessage)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableFundsPaidWithMessage)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableFundsPaidWithMessageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableFundsPaidWithMessageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableFundsPaidWithMessage represents a FundsPaidWithMessage event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableFundsPaidWithMessage struct {
	MessageHash [32]byte
	Forwarder   common.Address
	Nonce       *big.Int
	ExecFlag    bool
	ExecData    []byte
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFundsPaidWithMessage is a free log retrieval operation binding the contract event 0x21937deaa62558dad619c8d730a7d1d7ef41731fc194c32973511e1455cb37ad.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, bool execFlag, bytes execData)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterFundsPaidWithMessage(opts *bind.FilterOpts) (*AssetForwarderUpgradeableFundsPaidWithMessageIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "FundsPaidWithMessage")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableFundsPaidWithMessageIterator{contract: _AssetForwarderUpgradeable.contract, event: "FundsPaidWithMessage", logs: logs, sub: sub}, nil
}

// WatchFundsPaidWithMessage is a free log subscription operation binding the contract event 0x21937deaa62558dad619c8d730a7d1d7ef41731fc194c32973511e1455cb37ad.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, bool execFlag, bytes execData)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchFundsPaidWithMessage(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableFundsPaidWithMessage) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "FundsPaidWithMessage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableFundsPaidWithMessage)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "FundsPaidWithMessage", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFundsPaidWithMessage is a log parse operation binding the contract event 0x21937deaa62558dad619c8d730a7d1d7ef41731fc194c32973511e1455cb37ad.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, bool execFlag, bytes execData)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseFundsPaidWithMessage(log types.Log) (*AssetForwarderUpgradeableFundsPaidWithMessage, error) {
	event := new(AssetForwarderUpgradeableFundsPaidWithMessage)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "FundsPaidWithMessage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableInitializedIterator struct {
	Event *AssetForwarderUpgradeableInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableInitialized represents a Initialized event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterInitialized(opts *bind.FilterOpts) (*AssetForwarderUpgradeableInitializedIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableInitializedIterator{contract: _AssetForwarderUpgradeable.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableInitialized) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableInitialized)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseInitialized(log types.Log) (*AssetForwarderUpgradeableInitialized, error) {
	event := new(AssetForwarderUpgradeableInitialized)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeablePausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeablePausedIterator struct {
	Event *AssetForwarderUpgradeablePaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeablePausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeablePaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeablePaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeablePausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeablePausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeablePaused represents a Paused event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeablePaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterPaused(opts *bind.FilterOpts) (*AssetForwarderUpgradeablePausedIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeablePausedIterator{contract: _AssetForwarderUpgradeable.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeablePaused) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeablePaused)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "Paused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParsePaused(log types.Log) (*AssetForwarderUpgradeablePaused, error) {
	event := new(AssetForwarderUpgradeablePaused)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableRoleAdminChangedIterator struct {
	Event *AssetForwarderUpgradeableRoleAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableRoleAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableRoleAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableRoleAdminChanged represents a RoleAdminChanged event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*AssetForwarderUpgradeableRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableRoleAdminChangedIterator{contract: _AssetForwarderUpgradeable.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableRoleAdminChanged)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseRoleAdminChanged(log types.Log) (*AssetForwarderUpgradeableRoleAdminChanged, error) {
	event := new(AssetForwarderUpgradeableRoleAdminChanged)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableRoleGrantedIterator struct {
	Event *AssetForwarderUpgradeableRoleGranted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableRoleGranted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableRoleGranted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableRoleGranted represents a RoleGranted event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*AssetForwarderUpgradeableRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableRoleGrantedIterator{contract: _AssetForwarderUpgradeable.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableRoleGranted)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "RoleGranted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseRoleGranted(log types.Log) (*AssetForwarderUpgradeableRoleGranted, error) {
	event := new(AssetForwarderUpgradeableRoleGranted)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableRoleRevokedIterator struct {
	Event *AssetForwarderUpgradeableRoleRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableRoleRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableRoleRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableRoleRevoked represents a RoleRevoked event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*AssetForwarderUpgradeableRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableRoleRevokedIterator{contract: _AssetForwarderUpgradeable.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableRoleRevoked)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseRoleRevoked(log types.Log) (*AssetForwarderUpgradeableRoleRevoked, error) {
	event := new(AssetForwarderUpgradeableRoleRevoked)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableUnpausedIterator struct {
	Event *AssetForwarderUpgradeableUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableUnpaused represents a Unpaused event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterUnpaused(opts *bind.FilterOpts) (*AssetForwarderUpgradeableUnpausedIterator, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableUnpausedIterator{contract: _AssetForwarderUpgradeable.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableUnpaused) (event.Subscription, error) {

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableUnpaused)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "Unpaused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseUnpaused(log types.Log) (*AssetForwarderUpgradeableUnpaused, error) {
	event := new(AssetForwarderUpgradeableUnpaused)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUpgradeableUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableUpgradedIterator struct {
	Event *AssetForwarderUpgradeableUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AssetForwarderUpgradeableUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUpgradeableUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AssetForwarderUpgradeableUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AssetForwarderUpgradeableUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUpgradeableUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUpgradeableUpgraded represents a Upgraded event raised by the AssetForwarderUpgradeable contract.
type AssetForwarderUpgradeableUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*AssetForwarderUpgradeableUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUpgradeableUpgradedIterator{contract: _AssetForwarderUpgradeable.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *AssetForwarderUpgradeableUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _AssetForwarderUpgradeable.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUpgradeableUpgraded)
				if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "Upgraded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableFilterer) ParseUpgraded(log types.Log) (*AssetForwarderUpgradeableUpgraded, error) {
	event := new(AssetForwarderUpgradeableUpgraded)
	if err := _AssetForwarderUpgradeable.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
