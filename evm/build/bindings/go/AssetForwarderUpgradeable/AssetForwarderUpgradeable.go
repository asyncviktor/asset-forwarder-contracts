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
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MAX_TRANSFER_SIZE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MIN_GAS_THRESHHOLD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PAUSER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RESOURCE_SETTER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"communityPause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"depositNonce\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"executeRecord\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"gatewayContract\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"iDeposit\",\"inputs\":[{\"name\":\"depositData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.DepositData\",\"components\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"refundRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"destToken\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iDepositInfoUpdate\",\"inputs\":[{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"initiatewithdrawal\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iDepositMessage\",\"inputs\":[{\"name\":\"depositData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.DepositData\",\"components\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"refundRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"destToken\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"message\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iReceive\",\"inputs\":[{\"name\":\"requestSender\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"packet\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"iRelay\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.RelayData\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iRelayBatched\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple[]\",\"internalType\":\"structIAssetForwarder.RelayData[]\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iRelayMessage\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.RelayDataMessage\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"message\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iRelayMessageBatched\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple[]\",\"internalType\":\"structIAssetForwarder.RelayDataMessage[]\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"message\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_wrappedNativeTokenAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_gatewayContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"_minGasThreshhold\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_depositNonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isCommunityPauseEnabled\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pauseStakeAmountMax\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pauseStakeAmountMin\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"rescue\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"routerMiddlewareBase\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"toggleCommunityPause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"totalStakedAmount\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"update\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_gatewayContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"minPauseStakeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxPauseStakeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeTo\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"withdrawStakeAmount\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"wrappedNativeToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIWETH\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"AdminChanged\",\"inputs\":[{\"name\":\"previousAdmin\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"newAdmin\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"BeaconUpgraded\",\"inputs\":[{\"name\":\"beacon\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CommunityPaused\",\"inputs\":[{\"name\":\"pauser\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"stakedAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"DepositInfoUpdate\",\"inputs\":[{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"eventNonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"initiatewithdrawal\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsDeposited\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"destToken\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsDepositedWithMessage\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"destToken\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"message\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsPaid\",\"inputs\":[{\"name\":\"messageHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"forwarder\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsPaidWithMessage\",\"inputs\":[{\"name\":\"messageHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"forwarder\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"execFlag\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"execData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AmountTooLarge\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAmount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidFee\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidGateway\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRefundData\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRequestSender\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MessageAlreadyExecuted\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MessageExcecutionFailedWithLowGas\",\"inputs\":[]}]",
	Bin: "0x60a0604052306080523480156200001557600080fd5b506200002062000026565b620000e7565b600054610100900460ff1615620000935760405162461bcd60e51b815260206004820152602760248201527f496e697469616c697a61626c653a20636f6e747261637420697320696e697469604482015266616c697a696e6760c81b606482015260840160405180910390fd5b60005460ff90811614620000e5576000805460ff191660ff9081179091556040519081527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b565b60805161564d6200011f600039600081816116570152818161170701528181611893015281816119430152611a88015261564d6000f3fe6080604052600436106102bb5760003560e01c80637a4e4ecf1161016e578063d547741f116100cb578063eb0cde1d1161007f578063f452ed4d11610064578063f452ed4d14610747578063f627df941461075a578063fd5ad37c1461076f57600080fd5b8063eb0cde1d14610702578063f215f1481461073057600080fd5b8063db618e2a116100b0578063db618e2a14610694578063ddd224f1146106c8578063de35f5cb146106eb57600080fd5b8063d547741f14610640578063d9dc86941461066057600080fd5b8063a7fc068c11610122578063b19941a911610107578063b19941a9146105ff578063c44e947e14610616578063cc2205ea1461062d57600080fd5b8063a7fc068c146105cc578063ad7c17ee146105ec57600080fd5b80638a27fecb116101535780638a27fecb1461054f57806391d1485414610564578063a217fddf146105b757600080fd5b80637a4e4ecf1461051a5780638456cb591461053a57600080fd5b80634463182f1161021c5780635ac62700116101d057806364778c1f116101b557806364778c1f146104ec5780636696821b146104ff5780636fb003da1461050757600080fd5b80635ac62700146104b45780635c975abb146104d457600080fd5b80634f1ef286116102015780634f1ef2861461047557806352d1902d14610488578063567e98f91461049d57600080fd5b80634463182f146104435780634b7b94761461045e57600080fd5b8063248a9ca31161027357806336568abe1161025857806336568abe146103ee5780633659cfe61461040e5780633f4ba83a1461042e57600080fd5b8063248a9ca3146103905780632f2ff15d146103ce57600080fd5b806311a4c778116102a457806311a4c7781461030a57806317fcb39b1461031d5780631aa6485a1461037057600080fd5b806301ffc9a7146102c05780630421caf0146102f5575b600080fd5b3480156102cc57600080fd5b506102e06102db36600461474b565b6107a0565b60405190151581526020015b60405180910390f35b610308610303366004614950565b610839565b005b610308610318366004614a9c565b610a72565b34801561032957600080fd5b5061015f5461034b9073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff90911681526020016102ec565b34801561037c57600080fd5b5061030861038b366004614b9b565b61113c565b34801561039c57600080fd5b506103c06103ab366004614c30565b60009081526097602052604090206001015490565b6040519081526020016102ec565b3480156103da57600080fd5b506103086103e9366004614c49565b61155e565b3480156103fa57600080fd5b50610308610409366004614c49565b611588565b34801561041a57600080fd5b50610308610429366004614c79565b611640565b34801561043a57600080fd5b50610308611842565b34801561044f57600080fd5b50610168546102e09060ff1681565b34801561046a57600080fd5b506103c06101645481565b610308610483366004614c96565b61187c565b34801561049457600080fd5b506103c0611a6e565b3480156104a957600080fd5b506103c06101675481565b3480156104c057600080fd5b506103086104cf366004614ce6565b611b5a565b3480156104e057600080fd5b5060335460ff166102e0565b6103086104fa366004614dd7565b611cd0565b610308611fdb565b610308610515366004614df3565b61219f565b34801561052657600080fd5b50610308610535366004614e28565b6125ed565b34801561054657600080fd5b5061030861278f565b34801561055b57600080fd5b506103086127c9565b34801561057057600080fd5b506102e061057f366004614c49565b600091825260976020908152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b3480156105c357600080fd5b506103c0600081565b3480156105d857600080fd5b506103086105e7366004614e54565b6128a7565b6103086105fa366004614ed6565b612b47565b34801561060b57600080fd5b506103c06101655481565b34801561062257600080fd5b506103c06101605481565b61030861063b366004614f20565b612df1565b34801561064c57600080fd5b5061030861065b366004614c49565b6131fc565b34801561066c57600080fd5b506103c07f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b3480156106a057600080fd5b506103c07f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b3480156106d457600080fd5b506103c06ec097ce7bc90715b34b9f100000000081565b3480156106f757600080fd5b506103c06101625481565b34801561070e57600080fd5b506101615461034b9073ffffffffffffffffffffffffffffffffffffffff1681565b34801561073c57600080fd5b506103c06101665481565b610308610755366004614fba565b613221565b34801561076657600080fd5b50610308613453565b34801561077b57600080fd5b506102e061078a366004614c30565b6101636020526000908152604090205460ff1681565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b00000000000000000000000000000000000000000000000000000000148061083357507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b610841613492565b610849613507565b6ec097ce7bc90715b34b9f100000000084602001511115610896576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6108cd846060015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b156109b8573484602001511461090f576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61015f60009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561097a57600080fd5b505af115801561098e573d6000803e3d6000fd5b505061015f5473ffffffffffffffffffffffffffffffffffffffff166060880152506109ed915050565b6109ed33308660200151876060015173ffffffffffffffffffffffffffffffffffffffff16613576909392919063ffffffff16565b7f3dbc28a2fa93575c89d951d683c45ddb951a2ecf6bc9b9704a61589fa0fcb70f846000015185602001518660a00151876040015161016260008154610a329061505f565b918290555060608a015160808b0151604051610a59979695949392918b918d908c90615105565b60405180910390a1610a6c600161012d55565b50505050565b610a7a613492565b610a82613507565b8051600090815b818110156110c5576ec097ce7bc90715b34b9f1000000000848281518110610ab357610ab3615197565b6020026020010151600001511115610af7576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6000848281518110610b0b57610b0b615197565b602002602001015160000151858381518110610b2957610b29615197565b602002602001015160200151868481518110610b4757610b47615197565b602002602001015160400151878581518110610b6557610b65615197565b602002602001015160600151888681518110610b8357610b83615197565b602002602001015160800151308a8881518110610ba257610ba2615197565b602002602001015160a00151604051602001610bc497969594939291906151c6565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016390935291205490915060ff1615610c1957506110b3565b60008181526101636020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790558451610ca490869084908110610c6957610c69615197565b60200260200101516060015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b15610d375734858381518110610cbc57610cbc615197565b60200260200101516000015185610cd39190615226565b1115610d0b576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b848281518110610d1d57610d1d615197565b60200260200101516000015184610d349190615226565b93505b610d4c858381518110610c6957610c69615197565b15610e03576000858381518110610d6557610d65615197565b60200260200101516080015173ffffffffffffffffffffffffffffffffffffffff16868481518110610d9957610d99615197565b602090810291909101015151604051600081818185875af1925050503d8060008114610de1576040519150601f19603f3d011682016040523d82523d6000602084013e610de6565b606091505b5090915050600181151514610dfd57610dfd615239565b50610e87565b610e8733868481518110610e1957610e19615197565b602002602001015160800151878581518110610e3757610e37615197565b602002602001015160000151888681518110610e5557610e55615197565b60200260200101516060015173ffffffffffffffffffffffffffffffffffffffff16613576909392919063ffffffff16565b60606000610eb2878581518110610ea057610ea0615197565b6020026020010151608001513b151590565b8015610edc57506000878581518110610ecd57610ecd615197565b602002602001015160a0015151115b1561105c57868481518110610ef357610ef3615197565b60200260200101516080015173ffffffffffffffffffffffffffffffffffffffff165a63d00a2d5f60e01b898781518110610f3057610f30615197565b6020026020010151606001518a8881518110610f4e57610f4e615197565b6020026020010151600001518b8981518110610f6c57610f6c615197565b602002602001015160a00151604051602401610f8a93929190615268565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090941693909317909252905161101391906152a6565b60006040518083038160008787f1925050503d8060008114611051576040519150601f19603f3d011682016040523d82523d6000602084013e611056565b606091505b50925090505b7f21937deaa62558dad619c8d730a7d1d7ef41731fc194c32973511e1455cb37ad83336101626000815461108f9061505f565b91829055506040516110a793929190869088906152c2565b60405180910390a15050505b806110bd8161505f565b915050610a89565b508134111561112c576000336110db8434615305565b604051600081818185875af1925050503d8060008114611117576040519150601f19603f3d011682016040523d82523d6000602084013e61111c565b606091505b505090508061112a57600080fd5b505b5050611139600161012d55565b50565b6101615473ffffffffffffffffffffffffffffffffffffffff16331461118e576040517ffc9dfe8500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b848460405161119e929190615318565b604051809103902061016054146111e1576040517f23dfe1fb00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6000806000858060200190518101906111fa919061538e565b92509250925060008251905081518114611240576040517f94809d2700000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60005b818110156115525761129784828151811061126057611260615197565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b6114b25773a614f803b6fd780986a42c78ec9c7f77e6ded13c73ffffffffffffffffffffffffffffffffffffffff168482815181106112d8576112d8615197565b602002602001015173ffffffffffffffffffffffffffffffffffffffff160361145057600084828151811061130f5761130f615197565b602002602001015173ffffffffffffffffffffffffffffffffffffffff168685848151811061134057611340615197565b602090810291909101015160405173ffffffffffffffffffffffffffffffffffffffff90921660248301526044820152606401604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb00000000000000000000000000000000000000000000000000000000179052516113f491906152a6565b6000604051808303816000865af19150503d8060008114611431576040519150601f19603f3d011682016040523d82523d6000602084013e611436565b606091505b509091505060018115151461144a57600080fd5b50611540565b6114ad8584838151811061146657611466615197565b602002602001015186848151811061148057611480615197565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1661365a9092919063ffffffff16565b611540565b60008573ffffffffffffffffffffffffffffffffffffffff168483815181106114dd576114dd615197565b602002602001015160405160006040518083038185875af1925050503d8060008114611525576040519150601f19603f3d011682016040523d82523d6000602084013e61152a565b606091505b509091505060018115151461153e57600080fd5b505b8061154a8161505f565b915050611243565b50505050505050505050565b600082815260976020526040902060010154611579816136b0565b61158383836136ba565b505050565b73ffffffffffffffffffffffffffffffffffffffff81163314611632576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b61163c82826137ae565b5050565b73ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000163003611705576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f64656c656761746563616c6c00000000000000000000000000000000000000006064820152608401611629565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1661177a7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc5473ffffffffffffffffffffffffffffffffffffffff1690565b73ffffffffffffffffffffffffffffffffffffffff161461181d576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f6163746976652070726f787900000000000000000000000000000000000000006064820152608401611629565b61182681613869565b6040805160008082526020820190925261113991839190613874565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c61186c816136b0565b611874613a73565b611139613adf565b73ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000163003611941576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f64656c656761746563616c6c00000000000000000000000000000000000000006064820152608401611629565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff166119b67f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc5473ffffffffffffffffffffffffffffffffffffffff1690565b73ffffffffffffffffffffffffffffffffffffffff1614611a59576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f6163746976652070726f787900000000000000000000000000000000000000006064820152608401611629565b611a6282613869565b61163c82826001613874565b60003073ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000001614611b35576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152603860248201527f555550535570677261646561626c653a206d757374206e6f742062652063616c60448201527f6c6564207468726f7567682064656c656761746563616c6c00000000000000006064820152608401611629565b507f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc90565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078611b84816136b0565b86600103611bd25761016180547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff8816179055611cc7565b86600203611bfc578484604051611bea929190615318565b60405190819003902061016055611cc7565b86600303611cc75781831115611cba576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152604560248201527f6d696e50617573655374616b65416d6f756e74206d757374206265206c65737360448201527f207468616e206f7220657175616c20746f206d617850617573655374616b654160648201527f6d6f756e74000000000000000000000000000000000000000000000000000000608482015260a401611629565b6101658390556101668290555b50505050505050565b611cd8613492565b611ce0613507565b80516ec097ce7bc90715b34b9f10000000001015611d2a576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b80516020808301516040808501516060808701516080808901518551978801989098529386019490945284015273ffffffffffffffffffffffffffffffffffffffff9182169083015290911660a08201523060c082015260009060e001604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016390935291205490915060ff1615611e08576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008181526101636020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556060820151611e789073ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b15611f335781513414611eb7576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6080820151825160405160009273ffffffffffffffffffffffffffffffffffffffff1691908381818185875af1925050503d8060008114611f14576040519150601f19603f3d011682016040523d82523d6000602084013e611f19565b606091505b5090915050600181151514611f2d57600080fd5b50611f64565b608082015182516060840151611f649273ffffffffffffffffffffffffffffffffffffffff90911691339190613576565b7f0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464813361016260008154611f979061505f565b91829055506040805193845273ffffffffffffffffffffffffffffffffffffffff90921660208401529082015260600160405180910390a150611139600161012d55565b611fe3613507565b6101685460ff16612050576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601b60248201527f436f6d6d756e6974792070617573652069732064697361626c656400000000006044820152606401611629565b610165541580159061206457506101665415155b6120ca576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601660248201527f536574205374616b6520416d6f756e742052616e6765000000000000000000006044820152606401611629565b6101655434101580156120e05750610166543411155b612146576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601960248201527f5374616b6520616d6f756e74206f7574206f662072616e6765000000000000006044820152606401611629565b600034610167546121579190615226565b6101678190559050612167613b5c565b60405134815233907f9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d9060200160405180910390a250565b6121a7613492565b6121af613507565b80516ec097ce7bc90715b34b9f100000000010156121f9576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b80516020808301516040808501516060860151608087015160a0880151935160009761222c9790969530929091016151c6565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016390935291205490915060ff16156122ad576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008181526101636020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055606082015161231d9073ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b156123d8578151341461235c576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6080820151825160405160009273ffffffffffffffffffffffffffffffffffffffff1691908381818185875af1925050503d80600081146123b9576040519150601f19603f3d011682016040523d82523d6000602084013e6123be565b606091505b50909150506001811515146123d257600080fd5b50612409565b6080820151825160608401516124099273ffffffffffffffffffffffffffffffffffffffff90911691339190613576565b6060600061241b84608001513b151590565b801561242c575060008460a0015151115b1561258c57836080015173ffffffffffffffffffffffffffffffffffffffff1663d00a2d5f60e01b856060015186600001518760a0015160405160240161247593929190615268565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff000000000000000000000000000000000000000000000000000000009094169390931790925290516124fe91906152a6565b6000604051808303816000865af19150503d806000811461253b576040519150601f19603f3d011682016040523d82523d6000602084013e612540565b606091505b5092509050801580156125555750610164545a105b1561258c576040517f9e82ca7900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f21937deaa62558dad619c8d730a7d1d7ef41731fc194c32973511e1455cb37ad8333610162600081546125bf9061505f565b91829055506040516125d793929190869088906152c2565b60405180910390a1505050611139600161012d55565b60006125f8816136b0565b612600613492565b73eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff84160361269257604051600090339084908381818185875af1925050503d8060008114612673576040519150601f19603f3d011682016040523d82523d6000602084013e612678565b606091505b509091505060018115151461268c57600080fd5b50612784565b6040513360248201526044810183905273ffffffffffffffffffffffffffffffffffffffff841690606401604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb000000000000000000000000000000000000000000000000000000001790525161273e91906152a6565b6000604051808303816000865af19150503d806000811461277b576040519150601f19603f3d011682016040523d82523d6000602084013e612780565b606091505b5050505b611583600161012d55565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c6127b9816136b0565b6127c1613507565b611139613b5c565b60006127d4816136b0565b61016754471015612841576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601260248201527f496e73756666696369656e742066756e647300000000000000000000000000006044820152606401611629565b6101678054600091829055604051909190339083908381818185875af1925050503d806000811461288e576040519150601f19603f3d011682016040523d82523d6000602084013e612893565b606091505b509091505060018115151461158357600080fd5b600054610100900460ff16158080156128c75750600054600160ff909116105b806128e15750303b1580156128e1575060005460ff166001145b61296d576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602e60248201527f496e697469616c697a61626c653a20636f6e747261637420697320616c72656160448201527f647920696e697469616c697a65640000000000000000000000000000000000006064820152608401611629565b600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016600117905580156129cb57600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790555b6129d3613bb7565b6129db613c56565b6129e3613ced565b61015f805473ffffffffffffffffffffffffffffffffffffffff8089167fffffffffffffffffffffffff0000000000000000000000000000000000000000928316179092556101618054928816929091169190911790558351602085012061016055610164839055612a566000336136ba565b612a807f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078336136ba565b612aaa7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c336136ba565b61016282905561016880547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790558015612b3f57600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff169055604051600181527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b505050505050565b612b4f613492565b612b57613507565b8015612bee573415612b6857600080fd5b7f86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b18460008461016260008154612b9d9061505f565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152600160808201523360a082015260c00160405180910390a1612de6565b6ec097ce7bc90715b34b9f1000000000831115612c37576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b73eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff851603612d4757348314612ca1576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61015f60009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b158015612d0c57600080fd5b505af1158015612d20573d6000803e3d6000fd5b505061015f5473ffffffffffffffffffffffffffffffffffffffff169650612d6992505050565b612d6973ffffffffffffffffffffffffffffffffffffffff8516333086613576565b7f86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b184848461016260008154612d9d9061505f565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152600060808201523360a082015260c001610a59565b610a6c600161012d55565b612df9613492565b612e01613507565b8051600090815b818110156110c5576ec097ce7bc90715b34b9f1000000000848281518110612e3257612e32615197565b6020026020010151600001511115612e76576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6000848281518110612e8a57612e8a615197565b602002602001015160000151858381518110612ea857612ea8615197565b602002602001015160200151868481518110612ec657612ec6615197565b602002602001015160400151878581518110612ee457612ee4615197565b602002602001015160600151888681518110612f0257612f02615197565b60200260200101516080015130604051602001612f63969594939291909586526020860194909452604085019290925273ffffffffffffffffffffffffffffffffffffffff908116606085015290811660808401521660a082015260c00190565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016390935291205490915060ff1615612fb857506131ea565b60008181526101636020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055845161300890869084908110610c6957610c69615197565b1561309b573485838151811061302057613020615197565b602002602001015160000151856130379190615226565b111561306f576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b84828151811061308157613081615197565b602002602001015160000151846130989190615226565b93505b6130b0858381518110610c6957610c69615197565b156131675760008583815181106130c9576130c9615197565b60200260200101516080015173ffffffffffffffffffffffffffffffffffffffff168684815181106130fd576130fd615197565b602090810291909101015151604051600081818185875af1925050503d8060008114613145576040519150601f19603f3d011682016040523d82523d6000602084013e61314a565b606091505b509091505060018115151461316157613161615239565b5061317d565b61317d33868481518110610e1957610e19615197565b7f0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a80044648133610162600081546131b09061505f565b91829055506040805193845273ffffffffffffffffffffffffffffffffffffffff90921660208401529082015260600160405180910390a1505b806131f48161505f565b915050612e08565b600082815260976020526040902060010154613217816136b0565b61158383836137ae565b613229613492565b613231613507565b6ec097ce7bc90715b34b9f10000000008360200151111561327e576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6132b5836060015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b156133a057348360200151146132f7576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61015f60009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561336257600080fd5b505af1158015613376573d6000803e3d6000fd5b505061015f5473ffffffffffffffffffffffffffffffffffffffff166060870152506133d5915050565b6133d533308560200151866060015173ffffffffffffffffffffffffffffffffffffffff16613576909392919063ffffffff16565b7f6f223106c8e3df857d691613d18d1478cc7c629a1fdf16c7b461d36729fcc7ad836000015184602001518560a0015186604001516101626000815461341a9061505f565b9182905550606089015160808a015160405161344097969594939291908a908c9061545d565b60405180910390a1611583600161012d55565b600061345e816136b0565b5061016880547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00811660ff90911615179055565b600261012d54036134ff576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c006044820152606401611629565b600261012d55565b60335460ff1615613574576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a20706175736564000000000000000000000000000000006044820152606401611629565b565b60405173ffffffffffffffffffffffffffffffffffffffff80851660248301528316604482015260648101829052610a6c9085907f23b872dd00000000000000000000000000000000000000000000000000000000906084015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090931692909217909152613d8c565b600161012d55565b60405173ffffffffffffffffffffffffffffffffffffffff83166024820152604481018290526115839084907fa9059cbb00000000000000000000000000000000000000000000000000000000906064016135d0565b6111398133613e9b565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1661163c57600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556137503390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff161561163c57600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b600061163c816136b0565b7f4910fdfa16fed3260ed0e7147f7cc6da11a60208b5b9406d12a635614ffd91435460ff16156138a75761158383613f55565b8273ffffffffffffffffffffffffffffffffffffffff166352d1902d6040518163ffffffff1660e01b8152600401602060405180830381865afa92505050801561392c575060408051601f3d9081017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0168201909252613929918101906154da565b60015b6139b8576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602e60248201527f45524331393637557067726164653a206e657720696d706c656d656e7461746960448201527f6f6e206973206e6f7420555550530000000000000000000000000000000000006064820152608401611629565b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc8114613a67576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602960248201527f45524331393637557067726164653a20756e737570706f727465642070726f7860448201527f6961626c655555494400000000000000000000000000000000000000000000006064820152608401611629565b5061158383838361405f565b60335460ff16613574576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601460248201527f5061757361626c653a206e6f74207061757365640000000000000000000000006044820152606401611629565b613ae7613a73565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b613b64613507565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258613b323390565b600054610100900460ff16613c4e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401611629565b613574614084565b600054610100900460ff16613574576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401611629565b600054610100900460ff16613d84576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401611629565b61357461411b565b6000613dee826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff166141dc9092919063ffffffff16565b9050805160001480613e0f575080806020019051810190613e0f91906154f3565b611583576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f742073756363656564000000000000000000000000000000000000000000006064820152608401611629565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1661163c57613edb816141f3565b613ee6836020614212565b604051602001613ef7929190615510565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a000000000000000000000000000000000000000000000000000000000825261162991600401615591565b73ffffffffffffffffffffffffffffffffffffffff81163b613ff9576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602d60248201527f455243313936373a206e657720696d706c656d656e746174696f6e206973206e60448201527f6f74206120636f6e7472616374000000000000000000000000000000000000006064820152608401611629565b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc80547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff92909216919091179055565b6140688361445c565b6000825111806140755750805b1561158357610a6c83836144a9565b600054610100900460ff16613652576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401611629565b600054610100900460ff166141b2576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401611629565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b60606141eb84846000856144ce565b949350505050565b606061083373ffffffffffffffffffffffffffffffffffffffff831660145b606060006142218360026155a4565b61422c906002615226565b67ffffffffffffffff8111156142445761424461478d565b6040519080825280601f01601f19166020018201604052801561426e576020820181803683370190505b5090507f3000000000000000000000000000000000000000000000000000000000000000816000815181106142a5576142a5615197565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f78000000000000000000000000000000000000000000000000000000000000008160018151811061430857614308615197565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060006143448460026155a4565b61434f906001615226565b90505b60018111156143ec577f303132333435363738396162636465660000000000000000000000000000000085600f166010811061439057614390615197565b1a60f81b8282815181106143a6576143a6615197565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c936143e5816155bb565b9050614352565b508315614455576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e746044820152606401611629565b9392505050565b61446581613f55565b60405173ffffffffffffffffffffffffffffffffffffffff8216907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b90600090a250565b606061445583836040518060600160405280602781526020016155f1602791396145e7565b606082471015614560576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c00000000000000000000000000000000000000000000000000006064820152608401611629565b6000808673ffffffffffffffffffffffffffffffffffffffff16858760405161458991906152a6565b60006040518083038185875af1925050503d80600081146145c6576040519150601f19603f3d011682016040523d82523d6000602084013e6145cb565b606091505b50915091506145dc8783838761466c565b979650505050505050565b60606000808573ffffffffffffffffffffffffffffffffffffffff168560405161461191906152a6565b600060405180830381855af49150503d806000811461464c576040519150601f19603f3d011682016040523d82523d6000602084013e614651565b606091505b50915091506146628683838761466c565b9695505050505050565b606083156147025782516000036146fb5773ffffffffffffffffffffffffffffffffffffffff85163b6146fb576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e74726163740000006044820152606401611629565b50816141eb565b6141eb83838151156147175781518083602001fd5b806040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016116299190615591565b60006020828403121561475d57600080fd5b81357fffffffff000000000000000000000000000000000000000000000000000000008116811461445557600080fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b60405160c0810167ffffffffffffffff811182821017156147df576147df61478d565b60405290565b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff8111828210171561482c5761482c61478d565b604052919050565b73ffffffffffffffffffffffffffffffffffffffff8116811461113957600080fd5b600060c0828403121561486857600080fd5b6148706147bc565b9050813581526020820135602082015260408201356040820152606082013561489881614834565b606082015260808201356148ab81614834565b8060808301525060a082013560a082015292915050565b600082601f8301126148d357600080fd5b813567ffffffffffffffff8111156148ed576148ed61478d565b61491e60207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f840116016147e5565b81815284602083860101111561493357600080fd5b816020850160208301376000918101602001919091529392505050565b600080600080610120858703121561496757600080fd5b6149718686614856565b935060c085013567ffffffffffffffff8082111561498e57600080fd5b61499a888389016148c2565b945060e08701359150808211156149b057600080fd5b6149bc888389016148c2565b93506101008701359150808211156149d357600080fd5b506149e0878288016148c2565b91505092959194509250565b600067ffffffffffffffff821115614a0657614a0661478d565b5060051b60200190565b600060c08284031215614a2257600080fd5b614a2a6147bc565b90508135815260208201356020820152604082013560408201526060820135614a5281614834565b60608201526080820135614a6581614834565b608082015260a082013567ffffffffffffffff811115614a8457600080fd5b614a90848285016148c2565b60a08301525092915050565b60006020808385031215614aaf57600080fd5b823567ffffffffffffffff80821115614ac757600080fd5b818501915085601f830112614adb57600080fd5b8135614aee614ae9826149ec565b6147e5565b81815260059190911b83018401908481019088831115614b0d57600080fd5b8585015b83811015614b4557803585811115614b295760008081fd5b614b378b89838a0101614a10565b845250918601918601614b11565b5098975050505050505050565b60008083601f840112614b6457600080fd5b50813567ffffffffffffffff811115614b7c57600080fd5b602083019150836020828501011115614b9457600080fd5b9250929050565b600080600080600060608688031215614bb357600080fd5b853567ffffffffffffffff80821115614bcb57600080fd5b614bd789838a01614b52565b90975095506020880135915080821115614bf057600080fd5b614bfc89838a016148c2565b94506040880135915080821115614c1257600080fd5b50614c1f88828901614b52565b969995985093965092949392505050565b600060208284031215614c4257600080fd5b5035919050565b60008060408385031215614c5c57600080fd5b823591506020830135614c6e81614834565b809150509250929050565b600060208284031215614c8b57600080fd5b813561445581614834565b60008060408385031215614ca957600080fd5b8235614cb481614834565b9150602083013567ffffffffffffffff811115614cd057600080fd5b614cdc858286016148c2565b9150509250929050565b60008060008060008060a08789031215614cff57600080fd5b863595506020870135614d1181614834565b9450604087013567ffffffffffffffff811115614d2d57600080fd5b614d3989828a01614b52565b979a9699509760608101359660809091013595509350505050565b600060a08284031215614d6657600080fd5b60405160a0810181811067ffffffffffffffff82111715614d8957614d8961478d565b80604052508091508235815260208301356020820152604083013560408201526060830135614db781614834565b60608201526080830135614dca81614834565b6080919091015292915050565b600060a08284031215614de957600080fd5b6144558383614d54565b600060208284031215614e0557600080fd5b813567ffffffffffffffff811115614e1c57600080fd5b6141eb84828501614a10565b60008060408385031215614e3b57600080fd5b8235614e4681614834565b946020939093013593505050565b600080600080600060a08688031215614e6c57600080fd5b8535614e7781614834565b94506020860135614e8781614834565b9350604086013567ffffffffffffffff811115614ea357600080fd5b614eaf888289016148c2565b9598949750949560608101359550608001359392505050565b801515811461113957600080fd5b60008060008060808587031215614eec57600080fd5b8435614ef781614834565b935060208501359250604085013591506060850135614f1581614ec8565b939692955090935050565b60006020808385031215614f3357600080fd5b823567ffffffffffffffff811115614f4a57600080fd5b8301601f81018513614f5b57600080fd5b8035614f69614ae9826149ec565b81815260a09182028301840191848201919088841115614f8857600080fd5b938501935b83851015614fae57614f9f8986614d54565b83529384019391850191614f8d565b50979650505050505050565b60008060006101008486031215614fd057600080fd5b614fda8585614856565b925060c084013567ffffffffffffffff80821115614ff757600080fd5b615003878388016148c2565b935060e086013591508082111561501957600080fd5b50615026868287016148c2565b9150509250925092565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff820361509057615090615030565b5060010190565b60005b838110156150b257818101518382015260200161509a565b50506000910152565b600081518084526150d3816020860160208601615097565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b60006101408c83528b60208401528a604084015289606084015288608084015273ffffffffffffffffffffffffffffffffffffffff80891660a08501528160c0850152615154828501896150bb565b90871660e0850152838103610100850152905061517181866150bb565b905082810361012084015261518681856150bb565b9d9c50505050505050505050505050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b878152866020820152856040820152600073ffffffffffffffffffffffffffffffffffffffff8087166060840152808616608084015280851660a08401525060e060c083015261521960e08301846150bb565b9998505050505050505050565b8082018082111561083357610833615030565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052600160045260246000fd5b73ffffffffffffffffffffffffffffffffffffffff8416815282602082015260606040820152600061529d60608301846150bb565b95945050505050565b600082516152b8818460208701615097565b9190910192915050565b85815273ffffffffffffffffffffffffffffffffffffffff85166020820152836040820152821515606082015260a0608082015260006145dc60a08301846150bb565b8181038181111561083357610833615030565b8183823760009101908152919050565b600082601f83011261533957600080fd5b81516020615349614ae9836149ec565b82815260059290921b8401810191818101908684111561536857600080fd5b8286015b84811015615383578051835291830191830161536c565b509695505050505050565b6000806000606084860312156153a357600080fd5b83516153ae81614834565b8093505060208085015167ffffffffffffffff808211156153ce57600080fd5b818701915087601f8301126153e257600080fd5b81516153f0614ae9826149ec565b81815260059190911b8301840190848101908a83111561540f57600080fd5b938501935b8285101561543657845161542781614834565b82529385019390850190615414565b60408a0151909750945050508083111561544f57600080fd5b505061502686828701615328565b60006101208b83528a602084015289604084015288606084015287608084015273ffffffffffffffffffffffffffffffffffffffff80881660a085015280871660c0850152508060e08401526154b5818401866150bb565b90508281036101008401526154ca81856150bb565b9c9b505050505050505050505050565b6000602082840312156154ec57600080fd5b5051919050565b60006020828403121561550557600080fd5b815161445581614ec8565b7f416363657373436f6e74726f6c3a206163636f756e7420000000000000000000815260008351615548816017850160208801615097565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351615585816028840160208801615097565b01602801949350505050565b60208152600061445560208301846150bb565b808202811582820484141761083357610833615030565b6000816155ca576155ca615030565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fe416464726573733a206c6f772d6c6576656c2064656c65676174652063616c6c206661696c6564a2646970667358221220da93328dbae58fae408b814918f9374eb387395d683bf5649a0bbea0534de7f764736f6c63430008140033",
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

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCaller) WrappedNativeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AssetForwarderUpgradeable.contract.Call(opts, &out, "wrappedNativeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) WrappedNativeToken() (common.Address, error) {
	return _AssetForwarderUpgradeable.Contract.WrappedNativeToken(&_AssetForwarderUpgradeable.CallOpts)
}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableCallerSession) WrappedNativeToken() (common.Address, error) {
	return _AssetForwarderUpgradeable.Contract.WrappedNativeToken(&_AssetForwarderUpgradeable.CallOpts)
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

// Initialize is a paid mutator transaction binding the contract method 0xa7fc068c.
//
// Solidity: function initialize(address _wrappedNativeTokenAddress, address _gatewayContract, bytes _routerMiddlewareBase, uint256 _minGasThreshhold, uint256 _depositNonce) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) Initialize(opts *bind.TransactOpts, _wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _routerMiddlewareBase []byte, _minGasThreshhold *big.Int, _depositNonce *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "initialize", _wrappedNativeTokenAddress, _gatewayContract, _routerMiddlewareBase, _minGasThreshhold, _depositNonce)
}

// Initialize is a paid mutator transaction binding the contract method 0xa7fc068c.
//
// Solidity: function initialize(address _wrappedNativeTokenAddress, address _gatewayContract, bytes _routerMiddlewareBase, uint256 _minGasThreshhold, uint256 _depositNonce) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Initialize(_wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _routerMiddlewareBase []byte, _minGasThreshhold *big.Int, _depositNonce *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Initialize(&_AssetForwarderUpgradeable.TransactOpts, _wrappedNativeTokenAddress, _gatewayContract, _routerMiddlewareBase, _minGasThreshhold, _depositNonce)
}

// Initialize is a paid mutator transaction binding the contract method 0xa7fc068c.
//
// Solidity: function initialize(address _wrappedNativeTokenAddress, address _gatewayContract, bytes _routerMiddlewareBase, uint256 _minGasThreshhold, uint256 _depositNonce) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) Initialize(_wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _routerMiddlewareBase []byte, _minGasThreshhold *big.Int, _depositNonce *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Initialize(&_AssetForwarderUpgradeable.TransactOpts, _wrappedNativeTokenAddress, _gatewayContract, _routerMiddlewareBase, _minGasThreshhold, _depositNonce)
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
