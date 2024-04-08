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
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MAX_TRANSFER_SIZE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"MIN_GAS_THRESHHOLD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PAUSER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RESOURCE_SETTER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"communityPause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"depositNonce\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"executeRecord\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"gatewayContract\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"iDeposit\",\"inputs\":[{\"name\":\"depositData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.DepositData\",\"components\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"refundRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"destToken\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iDepositInfoUpdate\",\"inputs\":[{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"initiatewithdrawal\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iDepositMessage\",\"inputs\":[{\"name\":\"depositData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.DepositData\",\"components\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"refundRecipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"name\":\"destToken\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"message\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iReceive\",\"inputs\":[{\"name\":\"requestSender\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"packet\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"iRelay\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.RelayData\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"iRelayMessage\",\"inputs\":[{\"name\":\"relayData\",\"type\":\"tuple\",\"internalType\":\"structIAssetForwarder.RelayDataMessage\",\"components\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"srcChainId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"message\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_wrappedNativeTokenAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_gatewayContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"_minGasThreshhold\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isCommunityPauseEnabled\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"multicall\",\"inputs\":[{\"name\":\"data\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"}],\"outputs\":[{\"name\":\"results\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pauseStakeAmountMax\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pauseStakeAmountMin\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"rescue\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"routerMiddlewareBase\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"toggleCommunityPause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"totalStakedAmount\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"update\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_gatewayContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"minPauseStakeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"maxPauseStakeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeTo\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"withdrawStakeAmount\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"wrappedNativeToken\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIWETH\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"AdminChanged\",\"inputs\":[{\"name\":\"previousAdmin\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"newAdmin\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"BeaconUpgraded\",\"inputs\":[{\"name\":\"beacon\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CommunityPaused\",\"inputs\":[{\"name\":\"pauser\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"stakedAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"DepositInfoUpdate\",\"inputs\":[{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"eventNonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"initiatewithdrawal\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsDeposited\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"destToken\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsDepositedWithMessage\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"destAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"depositId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"destToken\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"message\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsPaid\",\"inputs\":[{\"name\":\"messageHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"forwarder\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FundsPaidWithMessage\",\"inputs\":[{\"name\":\"messageHash\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"forwarder\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"execFlag\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"execData\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AmountTooLarge\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAmount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidFee\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidGateway\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRefundData\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidRequestSender\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MessageAlreadyExecuted\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"MessageExcecutionFailedWithLowGas\",\"inputs\":[]}]",
	Bin: "0x60a060405230608052610168805460ff191660011790553480156200002357600080fd5b506200002e62000034565b620000f5565b600054610100900460ff1615620000a15760405162461bcd60e51b815260206004820152602760248201527f496e697469616c697a61626c653a20636f6e747261637420697320696e697469604482015266616c697a696e6760c81b606482015260840160405180910390fd5b60005460ff90811614620000f3576000805460ff191660ff9081179091556040519081527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b565b608051614cb06200012d60003960008181610f7901528181611029015281816111b80152818161126801526113ad0152614cb06000f3fe6080604052600436106102a05760003560e01c80637a4e4ecf1161016e578063d547741f116100cb578063eb0cde1d1161007f578063f452ed4d11610064578063f452ed4d14610733578063f627df9414610746578063fd5ad37c1461075b57600080fd5b8063eb0cde1d146106ee578063f215f1481461071c57600080fd5b8063db618e2a116100b0578063db618e2a14610680578063ddd224f1146106b4578063de35f5cb146106d757600080fd5b8063d547741f1461062c578063d9dc86941461064c57600080fd5b8063a217fddf11610122578063ad7c17ee11610107578063ad7c17ee146105eb578063b19941a9146105fe578063c44e947e1461061557600080fd5b8063a217fddf146105a9578063ac9650d8146105be57600080fd5b80638a27fecb116101535780638a27fecb1461052157806391d1485414610536578063a040b1ca1461058957600080fd5b80637a4e4ecf146104ec5780638456cb591461050c57600080fd5b80634463182f1161021c5780635ac62700116101d057806364778c1f116101b557806364778c1f146104be5780636696821b146104d15780636fb003da146104d957600080fd5b80635ac62700146104865780635c975abb146104a657600080fd5b80634f1ef286116102015780634f1ef2861461044757806352d1902d1461045a578063567e98f91461046f57600080fd5b80634463182f146104155780634b7b94761461043057600080fd5b8063248a9ca31161027357806336568abe1161025857806336568abe146103c05780633659cfe6146103e05780633f4ba83a1461040057600080fd5b8063248a9ca3146103625780632f2ff15d146103a057600080fd5b806301ffc9a7146102a55780630421caf0146102da57806317fcb39b146102ef5780631aa6485a14610342575b600080fd5b3480156102b157600080fd5b506102c56102c0366004613da4565b61078c565b60405190151581526020015b60405180910390f35b6102ed6102e8366004613fb7565b610825565b005b3480156102fb57600080fd5b5061015f5461031d9073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff90911681526020016102d1565b34801561034e57600080fd5b506102ed61035d36600461409c565b610a5e565b34801561036e57600080fd5b5061039261037d366004614131565b60009081526097602052604090206001015490565b6040519081526020016102d1565b3480156103ac57600080fd5b506102ed6103bb36600461414a565b610e80565b3480156103cc57600080fd5b506102ed6103db36600461414a565b610eaa565b3480156103ec57600080fd5b506102ed6103fb36600461417a565b610f62565b34801561040c57600080fd5b506102ed611167565b34801561042157600080fd5b50610168546102c59060ff1681565b34801561043c57600080fd5b506103926101645481565b6102ed610455366004614197565b6111a1565b34801561046657600080fd5b50610392611393565b34801561047b57600080fd5b506103926101675481565b34801561049257600080fd5b506102ed6104a13660046141e7565b61147f565b3480156104b257600080fd5b5060335460ff166102c5565b6102ed6104cc366004614255565b6115f5565b6102ed611900565b6102ed6104e73660046142d4565b611ac4565b3480156104f857600080fd5b506102ed610507366004614385565b611f12565b34801561051857600080fd5b506102ed6120b4565b34801561052d57600080fd5b506102ed6120ee565b34801561054257600080fd5b506102c561055136600461414a565b600091825260976020908152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b34801561059557600080fd5b506102ed6105a43660046143b1565b6121cc565b3480156105b557600080fd5b50610392600081565b3480156105ca57600080fd5b506105de6105d936600461441b565b612439565b6040516102d191906144fe565b6102ed6105f936600461458c565b6125ab565b34801561060a57600080fd5b506103926101655481565b34801561062157600080fd5b506103926101605481565b34801561063857600080fd5b506102ed61064736600461414a565b612855565b34801561065857600080fd5b506103927f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b34801561068c57600080fd5b506103927f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b3480156106c057600080fd5b506103926ec097ce7bc90715b34b9f100000000081565b3480156106e357600080fd5b506103926101625481565b3480156106fa57600080fd5b506101615461031d9073ffffffffffffffffffffffffffffffffffffffff1681565b34801561072857600080fd5b506103926101665481565b6102ed6107413660046145d6565b61287a565b34801561075257600080fd5b506102ed612aac565b34801561076757600080fd5b506102c5610776366004614131565b6101636020526000908152604090205460ff1681565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b00000000000000000000000000000000000000000000000000000000148061081f57507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b61082d612aeb565b610835612b60565b6ec097ce7bc90715b34b9f100000000084602001511115610882576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6108b9846060015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b156109a457348460200151146108fb576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61015f60009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561096657600080fd5b505af115801561097a573d6000803e3d6000fd5b505061015f5473ffffffffffffffffffffffffffffffffffffffff166060880152506109d9915050565b6109d933308660200151876060015173ffffffffffffffffffffffffffffffffffffffff16612bcf909392919063ffffffff16565b7f3dbc28a2fa93575c89d951d683c45ddb951a2ecf6bc9b9704a61589fa0fcb70f846000015185602001518660a00151876040015161016260008154610a1e9061467b565b918290555060608a015160808b0151604051610a45979695949392918b918d908c906146b3565b60405180910390a1610a58600161012d55565b50505050565b6101615473ffffffffffffffffffffffffffffffffffffffff163314610ab0576040517ffc9dfe8500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8484604051610ac0929190614745565b60405180910390206101605414610b03576040517f23dfe1fb00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600080600085806020019051810190610b1c91906147df565b92509250925060008251905081518114610b62576040517f94809d2700000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60005b81811015610e7457610bb9848281518110610b8257610b826148ae565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b610dd45773a614f803b6fd780986a42c78ec9c7f77e6ded13c73ffffffffffffffffffffffffffffffffffffffff16848281518110610bfa57610bfa6148ae565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1603610d72576000848281518110610c3157610c316148ae565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1686858481518110610c6257610c626148ae565b602090810291909101015160405173ffffffffffffffffffffffffffffffffffffffff90921660248301526044820152606401604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb0000000000000000000000000000000000000000000000000000000017905251610d1691906148dd565b6000604051808303816000865af19150503d8060008114610d53576040519150601f19603f3d011682016040523d82523d6000602084013e610d58565b606091505b5090915050600181151514610d6c57600080fd5b50610e62565b610dcf85848381518110610d8857610d886148ae565b6020026020010151868481518110610da257610da26148ae565b602002602001015173ffffffffffffffffffffffffffffffffffffffff16612cb39092919063ffffffff16565b610e62565b60008573ffffffffffffffffffffffffffffffffffffffff16848381518110610dff57610dff6148ae565b602002602001015160405160006040518083038185875af1925050503d8060008114610e47576040519150601f19603f3d011682016040523d82523d6000602084013e610e4c565b606091505b5090915050600181151514610e6057600080fd5b505b80610e6c8161467b565b915050610b65565b50505050505050505050565b600082815260976020526040902060010154610e9b81612d09565b610ea58383612d13565b505050565b73ffffffffffffffffffffffffffffffffffffffff81163314610f54576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b610f5e8282612e07565b5050565b73ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000163003611027576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f64656c656761746563616c6c00000000000000000000000000000000000000006064820152608401610f4b565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1661109c7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc5473ffffffffffffffffffffffffffffffffffffffff1690565b73ffffffffffffffffffffffffffffffffffffffff161461113f576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f6163746976652070726f787900000000000000000000000000000000000000006064820152608401610f4b565b61114881612ec2565b6040805160008082526020820190925261116491839190612ecd565b50565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c61119181612d09565b6111996130cc565b611164613138565b73ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000163003611266576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f64656c656761746563616c6c00000000000000000000000000000000000000006064820152608401610f4b565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff166112db7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc5473ffffffffffffffffffffffffffffffffffffffff1690565b73ffffffffffffffffffffffffffffffffffffffff161461137e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201527f6163746976652070726f787900000000000000000000000000000000000000006064820152608401610f4b565b61138782612ec2565b610f5e82826001612ecd565b60003073ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000161461145a576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152603860248201527f555550535570677261646561626c653a206d757374206e6f742062652063616c60448201527f6c6564207468726f7567682064656c656761746563616c6c00000000000000006064820152608401610f4b565b507f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc90565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0786114a981612d09565b866001036114f75761016180547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff88161790556115ec565b8660020361152157848460405161150f929190614745565b604051908190039020610160556115ec565b866003036115ec57818311156115df576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152604560248201527f6d696e50617573655374616b65416d6f756e74206d757374206265206c65737360448201527f207468616e206f7220657175616c20746f206d617850617573655374616b654160648201527f6d6f756e74000000000000000000000000000000000000000000000000000000608482015260a401610f4b565b6101658390556101668290555b50505050505050565b6115fd612aeb565b611605612b60565b80516ec097ce7bc90715b34b9f1000000000101561164f576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b80516020808301516040808501516060808701516080808901518551978801989098529386019490945284015273ffffffffffffffffffffffffffffffffffffffff9182169083015290911660a08201523060c082015260009060e001604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016390935291205490915060ff161561172d576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008181526101636020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055606082015161179d9073ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b1561185857815134146117dc576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6080820151825160405160009273ffffffffffffffffffffffffffffffffffffffff1691908381818185875af1925050503d8060008114611839576040519150601f19603f3d011682016040523d82523d6000602084013e61183e565b606091505b509091505060018115151461185257600080fd5b50611889565b6080820151825160608401516118899273ffffffffffffffffffffffffffffffffffffffff90911691339190612bcf565b7f0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a80044648133610162600081546118bc9061467b565b91829055506040805193845273ffffffffffffffffffffffffffffffffffffffff90921660208401529082015260600160405180910390a150611164600161012d55565b611908612b60565b6101685460ff16611975576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601b60248201527f436f6d6d756e6974792070617573652069732064697361626c656400000000006044820152606401610f4b565b610165541580159061198957506101665415155b6119ef576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601660248201527f536574205374616b6520416d6f756e742052616e6765000000000000000000006044820152606401610f4b565b610165543410158015611a055750610166543411155b611a6b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601960248201527f5374616b6520616d6f756e74206f7574206f662072616e6765000000000000006044820152606401610f4b565b60003461016754611a7c91906148f9565b6101678190559050611a8c6131b5565b60405134815233907f9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d9060200160405180910390a250565b611acc612aeb565b611ad4612b60565b80516ec097ce7bc90715b34b9f10000000001015611b1e576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b80516020808301516040808501516060860151608087015160a08801519351600097611b5197909695309290910161490c565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181528151602092830120600081815261016390935291205490915060ff1615611bd2576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008181526101636020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556060820151611c429073ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b15611cfd5781513414611c81576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6080820151825160405160009273ffffffffffffffffffffffffffffffffffffffff1691908381818185875af1925050503d8060008114611cde576040519150601f19603f3d011682016040523d82523d6000602084013e611ce3565b606091505b5090915050600181151514611cf757600080fd5b50611d2e565b608082015182516060840151611d2e9273ffffffffffffffffffffffffffffffffffffffff90911691339190612bcf565b60606000611d4084608001513b151590565b8015611d51575060008460a0015151115b15611eb157836080015173ffffffffffffffffffffffffffffffffffffffff1663d00a2d5f60e01b856060015186600001518760a00151604051602401611d9a9392919061496c565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff00000000000000000000000000000000000000000000000000000000909416939093179092529051611e2391906148dd565b6000604051808303816000865af19150503d8060008114611e60576040519150601f19603f3d011682016040523d82523d6000602084013e611e65565b606091505b509250905080158015611e7a5750610164545a105b15611eb1576040517f9e82ca7900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f21937deaa62558dad619c8d730a7d1d7ef41731fc194c32973511e1455cb37ad833361016260008154611ee49061467b565b9182905550604051611efc93929190869088906149aa565b60405180910390a1505050611164600161012d55565b6000611f1d81612d09565b611f25612aeb565b73eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff841603611fb757604051600090339084908381818185875af1925050503d8060008114611f98576040519150601f19603f3d011682016040523d82523d6000602084013e611f9d565b606091505b5090915050600181151514611fb157600080fd5b506120a9565b6040513360248201526044810183905273ffffffffffffffffffffffffffffffffffffffff841690606401604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb000000000000000000000000000000000000000000000000000000001790525161206391906148dd565b6000604051808303816000865af19150503d80600081146120a0576040519150601f19603f3d011682016040523d82523d6000602084013e6120a5565b606091505b5050505b610ea5600161012d55565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c6120de81612d09565b6120e6612b60565b6111646131b5565b60006120f981612d09565b61016754471015612166576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601260248201527f496e73756666696369656e742066756e647300000000000000000000000000006044820152606401610f4b565b6101678054600091829055604051909190339083908381818185875af1925050503d80600081146121b3576040519150601f19603f3d011682016040523d82523d6000602084013e6121b8565b606091505b5090915050600181151514610ea557600080fd5b600054610100900460ff16158080156121ec5750600054600160ff909116105b806122065750303b158015612206575060005460ff166001145b612292576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602e60248201527f496e697469616c697a61626c653a20636f6e747261637420697320616c72656160448201527f647920696e697469616c697a65640000000000000000000000000000000000006064820152608401610f4b565b600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016600117905580156122f057600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790555b6122f8613210565b6123006132af565b612308613346565b61015f805473ffffffffffffffffffffffffffffffffffffffff8088167fffffffffffffffffffffffff000000000000000000000000000000000000000092831617909255610161805492871692909116919091179055825160208401206101605561016482905561237b600033612d13565b6123a57f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07833612d13565b6123cf7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c33612d13565b801561243257600080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff169055604051600181527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b5050505050565b60608167ffffffffffffffff81111561245457612454613de6565b60405190808252806020026020018201604052801561248757816020015b60608152602001906001900390816124725790505b50905060005b828110156125a457600080308686858181106124ab576124ab6148ae565b90506020028101906124bd91906149ed565b6040516124cb929190614745565b600060405180830381855af49150503d8060008114612506576040519150601f19603f3d011682016040523d82523d6000602084013e61250b565b606091505b5091509150816125715760448151101561252457600080fd5b6004810190508080602001905181019061253e9190614a52565b6040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610f4b9190614ac0565b80848481518110612584576125846148ae565b60200260200101819052505050808061259c9061467b565b91505061248d565b5092915050565b6125b3612aeb565b6125bb612b60565b80156126525734156125cc57600080fd5b7f86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b184600084610162600081546126019061467b565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152600160808201523360a082015260c00160405180910390a161284a565b6ec097ce7bc90715b34b9f100000000083111561269b576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b73eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff8516036127ab57348314612705576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61015f60009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561277057600080fd5b505af1158015612784573d6000803e3d6000fd5b505061015f5473ffffffffffffffffffffffffffffffffffffffff1696506127cd92505050565b6127cd73ffffffffffffffffffffffffffffffffffffffff8516333086612bcf565b7f86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1848484610162600081546128019061467b565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152600060808201523360a082015260c001610a45565b610a58600161012d55565b60008281526097602052604090206001015461287081612d09565b610ea58383612e07565b612882612aeb565b61288a612b60565b6ec097ce7bc90715b34b9f1000000000836020015111156128d7576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61290e836060015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b156129f95734836020015114612950576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61015f60009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b1580156129bb57600080fd5b505af11580156129cf573d6000803e3d6000fd5b505061015f5473ffffffffffffffffffffffffffffffffffffffff16606087015250612a2e915050565b612a2e33308560200151866060015173ffffffffffffffffffffffffffffffffffffffff16612bcf909392919063ffffffff16565b7f6f223106c8e3df857d691613d18d1478cc7c629a1fdf16c7b461d36729fcc7ad836000015184602001518560a00151866040015161016260008154612a739061467b565b9182905550606089015160808a0151604051612a9997969594939291908a908c90614ad3565b60405180910390a1610ea5600161012d55565b6000612ab781612d09565b5061016880547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00811660ff90911615179055565b600261012d5403612b58576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c006044820152606401610f4b565b600261012d55565b60335460ff1615612bcd576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a20706175736564000000000000000000000000000000006044820152606401610f4b565b565b60405173ffffffffffffffffffffffffffffffffffffffff80851660248301528316604482015260648101829052610a589085907f23b872dd00000000000000000000000000000000000000000000000000000000906084015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff00000000000000000000000000000000000000000000000000000000909316929092179091526133e5565b600161012d55565b60405173ffffffffffffffffffffffffffffffffffffffff8316602482015260448101829052610ea59084907fa9059cbb0000000000000000000000000000000000000000000000000000000090606401612c29565b61116481336134f4565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610f5e57600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055612da93390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1615610f5e57600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b6000610f5e81612d09565b7f4910fdfa16fed3260ed0e7147f7cc6da11a60208b5b9406d12a635614ffd91435460ff1615612f0057610ea5836135ae565b8273ffffffffffffffffffffffffffffffffffffffff166352d1902d6040518163ffffffff1660e01b8152600401602060405180830381865afa925050508015612f85575060408051601f3d9081017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0168201909252612f8291810190614b50565b60015b613011576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602e60248201527f45524331393637557067726164653a206e657720696d706c656d656e7461746960448201527f6f6e206973206e6f7420555550530000000000000000000000000000000000006064820152608401610f4b565b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc81146130c0576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602960248201527f45524331393637557067726164653a20756e737570706f727465642070726f7860448201527f6961626c655555494400000000000000000000000000000000000000000000006064820152608401610f4b565b50610ea58383836136b8565b60335460ff16612bcd576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601460248201527f5061757361626c653a206e6f74207061757365640000000000000000000000006044820152606401610f4b565b6131406130cc565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b6131bd612b60565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a25861318b3390565b600054610100900460ff166132a7576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401610f4b565b612bcd6136dd565b600054610100900460ff16612bcd576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401610f4b565b600054610100900460ff166133dd576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401610f4b565b612bcd613774565b6000613447826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff166138359092919063ffffffff16565b90508051600014806134685750808060200190518101906134689190614b69565b610ea5576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f742073756363656564000000000000000000000000000000000000000000006064820152608401610f4b565b600082815260976020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610f5e576135348161384c565b61353f83602061386b565b604051602001613550929190614b86565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a0000000000000000000000000000000000000000000000000000000008252610f4b91600401614ac0565b73ffffffffffffffffffffffffffffffffffffffff81163b613652576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602d60248201527f455243313936373a206e657720696d706c656d656e746174696f6e206973206e60448201527f6f74206120636f6e7472616374000000000000000000000000000000000000006064820152608401610f4b565b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc80547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff92909216919091179055565b6136c183613ab5565b6000825111806136ce5750805b15610ea557610a588383613b02565b600054610100900460ff16612cab576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401610f4b565b600054610100900460ff1661380b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602b60248201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960448201527f6e697469616c697a696e670000000000000000000000000000000000000000006064820152608401610f4b565b603380547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b60606138448484600085613b27565b949350505050565b606061081f73ffffffffffffffffffffffffffffffffffffffff831660145b6060600061387a836002614c07565b6138859060026148f9565b67ffffffffffffffff81111561389d5761389d613de6565b6040519080825280601f01601f1916602001820160405280156138c7576020820181803683370190505b5090507f3000000000000000000000000000000000000000000000000000000000000000816000815181106138fe576138fe6148ae565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f780000000000000000000000000000000000000000000000000000000000000081600181518110613961576139616148ae565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a905350600061399d846002614c07565b6139a89060016148f9565b90505b6001811115613a45577f303132333435363738396162636465660000000000000000000000000000000085600f16601081106139e9576139e96148ae565b1a60f81b8282815181106139ff576139ff6148ae565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c93613a3e81614c1e565b90506139ab565b508315613aae576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e746044820152606401610f4b565b9392505050565b613abe816135ae565b60405173ffffffffffffffffffffffffffffffffffffffff8216907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b90600090a250565b6060613aae8383604051806060016040528060278152602001614c5460279139613c40565b606082471015613bb9576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c00000000000000000000000000000000000000000000000000006064820152608401610f4b565b6000808673ffffffffffffffffffffffffffffffffffffffff168587604051613be291906148dd565b60006040518083038185875af1925050503d8060008114613c1f576040519150601f19603f3d011682016040523d82523d6000602084013e613c24565b606091505b5091509150613c3587838387613cc5565b979650505050505050565b60606000808573ffffffffffffffffffffffffffffffffffffffff1685604051613c6a91906148dd565b600060405180830381855af49150503d8060008114613ca5576040519150601f19603f3d011682016040523d82523d6000602084013e613caa565b606091505b5091509150613cbb86838387613cc5565b9695505050505050565b60608315613d5b578251600003613d545773ffffffffffffffffffffffffffffffffffffffff85163b613d54576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e74726163740000006044820152606401610f4b565b5081613844565b6138448383815115613d705781518083602001fd5b806040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610f4b9190614ac0565b600060208284031215613db657600080fd5b81357fffffffff0000000000000000000000000000000000000000000000000000000081168114613aae57600080fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b60405160c0810167ffffffffffffffff81118282101715613e3857613e38613de6565b60405290565b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff81118282101715613e8557613e85613de6565b604052919050565b73ffffffffffffffffffffffffffffffffffffffff8116811461116457600080fd5b600060c08284031215613ec157600080fd5b613ec9613e15565b90508135815260208201356020820152604082013560408201526060820135613ef181613e8d565b60608201526080820135613f0481613e8d565b8060808301525060a082013560a082015292915050565b600067ffffffffffffffff821115613f3557613f35613de6565b50601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe01660200190565b600082601f830112613f7257600080fd5b8135613f85613f8082613f1b565b613e3e565b818152846020838601011115613f9a57600080fd5b816020850160208301376000918101602001919091529392505050565b6000806000806101208587031215613fce57600080fd5b613fd88686613eaf565b935060c085013567ffffffffffffffff80821115613ff557600080fd5b61400188838901613f61565b945060e087013591508082111561401757600080fd5b61402388838901613f61565b935061010087013591508082111561403a57600080fd5b5061404787828801613f61565b91505092959194509250565b60008083601f84011261406557600080fd5b50813567ffffffffffffffff81111561407d57600080fd5b60208301915083602082850101111561409557600080fd5b9250929050565b6000806000806000606086880312156140b457600080fd5b853567ffffffffffffffff808211156140cc57600080fd5b6140d889838a01614053565b909750955060208801359150808211156140f157600080fd5b6140fd89838a01613f61565b9450604088013591508082111561411357600080fd5b5061412088828901614053565b969995985093965092949392505050565b60006020828403121561414357600080fd5b5035919050565b6000806040838503121561415d57600080fd5b82359150602083013561416f81613e8d565b809150509250929050565b60006020828403121561418c57600080fd5b8135613aae81613e8d565b600080604083850312156141aa57600080fd5b82356141b581613e8d565b9150602083013567ffffffffffffffff8111156141d157600080fd5b6141dd85828601613f61565b9150509250929050565b60008060008060008060a0878903121561420057600080fd5b86359550602087013561421281613e8d565b9450604087013567ffffffffffffffff81111561422e57600080fd5b61423a89828a01614053565b979a9699509760608101359660809091013595509350505050565b600060a0828403121561426757600080fd5b60405160a0810181811067ffffffffffffffff8211171561428a5761428a613de6565b806040525082358152602083013560208201526040830135604082015260608301356142b581613e8d565b606082015260808301356142c881613e8d565b60808201529392505050565b6000602082840312156142e657600080fd5b813567ffffffffffffffff808211156142fe57600080fd5b9083019060c0828603121561431257600080fd5b61431a613e15565b823581526020830135602082015260408301356040820152606083013561434081613e8d565b6060820152608083013561435381613e8d565b608082015260a08301358281111561436a57600080fd5b61437687828601613f61565b60a08301525095945050505050565b6000806040838503121561439857600080fd5b82356143a381613e8d565b946020939093013593505050565b600080600080608085870312156143c757600080fd5b84356143d281613e8d565b935060208501356143e281613e8d565b9250604085013567ffffffffffffffff8111156143fe57600080fd5b61440a87828801613f61565b949793965093946060013593505050565b6000806020838503121561442e57600080fd5b823567ffffffffffffffff8082111561444657600080fd5b818501915085601f83011261445a57600080fd5b81358181111561446957600080fd5b8660208260051b850101111561447e57600080fd5b60209290920196919550909350505050565b60005b838110156144ab578181015183820152602001614493565b50506000910152565b600081518084526144cc816020860160208601614490565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b6000602080830181845280855180835260408601915060408160051b870101925083870160005b82811015614571577fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffc088860301845261455f8583516144b4565b94509285019290850190600101614525565b5092979650505050505050565b801515811461116457600080fd5b600080600080608085870312156145a257600080fd5b84356145ad81613e8d565b9350602085013592506040850135915060608501356145cb8161457e565b939692955090935050565b600080600061010084860312156145ec57600080fd5b6145f68585613eaf565b925060c084013567ffffffffffffffff8082111561461357600080fd5b61461f87838801613f61565b935060e086013591508082111561463557600080fd5b5061464286828701613f61565b9150509250925092565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82036146ac576146ac61464c565b5060010190565b60006101408c83528b60208401528a604084015289606084015288608084015273ffffffffffffffffffffffffffffffffffffffff80891660a08501528160c0850152614702828501896144b4565b90871660e0850152838103610100850152905061471f81866144b4565b905082810361012084015261473481856144b4565b9d9c50505050505050505050505050565b8183823760009101908152919050565b600067ffffffffffffffff82111561476f5761476f613de6565b5060051b60200190565b600082601f83011261478a57600080fd5b8151602061479a613f8083614755565b82815260059290921b840181019181810190868411156147b957600080fd5b8286015b848110156147d457805183529183019183016147bd565b509695505050505050565b6000806000606084860312156147f457600080fd5b83516147ff81613e8d565b8093505060208085015167ffffffffffffffff8082111561481f57600080fd5b818701915087601f83011261483357600080fd5b8151614841613f8082614755565b81815260059190911b8301840190848101908a83111561486057600080fd5b938501935b8285101561488757845161487881613e8d565b82529385019390850190614865565b60408a015190975094505050808311156148a057600080fd5b505061464286828701614779565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b600082516148ef818460208701614490565b9190910192915050565b8082018082111561081f5761081f61464c565b878152866020820152856040820152600073ffffffffffffffffffffffffffffffffffffffff8087166060840152808616608084015280851660a08401525060e060c083015261495f60e08301846144b4565b9998505050505050505050565b73ffffffffffffffffffffffffffffffffffffffff841681528260208201526060604082015260006149a160608301846144b4565b95945050505050565b85815273ffffffffffffffffffffffffffffffffffffffff85166020820152836040820152821515606082015260a060808201526000613c3560a08301846144b4565b60008083357fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe1843603018112614a2257600080fd5b83018035915067ffffffffffffffff821115614a3d57600080fd5b60200191503681900382131561409557600080fd5b600060208284031215614a6457600080fd5b815167ffffffffffffffff811115614a7b57600080fd5b8201601f81018413614a8c57600080fd5b8051614a9a613f8082613f1b565b818152856020838501011115614aaf57600080fd5b6149a1826020830160208601614490565b602081526000613aae60208301846144b4565b60006101208b83528a602084015289604084015288606084015287608084015273ffffffffffffffffffffffffffffffffffffffff80881660a085015280871660c0850152508060e0840152614b2b818401866144b4565b9050828103610100840152614b4081856144b4565b9c9b505050505050505050505050565b600060208284031215614b6257600080fd5b5051919050565b600060208284031215614b7b57600080fd5b8151613aae8161457e565b7f416363657373436f6e74726f6c3a206163636f756e7420000000000000000000815260008351614bbe816017850160208801614490565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351614bfb816028840160208801614490565b01602801949350505050565b808202811582820484141761081f5761081f61464c565b600081614c2d57614c2d61464c565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fe416464726573733a206c6f772d6c6576656c2064656c65676174652063616c6c206661696c6564a26469706673582212200fc71dc9cae8a9f55935ecfb1d493615b3e2a4c33c35324b388c898a644a6c7964736f6c63430008140033",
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

// Initialize is a paid mutator transaction binding the contract method 0xa040b1ca.
//
// Solidity: function initialize(address _wrappedNativeTokenAddress, address _gatewayContract, bytes _routerMiddlewareBase, uint256 _minGasThreshhold) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) Initialize(opts *bind.TransactOpts, _wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _routerMiddlewareBase []byte, _minGasThreshhold *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "initialize", _wrappedNativeTokenAddress, _gatewayContract, _routerMiddlewareBase, _minGasThreshhold)
}

// Initialize is a paid mutator transaction binding the contract method 0xa040b1ca.
//
// Solidity: function initialize(address _wrappedNativeTokenAddress, address _gatewayContract, bytes _routerMiddlewareBase, uint256 _minGasThreshhold) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Initialize(_wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _routerMiddlewareBase []byte, _minGasThreshhold *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Initialize(&_AssetForwarderUpgradeable.TransactOpts, _wrappedNativeTokenAddress, _gatewayContract, _routerMiddlewareBase, _minGasThreshhold)
}

// Initialize is a paid mutator transaction binding the contract method 0xa040b1ca.
//
// Solidity: function initialize(address _wrappedNativeTokenAddress, address _gatewayContract, bytes _routerMiddlewareBase, uint256 _minGasThreshhold) returns()
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) Initialize(_wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _routerMiddlewareBase []byte, _minGasThreshhold *big.Int) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Initialize(&_AssetForwarderUpgradeable.TransactOpts, _wrappedNativeTokenAddress, _gatewayContract, _routerMiddlewareBase, _minGasThreshhold)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Multicall(&_AssetForwarderUpgradeable.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_AssetForwarderUpgradeable *AssetForwarderUpgradeableTransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _AssetForwarderUpgradeable.Contract.Multicall(&_AssetForwarderUpgradeable.TransactOpts, data)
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
