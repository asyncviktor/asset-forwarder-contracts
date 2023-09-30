// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package AssetForwarder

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

// IAssetForwarderDestDetails is an auto generated low-level Go binding around an user-defined struct.
type IAssetForwarderDestDetails struct {
	DomainId uint32
	Fee      *big.Int
	IsSet    bool
}

// IAssetForwarderRelayData is an auto generated low-level Go binding around an user-defined struct.
type IAssetForwarderRelayData struct {
	Amount     *big.Int
	SrcChainId [32]byte
	DepositId  *big.Int
	DestToken  common.Address
	Recipient  common.Address
	Depositor  []byte
}

// IAssetForwarderRelayDataMessage is an auto generated low-level Go binding around an user-defined struct.
type IAssetForwarderRelayDataMessage struct {
	Amount     *big.Int
	SrcChainId [32]byte
	DepositId  *big.Int
	DestToken  common.Address
	Recipient  common.Address
	Depositor  []byte
	Message    []byte
}

// AssetForwarderMetaData contains all meta data concerning the AssetForwarder contract.
var AssetForwarderMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wrappedNativeTokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_gatewayContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_usdcAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenMessenger\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"_chainId\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_minGasThreshhold\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AmountTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidGateway\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRefundData\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRequestSender\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MessageAlreadyExecuted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MessageExcecutionFailedWithLowGas\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pauser\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"stakedAmount\",\"type\":\"uint256\"}],\"name\":\"CommunityPaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"eventNonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"initiatewithdrawal\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"DepositInfoUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"FundsDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"name\":\"FundsDepositedWithMessage\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"}],\"name\":\"FundsPaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"execFlag\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"execData\",\"type\":\"bytes\"}],\"name\":\"FundsPaidWithMessage\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"usdcNonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"recipient\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"iUSDCDeposited\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_TRANSFER_SIZE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_GAS_THRESHHOLD\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSER\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"RESOURCE_SETTER\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"chainId\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"communityPause\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositNonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"executeRecord\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gatewayContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"}],\"name\":\"iDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"initiatewithdrawal\",\"type\":\"bool\"}],\"name\":\"iDepositInfoUpdate\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"name\":\"iDepositMessage\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"recipient\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"iDepositUSDC\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"requestSender\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"packet\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"name\":\"iReceive\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"srcChainId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"depositor\",\"type\":\"bytes\"}],\"internalType\":\"structIAssetForwarder.RelayData\",\"name\":\"relayData\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"}],\"name\":\"iRelay\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"srcChainId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"depositor\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"internalType\":\"structIAssetForwarder.RelayDataMessage\",\"name\":\"relayData\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"}],\"name\":\"iRelayMessage\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isCommunityPauseEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"isNative\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauseStakeAmountMax\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauseStakeAmountMin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"rescue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"routerMiddlewareBase\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_destChainIdBytes\",\"type\":\"bytes32[]\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"domainId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isSet\",\"type\":\"bool\"}],\"internalType\":\"structIAssetForwarder.DestDetails[]\",\"name\":\"_destDetails\",\"type\":\"tuple[]\"}],\"name\":\"setDestDetails\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"toggleCommunityPause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenMessenger\",\"outputs\":[{\"internalType\":\"contractITokenMessenger\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalStakedAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_gatewayContract\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"minPauseStakeAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxPauseStakeAmount\",\"type\":\"uint256\"}],\"name\":\"update\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_newChainId\",\"type\":\"string\"}],\"name\":\"updateChainId\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_tokenMessenger\",\"type\":\"address\"}],\"name\":\"updateTokenMessenger\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"usdc\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawStakeAmount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wrappedNativeToken\",\"outputs\":[{\"internalType\":\"contractIWETH\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60a0604052600e805460ff191660011790553480156200001e57600080fd5b506040516200493e3803806200493e8339810160408190526200004191620002b7565b6001805461ffff19168117905560026200005c83826200041d565b506001600160a01b03878116608052600680546001600160a01b0319908116878416179091556004805482168984161790556005805490911691871691909117905582516020840120600355600a819055620000ba6000336200011f565b620000e67f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078336200011f565b620001127f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c336200011f565b50505050505050620004e9565b6000828152602081815260408083206001600160a01b038516845290915290205460ff16620001bc576000828152602081815260408083206001600160a01b03851684529091529020805460ff191660011790556200017b3390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45b5050565b80516001600160a01b0381168114620001d857600080fd5b919050565b634e487b7160e01b600052604160045260246000fd5b60006001600160401b0380841115620002105762000210620001dd565b604051601f8501601f19908116603f011681019082821181831017156200023b576200023b620001dd565b816040528093508581528686860111156200025557600080fd5b600092505b858310156200027a5782850151602084830101526020830192506200025a565b6000602087830101525050509392505050565b600082601f8301126200029f57600080fd5b620002b083835160208501620001f3565b9392505050565b600080600080600080600060e0888a031215620002d357600080fd5b620002de88620001c0565b9650620002ee60208901620001c0565b9550620002fe60408901620001c0565b94506200030e60608901620001c0565b60808901519094506001600160401b03808211156200032c57600080fd5b818a0191508a601f8301126200034157600080fd5b620003528b835160208501620001f3565b945060a08a01519150808211156200036957600080fd5b50620003788a828b016200028d565b92505060c0880151905092959891949750929550565b600181811c90821680620003a357607f821691505b602082108103620003c457634e487b7160e01b600052602260045260246000fd5b50919050565b601f8211156200041857600081815260208120601f850160051c81016020861015620003f35750805b601f850160051c820191505b818110156200041457828155600101620003ff565b5050505b505050565b81516001600160401b03811115620004395762000439620001dd565b62000451816200044a84546200038e565b84620003ca565b602080601f831160018114620004895760008415620004705750858301515b600019600386901b1c1916600185901b17855562000414565b600085815260208120601f198616915b82811015620004ba5788860151825594840194600190910190840162000499565b5085821015620004d95787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b6080516143f36200054b6000396000818161033f01528181610d0d015281816113fb015281816117e6015281816118670152818161201d0152818161209e015281816122b801528181612339015281816126aa015261270001526143f36000f3fe6080604052600436106102d15760003560e01c8063839006f211610179578063bf28ae63116100d6578063ddd224f11161008a578063f215f14811610064578063f215f148146107dc578063f627df94146107f2578063fd5ad37c1461080757600080fd5b8063ddd224f114610776578063de35f5cb14610799578063eb0cde1d146107af57600080fd5b8063d547741f116100bb578063d547741f146106ee578063d9dc86941461070e578063db618e2a1461074257600080fd5b8063bf28ae63146106c5578063c44e947e146106d857600080fd5b8063a07d48211161012d578063ad7c17ee11610112578063ad7c17ee1461067c578063b19941a91461068f578063b2b8b5dd146106a557600080fd5b8063a07d482114610647578063a217fddf1461066757600080fd5b80638a27fecb1161015e5780638a27fecb146105cc57806391d14854146105e15780639a8a05921461063257600080fd5b8063839006f2146105975780638456cb59146105b757600080fd5b80633e52bc6211610232578063567e98f9116101e65780635c975abb116101c05780635c975abb146105525780636696821b1461056f57806378e0f9bd1461057757600080fd5b8063567e98f9146105095780635929aab41461051f5780635ac627001461053257600080fd5b80634463182f116102175780634463182f146104ac57806346117830146104c65780634b7b9476146104f357600080fd5b80633e52bc62146104845780633f4ba83a1461049757600080fd5b806328a8da261161028957806336568abe1161026e57806336568abe146104245780633e28c7d2146104445780633e413bee1461045757600080fd5b806328a8da26146103f15780632f2ff15d1461040457600080fd5b806317fcb39b116102ba57806317fcb39b1461032d5780631aa6485a14610386578063248a9ca3146103b357600080fd5b80630171958a146102d657806301ffc9a7146102f8575b600080fd5b3480156102e257600080fd5b506102f66102f136600461343a565b610837565b005b34801561030457600080fd5b506103186103133660046134f3565b610994565b60405190151581526020015b60405180910390f35b34801561033957600080fd5b506103617f000000000000000000000000000000000000000000000000000000000000000081565b60405173ffffffffffffffffffffffffffffffffffffffff9091168152602001610324565b34801561039257600080fd5b506103a66103a136600461360c565b610a2d565b604051610324919061370f565b3480156103bf57600080fd5b506103e36103ce366004613722565b60009081526020819052604090206001015490565b604051908152602001610324565b6102f66103ff36600461376d565b610bcb565b34801561041057600080fd5b506102f661041f366004613839565b610e68565b34801561043057600080fd5b506102f661043f366004613839565b610e92565b6102f6610452366004613869565b610f41565b34801561046357600080fd5b506005546103619073ffffffffffffffffffffffffffffffffffffffff1681565b6102f661049236600461389b565b6112b3565b3480156104a357600080fd5b506102f66116da565b3480156104b857600080fd5b50600e546103189060ff1681565b3480156104d257600080fd5b506006546103619073ffffffffffffffffffffffffffffffffffffffff1681565b3480156104ff57600080fd5b506103e3600a5481565b34801561051557600080fd5b506103e3600d5481565b6102f661052d36600461397a565b611717565b34801561053e57600080fd5b506102f661054d366004613a1e565b611944565b34801561055e57600080fd5b50600154610100900460ff16610318565b6102f6611a00565b34801561058357600080fd5b506102f6610592366004613a8c565b611bbd565b3480156105a357600080fd5b506102f66105b2366004613a8c565b611c2f565b3480156105c357600080fd5b506102f6611d50565b3480156105d857600080fd5b506102f6611d8a565b3480156105ed57600080fd5b506103186105fc366004613839565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b34801561063e57600080fd5b506103a6611e39565b34801561065357600080fd5b506102f6610662366004613aa9565b611ec7565b34801561067357600080fd5b506103e3600081565b6102f661068a366004613ade565b611efd565b34801561069b57600080fd5b506103e3600b5481565b3480156106b157600080fd5b506103186106c0366004613a8c565b612196565b6102f66106d3366004613b28565b6121e9565b3480156106e457600080fd5b506103e360035481565b3480156106fa57600080fd5b506102f6610709366004613839565b61240a565b34801561071a57600080fd5b506103e37f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b34801561074e57600080fd5b506103e37f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b34801561078257600080fd5b506103e36ec097ce7bc90715b34b9f100000000081565b3480156107a557600080fd5b506103e360075481565b3480156107bb57600080fd5b506004546103619073ffffffffffffffffffffffffffffffffffffffff1681565b3480156107e857600080fd5b506103e3600c5481565b3480156107fe57600080fd5b506102f661242f565b34801561081357600080fd5b50610318610822366004613722565b60096020526000908152604090205460ff1681565b60006108428161246d565b81518351146108b2576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152600e60248201527f696e76616c6964206c656e67746800000000000000000000000000000000000060448201526064015b60405180910390fd5b60005b825181101561098e578281815181106108d0576108d0613ba5565b6020026020010151600860008684815181106108ee576108ee613ba5565b6020908102919091018101518252818101929092526040908101600020835181547fffffffffffffffffffffffffffffffffffffffffffffffffffffffff000000001663ffffffff9091161781559183015160018301559190910151600290910180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169115159190911790558061098681613c03565b9150506108b5565b50505050565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b000000000000000000000000000000000000000000000000000000001480610a2757507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b60045460609073ffffffffffffffffffffffffffffffffffffffff163314610a81576040517ffc9dfe8500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8585604051610a91929190613c3b565b604051809103902060035414610ad3576040517f23dfe1fb00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600080600086806020019051810190610aec9190613cb1565b92509250925060008251905081518114610b32576040517f94809d2700000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60005b8351811015610bad57610b9b85848381518110610b5457610b54613ba5565b6020026020010151868481518110610b6e57610b6e613ba5565b602002602001015173ffffffffffffffffffffffffffffffffffffffff166124779092919063ffffffff16565b80610ba581613c03565b915050610b35565b50506040805160208101909152600081529998505050505050505050565b610bd361254b565b610c00600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610c086125b9565b81516020808401516040808601516060870151608088015160a08901519351600097610c3a9790969591309101613d8a565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe081840301815291815281516020928301206000818152600990935291205490915060ff1615610cba576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260096020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055606083015173ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000008116911603610db35782513414610d6f576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b82516060840151610d9c9173ffffffffffffffffffffffffffffffffffffffff909116903390309061262b565b610dae83608001518460000151612689565b610de4565b608083015183516060850151610de49273ffffffffffffffffffffffffffffffffffffffff9091169133919061262b565b7f99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e48133600760008154610e1690613c03565b9182905550604051610e2c939291908790613deb565b60405180910390a150610e64600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b5050565b600082815260208190526040902060010154610e838161246d565b610e8d83836127b4565b505050565b73ffffffffffffffffffffffffffffffffffffffff81163314610f37576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084016108a9565b610e6482826128a4565b610f4961254b565b610f76600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610f7e6125b9565b60008381526008602052604090206002015460ff168015610fb6575060055473ffffffffffffffffffffffffffffffffffffffff1615155b611042576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602d60248201527f75736463206e6f7420737570706f7274656420656974686572206f6e2073726360448201527f206f6e2064737420636861696e0000000000000000000000000000000000000060648201526084016108a9565b600083815260086020526040902060010154341461108c576040517f58d620b300000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6ec097ce7bc90715b34b9f10000000008111156110d5576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6005546110fa9073ffffffffffffffffffffffffffffffffffffffff1633308461262b565b6006546005546111249173ffffffffffffffffffffffffffffffffffffffff91821691168361295b565b6006546000848152600860205260408082205460055491517f6fd3504e0000000000000000000000000000000000000000000000000000000081526004810186905263ffffffff90911660248201526044810186905273ffffffffffffffffffffffffffffffffffffffff918216606482015291921690636fd3504e906084016020604051808303816000875af11580156111c3573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906111e79190613e30565b90507ffd1586e72406273d194477e178f4b51b1d4989f416771d471d97a514d188d4e185838660076000815461121c90613c03565b918290555060055460408051958652602086019490945292840191909152606083015267ffffffffffffffff8416608083015273ffffffffffffffffffffffffffffffffffffffff1660a082015260c081018590523360e08201526101000160405180910390a15061098e600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b6112bb61254b565b6112e8600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6112f06125b9565b81516020808401516040808601516060870151608088015160a089015160c08a01519451600098611328989097963092909101613e5a565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe081840301815291815281516020928301206000818152600990935291205490915060ff16156113a8576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260096020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055606083015173ffffffffffffffffffffffffffffffffffffffff7f000000000000000000000000000000000000000000000000000000000000000081169116036114a1578251341461145d576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8251606084015161148a9173ffffffffffffffffffffffffffffffffffffffff909116903390309061262b565b61149c83608001518460000151612689565b6114d2565b6080830151835160608501516114d29273ffffffffffffffffffffffffffffffffffffffff9091169133919061262b565b606060006114e485608001513b151590565b80156114f5575060008560c0015151115b1561165457846080015173ffffffffffffffffffffffffffffffffffffffff1663d00a2d5f60e01b866060015187600001518860c0015160405160240161153e93929190613ed0565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff000000000000000000000000000000000000000000000000000000009094169390931790925290516115c79190613f0e565b6000604051808303816000865af19150503d8060008114611604576040519150601f19603f3d011682016040523d82523d6000602084013e611609565b606091505b50925090508015801561161d5750600a545a105b15611654576040517f9e82ca7900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7ff251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a833360076000815461168690613c03565b91829055506040516116a093929190899087908990613f2a565b60405180910390a1505050610e64600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c6117048161246d565b61170c612add565b611714612b4e565b50565b61171f61254b565b61174c600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6117546125b9565b6ec097ce7bc90715b34b9f100000000083111561179d576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6117a684612196565b1561188d573483146117e4576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561184c57600080fd5b505af1158015611860573d6000803e3d6000fd5b50505050507f000000000000000000000000000000000000000000000000000000000000000093506118af565b6118af73ffffffffffffffffffffffffffffffffffffffff851633308661262b565b7f044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31888489856007600081546118e390613c03565b91829055506040516119039594939291908b908e908e9033908c90613fd5565b60405180910390a161193a600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b5050505050505050565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07861196e8161246d565b866001036119bb57600480547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff88161790556119f7565b866002036119e45784846040516119d3929190613c3b565b6040519081900390206003556119f7565b866003036119f757600b839055600c8290555b50505050505050565b611a086125b9565b600e5460ff16611a74576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601b60248201527f436f6d6d756e6974792070617573652069732064697361626c6564000000000060448201526064016108a9565b600b5415801590611a865750600c5415155b611aec576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601660248201527f536574205374616b6520416d6f756e742052616e67650000000000000000000060448201526064016108a9565b600b543410158015611b005750600c543411155b611b66576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601960248201527f5374616b6520616d6f756e74206f7574206f662072616e67650000000000000060448201526064016108a9565b600034600d54611b769190614053565b600d8190559050611b85612bcb565b60405134815233907f9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d9060200160405180910390a250565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078611be78161246d565b50600680547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff92909216919091179055565b6000611c3a8161246d565b611c4261254b565b611c6f600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6040517f70a08231000000000000000000000000000000000000000000000000000000008152306004820152611d2190339073ffffffffffffffffffffffffffffffffffffffff8516906370a0823190602401602060405180830381865afa158015611cdf573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611d039190614066565b73ffffffffffffffffffffffffffffffffffffffff85169190612477565b610e64600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c611d7a8161246d565b611d826125b9565b611714612bcb565b6000611d958161246d565b600d54471015611e01576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601260248201527f496e73756666696369656e742066756e6473000000000000000000000000000060448201526064016108a9565b600d80546000918290556040519091339183156108fc0291849190818181858888f19350505050158015610e8d573d6000803e3d6000fd5b60028054611e469061407f565b80601f0160208091040260200160405190810160405280929190818152602001828054611e729061407f565b8015611ebf5780601f10611e9457610100808354040283529160200191611ebf565b820191906000526020600020905b815481529060010190602001808311611ea257829003601f168201915b505050505081565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078611ef18161246d565b6002610e8d8382614120565b611f0561254b565b611f32600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b611f3a6125b9565b8015611fd4573415611f4e57611f4e61423a565b7f86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b184600084600760008154611f8290613c03565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff9095168552602085019390935291830152606082015282151560808201523360a082015260c00160405180910390a1612167565b611fdd84612196565b156120c45734831461201b576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561208357600080fd5b505af1158015612097573d6000803e3d6000fd5b50505050507f000000000000000000000000000000000000000000000000000000000000000093506120e6565b6120e673ffffffffffffffffffffffffffffffffffffffff851633308661262b565b7f86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b184848460076000815461211990613c03565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff9095168552602085019390935291830152606082015282151560808201523360a082015260c00160405180910390a15b61098e600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b600073ffffffffffffffffffffffffffffffffffffffff82161580610a27575073ffffffffffffffffffffffffffffffffffffffff821673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1492915050565b6121f161254b565b61221e600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6122266125b9565b6ec097ce7bc90715b34b9f100000000082111561226f576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61227883612196565b1561235f573482146122b6576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561231e57600080fd5b505af1158015612332573d6000803e3d6000fd5b50505050507f00000000000000000000000000000000000000000000000000000000000000009250612381565b61238173ffffffffffffffffffffffffffffffffffffffff841633308561262b565b7f3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96878388846007600081546123b590613c03565b91829055506040516123d39594939291908a908d908d903390614269565b60405180910390a16119f7600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b6000828152602081905260409020600101546124258161246d565b610e8d83836128a4565b600061243a8161246d565b50600e80547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00811660ff90911615179055565b6117148133612c27565b60405173ffffffffffffffffffffffffffffffffffffffff8316602482015260448101829052610e8d9084907fa9059cbb00000000000000000000000000000000000000000000000000000000906064015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090931692909217909152612cdf565b60015460ff166125b7576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c0060448201526064016108a9565b565b600154610100900460ff16156125b7576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a207061757365640000000000000000000000000000000060448201526064016108a9565b60405173ffffffffffffffffffffffffffffffffffffffff8085166024830152831660448201526064810182905261098e9085907f23b872dd00000000000000000000000000000000000000000000000000000000906084016124c9565b813b156126d157610e6473ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000168383612477565b6040517f2e1a7d4d000000000000000000000000000000000000000000000000000000008152600481018290527f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1690632e1a7d4d90602401600060405180830381600087803b15801561275957600080fd5b505af115801561276d573d6000803e3d6000fd5b505060405173ffffffffffffffffffffffffffffffffffffffff8516925083156108fc02915083906000818181858888f19350505050158015610e8d573d6000803e3d6000fd5b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610e645760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556128463390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1615610e645760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b8015806129fb57506040517fdd62ed3e00000000000000000000000000000000000000000000000000000000815230600482015273ffffffffffffffffffffffffffffffffffffffff838116602483015284169063dd62ed3e90604401602060405180830381865afa1580156129d5573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906129f99190614066565b155b612a87576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152603660248201527f5361666545524332303a20617070726f76652066726f6d206e6f6e2d7a65726f60448201527f20746f206e6f6e2d7a65726f20616c6c6f77616e63650000000000000000000060648201526084016108a9565b60405173ffffffffffffffffffffffffffffffffffffffff8316602482015260448101829052610e8d9084907f095ea7b300000000000000000000000000000000000000000000000000000000906064016124c9565b600154610100900460ff166125b7576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601460248201527f5061757361626c653a206e6f742070617573656400000000000000000000000060448201526064016108a9565b612b56612add565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff1690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b612bd36125b9565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258612ba13390565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610e6457612c6581612dee565b612c70836020612e0d565b604051602001612c819291906142d3565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a00000000000000000000000000000000000000000000000000000000082526108a99160040161370f565b6000612d41826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff166130579092919063ffffffff16565b9050805160001480612d62575080806020019051810190612d629190614354565b610e8d576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f7420737563636565640000000000000000000000000000000000000000000060648201526084016108a9565b6060610a2773ffffffffffffffffffffffffffffffffffffffff831660145b60606000612e1c836002614371565b612e27906002614053565b67ffffffffffffffff811115612e3f57612e3f613266565b6040519080825280601f01601f191660200182016040528015612e69576020820181803683370190505b5090507f300000000000000000000000000000000000000000000000000000000000000081600081518110612ea057612ea0613ba5565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f780000000000000000000000000000000000000000000000000000000000000081600181518110612f0357612f03613ba5565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053506000612f3f846002614371565b612f4a906001614053565b90505b6001811115612fe7577f303132333435363738396162636465660000000000000000000000000000000085600f1660108110612f8b57612f8b613ba5565b1a60f81b828281518110612fa157612fa1613ba5565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c93612fe081614388565b9050612f4d565b508315613050576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e7460448201526064016108a9565b9392505050565b6060613066848460008561306e565b949350505050565b606082471015613100576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c000000000000000000000000000000000000000000000000000060648201526084016108a9565b6000808673ffffffffffffffffffffffffffffffffffffffff1685876040516131299190613f0e565b60006040518083038185875af1925050503d8060008114613166576040519150601f19603f3d011682016040523d82523d6000602084013e61316b565b606091505b509150915061317c87838387613187565b979650505050505050565b6060831561321d5782516000036132165773ffffffffffffffffffffffffffffffffffffffff85163b613216576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e747261637400000060448201526064016108a9565b5081613066565b61306683838151156132325781518083602001fd5b806040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016108a9919061370f565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b6040516060810167ffffffffffffffff811182821017156132b8576132b8613266565b60405290565b60405160c0810167ffffffffffffffff811182821017156132b8576132b8613266565b60405160e0810167ffffffffffffffff811182821017156132b8576132b8613266565b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff8111828210171561334b5761334b613266565b604052919050565b600067ffffffffffffffff82111561336d5761336d613266565b5060051b60200190565b801515811461171457600080fd5b600082601f83011261339657600080fd5b813560206133ab6133a683613353565b613304565b828152606092830285018201928282019190878511156133ca57600080fd5b8387015b8581101561342d5781818a0312156133e65760008081fd5b6133ee613295565b813563ffffffff811681146134035760008081fd5b8152818601358682015260408083013561341c81613377565b9082015284529284019281016133ce565b5090979650505050505050565b6000806040838503121561344d57600080fd5b823567ffffffffffffffff8082111561346557600080fd5b818501915085601f83011261347957600080fd5b813560206134896133a683613353565b82815260059290921b840181019181810190898411156134a857600080fd5b948201945b838610156134c6578535825294820194908201906134ad565b965050860135925050808211156134dc57600080fd5b506134e985828601613385565b9150509250929050565b60006020828403121561350557600080fd5b81357fffffffff000000000000000000000000000000000000000000000000000000008116811461305057600080fd5b60008083601f84011261354757600080fd5b50813567ffffffffffffffff81111561355f57600080fd5b60208301915083602082850101111561357757600080fd5b9250929050565b600082601f83011261358f57600080fd5b813567ffffffffffffffff8111156135a9576135a9613266565b6135da60207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f84011601613304565b8181528460208386010111156135ef57600080fd5b816020850160208301376000918101602001919091529392505050565b60008060008060006060868803121561362457600080fd5b853567ffffffffffffffff8082111561363c57600080fd5b61364889838a01613535565b9097509550602088013591508082111561366157600080fd5b61366d89838a0161357e565b9450604088013591508082111561368357600080fd5b5061369088828901613535565b969995985093965092949392505050565b60005b838110156136bc5781810151838201526020016136a4565b50506000910152565b600081518084526136dd8160208601602086016136a1565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b60208152600061305060208301846136c5565b60006020828403121561373457600080fd5b5035919050565b73ffffffffffffffffffffffffffffffffffffffff8116811461171457600080fd5b80356137688161373b565b919050565b6000806040838503121561378057600080fd5b823567ffffffffffffffff8082111561379857600080fd5b9084019060c082870312156137ac57600080fd5b6137b46132be565b82358152602083013560208201526040830135604082015260608301356137da8161373b565b606082015260808301356137ed8161373b565b608082015260a08301358281111561380457600080fd5b6138108882860161357e565b60a0830152509350602085013591508082111561382c57600080fd5b506134e98582860161357e565b6000806040838503121561384c57600080fd5b82359150602083013561385e8161373b565b809150509250929050565b6000806000806080858703121561387f57600080fd5b5050823594602084013594506040840135936060013592509050565b600080604083850312156138ae57600080fd5b823567ffffffffffffffff808211156138c657600080fd5b9084019060e082870312156138da57600080fd5b6138e26132e1565b8235815260208301356020820152604083013560408201526139066060840161375d565b60608201526139176080840161375d565b608082015260a08301358281111561392e57600080fd5b61393a8882860161357e565b60a08301525060c08301358281111561395257600080fd5b61395e8882860161357e565b60c0830152509350602085013591508082111561382c57600080fd5b60008060008060008060008060e0898b03121561399657600080fd5b8835975060208901359650604089013567ffffffffffffffff808211156139bc57600080fd5b6139c88c838d01613535565b909850965060608b013591506139dd8261373b565b90945060808a0135935060a08a0135925060c08a01359080821115613a0157600080fd5b50613a0e8b828c0161357e565b9150509295985092959890939650565b60008060008060008060a08789031215613a3757600080fd5b863595506020870135613a498161373b565b9450604087013567ffffffffffffffff811115613a6557600080fd5b613a7189828a01613535565b979a9699509760608101359660809091013595509350505050565b600060208284031215613a9e57600080fd5b81356130508161373b565b600060208284031215613abb57600080fd5b813567ffffffffffffffff811115613ad257600080fd5b6130668482850161357e565b60008060008060808587031215613af457600080fd5b8435613aff8161373b565b935060208501359250604085013591506060850135613b1d81613377565b939692955090935050565b600080600080600080600060c0888a031215613b4357600080fd5b8735965060208801359550604088013567ffffffffffffffff811115613b6857600080fd5b613b748a828b01613535565b9096509450506060880135613b888161373b565b969995985093969295946080840135945060a09093013592915050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203613c3457613c34613bd4565b5060010190565b8183823760009101908152919050565b600082601f830112613c5c57600080fd5b81516020613c6c6133a683613353565b82815260059290921b84018101918181019086841115613c8b57600080fd5b8286015b84811015613ca65780518352918301918301613c8f565b509695505050505050565b600080600060608486031215613cc657600080fd5b8351613cd18161373b565b8093505060208085015167ffffffffffffffff80821115613cf157600080fd5b818701915087601f830112613d0557600080fd5b8151613d136133a682613353565b81815260059190911b8301840190848101908a831115613d3257600080fd5b938501935b82851015613d59578451613d4a8161373b565b82529385019390850190613d37565b60408a01519097509450505080831115613d7257600080fd5b5050613d8086828701613c4b565b9150509250925092565b878152866020820152856040820152600073ffffffffffffffffffffffffffffffffffffffff8087166060840152808616608084015260e060a0840152613dd460e08401866136c5565b915080841660c08401525098975050505050505050565b84815273ffffffffffffffffffffffffffffffffffffffff84166020820152826040820152608060608201526000613e2660808301846136c5565b9695505050505050565b600060208284031215613e4257600080fd5b815167ffffffffffffffff8116811461305057600080fd5b60006101008a835289602084015288604084015273ffffffffffffffffffffffffffffffffffffffff808916606085015280881660808501528160a0850152613ea5828501886136c5565b90861660c085015283810360e08501529050613ec181856136c5565b9b9a5050505050505050505050565b73ffffffffffffffffffffffffffffffffffffffff84168152826020820152606060408201526000613f0560608301846136c5565b95945050505050565b60008251613f208184602087016136a1565b9190910192915050565b86815273ffffffffffffffffffffffffffffffffffffffff8616602082015284604082015260c060608201526000613f6560c08301866136c5565b841515608084015282810360a0840152613f7f81856136c5565b9998505050505050505050565b8183528181602085013750600060208284010152600060207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f840116840101905092915050565b60006101208c83528b60208401528a604084015289606084015288608084015273ffffffffffffffffffffffffffffffffffffffff80891660a08501528160c0850152614025828501888a613f8c565b90861660e0850152838103610100850152905061404281856136c5565b9d9c50505050505050505050505050565b80820180821115610a2757610a27613bd4565b60006020828403121561407857600080fd5b5051919050565b600181811c9082168061409357607f821691505b6020821081036140cc577f4e487b7100000000000000000000000000000000000000000000000000000000600052602260045260246000fd5b50919050565b601f821115610e8d57600081815260208120601f850160051c810160208610156140f95750805b601f850160051c820191505b8181101561411857828155600101614105565b505050505050565b815167ffffffffffffffff81111561413a5761413a613266565b61414e81614148845461407f565b846140d2565b602080601f8311600181146141a1576000841561416b5750858301515b7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600386901b1c1916600185901b178555614118565b6000858152602081207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08616915b828110156141ee578886015182559484019460019091019084016141cf565b508582101561422a57878501517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600388901b60f8161c191681555b5050505050600190811b01905550565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052600160045260246000fd5b60006101008b83528a602084015289604084015288606084015287608084015273ffffffffffffffffffffffffffffffffffffffff80881660a08501528160c08501526142b98285018789613f8c565b925080851660e085015250509a9950505050505050505050565b7f416363657373436f6e74726f6c3a206163636f756e742000000000000000000081526000835161430b8160178501602088016136a1565b7f206973206d697373696e6720726f6c652000000000000000000000000000000060179184019182015283516143488160288401602088016136a1565b01602801949350505050565b60006020828403121561436657600080fd5b815161305081613377565b8082028115828204841417610a2757610a27613bd4565b60008161439757614397613bd4565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fea264697066735822122027da0dad1d4f45e4cca9547a54e0267c0232fa1964ea3a60f5fae37b9abb226b64736f6c63430008140033",
}

// AssetForwarderABI is the input ABI used to generate the binding from.
// Deprecated: Use AssetForwarderMetaData.ABI instead.
var AssetForwarderABI = AssetForwarderMetaData.ABI

// AssetForwarderBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use AssetForwarderMetaData.Bin instead.
var AssetForwarderBin = AssetForwarderMetaData.Bin

// DeployAssetForwarder deploys a new Ethereum contract, binding an instance of AssetForwarder to it.
func DeployAssetForwarder(auth *bind.TransactOpts, backend bind.ContractBackend, _wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _usdcAddress common.Address, _tokenMessenger common.Address, _routerMiddlewareBase []byte, _chainId string, _minGasThreshhold *big.Int) (common.Address, *types.Transaction, *AssetForwarder, error) {
	parsed, err := AssetForwarderMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(AssetForwarderBin), backend, _wrappedNativeTokenAddress, _gatewayContract, _usdcAddress, _tokenMessenger, _routerMiddlewareBase, _chainId, _minGasThreshhold)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &AssetForwarder{AssetForwarderCaller: AssetForwarderCaller{contract: contract}, AssetForwarderTransactor: AssetForwarderTransactor{contract: contract}, AssetForwarderFilterer: AssetForwarderFilterer{contract: contract}}, nil
}

// AssetForwarder is an auto generated Go binding around an Ethereum contract.
type AssetForwarder struct {
	AssetForwarderCaller     // Read-only binding to the contract
	AssetForwarderTransactor // Write-only binding to the contract
	AssetForwarderFilterer   // Log filterer for contract events
}

// AssetForwarderCaller is an auto generated read-only Go binding around an Ethereum contract.
type AssetForwarderCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AssetForwarderTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AssetForwarderTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AssetForwarderFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AssetForwarderFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AssetForwarderSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AssetForwarderSession struct {
	Contract     *AssetForwarder   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AssetForwarderCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AssetForwarderCallerSession struct {
	Contract *AssetForwarderCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// AssetForwarderTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AssetForwarderTransactorSession struct {
	Contract     *AssetForwarderTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// AssetForwarderRaw is an auto generated low-level Go binding around an Ethereum contract.
type AssetForwarderRaw struct {
	Contract *AssetForwarder // Generic contract binding to access the raw methods on
}

// AssetForwarderCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AssetForwarderCallerRaw struct {
	Contract *AssetForwarderCaller // Generic read-only contract binding to access the raw methods on
}

// AssetForwarderTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AssetForwarderTransactorRaw struct {
	Contract *AssetForwarderTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAssetForwarder creates a new instance of AssetForwarder, bound to a specific deployed contract.
func NewAssetForwarder(address common.Address, backend bind.ContractBackend) (*AssetForwarder, error) {
	contract, err := bindAssetForwarder(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AssetForwarder{AssetForwarderCaller: AssetForwarderCaller{contract: contract}, AssetForwarderTransactor: AssetForwarderTransactor{contract: contract}, AssetForwarderFilterer: AssetForwarderFilterer{contract: contract}}, nil
}

// NewAssetForwarderCaller creates a new read-only instance of AssetForwarder, bound to a specific deployed contract.
func NewAssetForwarderCaller(address common.Address, caller bind.ContractCaller) (*AssetForwarderCaller, error) {
	contract, err := bindAssetForwarder(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderCaller{contract: contract}, nil
}

// NewAssetForwarderTransactor creates a new write-only instance of AssetForwarder, bound to a specific deployed contract.
func NewAssetForwarderTransactor(address common.Address, transactor bind.ContractTransactor) (*AssetForwarderTransactor, error) {
	contract, err := bindAssetForwarder(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderTransactor{contract: contract}, nil
}

// NewAssetForwarderFilterer creates a new log filterer instance of AssetForwarder, bound to a specific deployed contract.
func NewAssetForwarderFilterer(address common.Address, filterer bind.ContractFilterer) (*AssetForwarderFilterer, error) {
	contract, err := bindAssetForwarder(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderFilterer{contract: contract}, nil
}

// bindAssetForwarder binds a generic wrapper to an already deployed contract.
func bindAssetForwarder(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AssetForwarderMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AssetForwarder *AssetForwarderRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AssetForwarder.Contract.AssetForwarderCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AssetForwarder *AssetForwarderRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarder.Contract.AssetForwarderTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AssetForwarder *AssetForwarderRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AssetForwarder.Contract.AssetForwarderTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AssetForwarder *AssetForwarderCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AssetForwarder.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AssetForwarder *AssetForwarderTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarder.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AssetForwarder *AssetForwarderTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AssetForwarder.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_AssetForwarder *AssetForwarderCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_AssetForwarder *AssetForwarderSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _AssetForwarder.Contract.DEFAULTADMINROLE(&_AssetForwarder.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_AssetForwarder *AssetForwarderCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _AssetForwarder.Contract.DEFAULTADMINROLE(&_AssetForwarder.CallOpts)
}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_AssetForwarder *AssetForwarderCaller) MAXTRANSFERSIZE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "MAX_TRANSFER_SIZE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_AssetForwarder *AssetForwarderSession) MAXTRANSFERSIZE() (*big.Int, error) {
	return _AssetForwarder.Contract.MAXTRANSFERSIZE(&_AssetForwarder.CallOpts)
}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_AssetForwarder *AssetForwarderCallerSession) MAXTRANSFERSIZE() (*big.Int, error) {
	return _AssetForwarder.Contract.MAXTRANSFERSIZE(&_AssetForwarder.CallOpts)
}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_AssetForwarder *AssetForwarderCaller) MINGASTHRESHHOLD(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "MIN_GAS_THRESHHOLD")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_AssetForwarder *AssetForwarderSession) MINGASTHRESHHOLD() (*big.Int, error) {
	return _AssetForwarder.Contract.MINGASTHRESHHOLD(&_AssetForwarder.CallOpts)
}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_AssetForwarder *AssetForwarderCallerSession) MINGASTHRESHHOLD() (*big.Int, error) {
	return _AssetForwarder.Contract.MINGASTHRESHHOLD(&_AssetForwarder.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_AssetForwarder *AssetForwarderCaller) PAUSER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "PAUSER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_AssetForwarder *AssetForwarderSession) PAUSER() ([32]byte, error) {
	return _AssetForwarder.Contract.PAUSER(&_AssetForwarder.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_AssetForwarder *AssetForwarderCallerSession) PAUSER() ([32]byte, error) {
	return _AssetForwarder.Contract.PAUSER(&_AssetForwarder.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_AssetForwarder *AssetForwarderCaller) RESOURCESETTER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "RESOURCE_SETTER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_AssetForwarder *AssetForwarderSession) RESOURCESETTER() ([32]byte, error) {
	return _AssetForwarder.Contract.RESOURCESETTER(&_AssetForwarder.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_AssetForwarder *AssetForwarderCallerSession) RESOURCESETTER() ([32]byte, error) {
	return _AssetForwarder.Contract.RESOURCESETTER(&_AssetForwarder.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_AssetForwarder *AssetForwarderCaller) ChainId(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "chainId")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_AssetForwarder *AssetForwarderSession) ChainId() (string, error) {
	return _AssetForwarder.Contract.ChainId(&_AssetForwarder.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_AssetForwarder *AssetForwarderCallerSession) ChainId() (string, error) {
	return _AssetForwarder.Contract.ChainId(&_AssetForwarder.CallOpts)
}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_AssetForwarder *AssetForwarderCaller) DepositNonce(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "depositNonce")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_AssetForwarder *AssetForwarderSession) DepositNonce() (*big.Int, error) {
	return _AssetForwarder.Contract.DepositNonce(&_AssetForwarder.CallOpts)
}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_AssetForwarder *AssetForwarderCallerSession) DepositNonce() (*big.Int, error) {
	return _AssetForwarder.Contract.DepositNonce(&_AssetForwarder.CallOpts)
}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_AssetForwarder *AssetForwarderCaller) ExecuteRecord(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "executeRecord", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_AssetForwarder *AssetForwarderSession) ExecuteRecord(arg0 [32]byte) (bool, error) {
	return _AssetForwarder.Contract.ExecuteRecord(&_AssetForwarder.CallOpts, arg0)
}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_AssetForwarder *AssetForwarderCallerSession) ExecuteRecord(arg0 [32]byte) (bool, error) {
	return _AssetForwarder.Contract.ExecuteRecord(&_AssetForwarder.CallOpts, arg0)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_AssetForwarder *AssetForwarderCaller) GatewayContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "gatewayContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_AssetForwarder *AssetForwarderSession) GatewayContract() (common.Address, error) {
	return _AssetForwarder.Contract.GatewayContract(&_AssetForwarder.CallOpts)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_AssetForwarder *AssetForwarderCallerSession) GatewayContract() (common.Address, error) {
	return _AssetForwarder.Contract.GatewayContract(&_AssetForwarder.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_AssetForwarder *AssetForwarderCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_AssetForwarder *AssetForwarderSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _AssetForwarder.Contract.GetRoleAdmin(&_AssetForwarder.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_AssetForwarder *AssetForwarderCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _AssetForwarder.Contract.GetRoleAdmin(&_AssetForwarder.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_AssetForwarder *AssetForwarderCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_AssetForwarder *AssetForwarderSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _AssetForwarder.Contract.HasRole(&_AssetForwarder.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_AssetForwarder *AssetForwarderCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _AssetForwarder.Contract.HasRole(&_AssetForwarder.CallOpts, role, account)
}

// IsCommunityPauseEnabled is a free data retrieval call binding the contract method 0x4463182f.
//
// Solidity: function isCommunityPauseEnabled() view returns(bool)
func (_AssetForwarder *AssetForwarderCaller) IsCommunityPauseEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "isCommunityPauseEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsCommunityPauseEnabled is a free data retrieval call binding the contract method 0x4463182f.
//
// Solidity: function isCommunityPauseEnabled() view returns(bool)
func (_AssetForwarder *AssetForwarderSession) IsCommunityPauseEnabled() (bool, error) {
	return _AssetForwarder.Contract.IsCommunityPauseEnabled(&_AssetForwarder.CallOpts)
}

// IsCommunityPauseEnabled is a free data retrieval call binding the contract method 0x4463182f.
//
// Solidity: function isCommunityPauseEnabled() view returns(bool)
func (_AssetForwarder *AssetForwarderCallerSession) IsCommunityPauseEnabled() (bool, error) {
	return _AssetForwarder.Contract.IsCommunityPauseEnabled(&_AssetForwarder.CallOpts)
}

// IsNative is a free data retrieval call binding the contract method 0xb2b8b5dd.
//
// Solidity: function isNative(address token) pure returns(bool)
func (_AssetForwarder *AssetForwarderCaller) IsNative(opts *bind.CallOpts, token common.Address) (bool, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "isNative", token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsNative is a free data retrieval call binding the contract method 0xb2b8b5dd.
//
// Solidity: function isNative(address token) pure returns(bool)
func (_AssetForwarder *AssetForwarderSession) IsNative(token common.Address) (bool, error) {
	return _AssetForwarder.Contract.IsNative(&_AssetForwarder.CallOpts, token)
}

// IsNative is a free data retrieval call binding the contract method 0xb2b8b5dd.
//
// Solidity: function isNative(address token) pure returns(bool)
func (_AssetForwarder *AssetForwarderCallerSession) IsNative(token common.Address) (bool, error) {
	return _AssetForwarder.Contract.IsNative(&_AssetForwarder.CallOpts, token)
}

// PauseStakeAmountMax is a free data retrieval call binding the contract method 0xf215f148.
//
// Solidity: function pauseStakeAmountMax() view returns(uint256)
func (_AssetForwarder *AssetForwarderCaller) PauseStakeAmountMax(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "pauseStakeAmountMax")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PauseStakeAmountMax is a free data retrieval call binding the contract method 0xf215f148.
//
// Solidity: function pauseStakeAmountMax() view returns(uint256)
func (_AssetForwarder *AssetForwarderSession) PauseStakeAmountMax() (*big.Int, error) {
	return _AssetForwarder.Contract.PauseStakeAmountMax(&_AssetForwarder.CallOpts)
}

// PauseStakeAmountMax is a free data retrieval call binding the contract method 0xf215f148.
//
// Solidity: function pauseStakeAmountMax() view returns(uint256)
func (_AssetForwarder *AssetForwarderCallerSession) PauseStakeAmountMax() (*big.Int, error) {
	return _AssetForwarder.Contract.PauseStakeAmountMax(&_AssetForwarder.CallOpts)
}

// PauseStakeAmountMin is a free data retrieval call binding the contract method 0xb19941a9.
//
// Solidity: function pauseStakeAmountMin() view returns(uint256)
func (_AssetForwarder *AssetForwarderCaller) PauseStakeAmountMin(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "pauseStakeAmountMin")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PauseStakeAmountMin is a free data retrieval call binding the contract method 0xb19941a9.
//
// Solidity: function pauseStakeAmountMin() view returns(uint256)
func (_AssetForwarder *AssetForwarderSession) PauseStakeAmountMin() (*big.Int, error) {
	return _AssetForwarder.Contract.PauseStakeAmountMin(&_AssetForwarder.CallOpts)
}

// PauseStakeAmountMin is a free data retrieval call binding the contract method 0xb19941a9.
//
// Solidity: function pauseStakeAmountMin() view returns(uint256)
func (_AssetForwarder *AssetForwarderCallerSession) PauseStakeAmountMin() (*big.Int, error) {
	return _AssetForwarder.Contract.PauseStakeAmountMin(&_AssetForwarder.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AssetForwarder *AssetForwarderCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AssetForwarder *AssetForwarderSession) Paused() (bool, error) {
	return _AssetForwarder.Contract.Paused(&_AssetForwarder.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AssetForwarder *AssetForwarderCallerSession) Paused() (bool, error) {
	return _AssetForwarder.Contract.Paused(&_AssetForwarder.CallOpts)
}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_AssetForwarder *AssetForwarderCaller) RouterMiddlewareBase(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "routerMiddlewareBase")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_AssetForwarder *AssetForwarderSession) RouterMiddlewareBase() ([32]byte, error) {
	return _AssetForwarder.Contract.RouterMiddlewareBase(&_AssetForwarder.CallOpts)
}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_AssetForwarder *AssetForwarderCallerSession) RouterMiddlewareBase() ([32]byte, error) {
	return _AssetForwarder.Contract.RouterMiddlewareBase(&_AssetForwarder.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_AssetForwarder *AssetForwarderCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_AssetForwarder *AssetForwarderSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _AssetForwarder.Contract.SupportsInterface(&_AssetForwarder.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_AssetForwarder *AssetForwarderCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _AssetForwarder.Contract.SupportsInterface(&_AssetForwarder.CallOpts, interfaceId)
}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_AssetForwarder *AssetForwarderCaller) TokenMessenger(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "tokenMessenger")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_AssetForwarder *AssetForwarderSession) TokenMessenger() (common.Address, error) {
	return _AssetForwarder.Contract.TokenMessenger(&_AssetForwarder.CallOpts)
}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_AssetForwarder *AssetForwarderCallerSession) TokenMessenger() (common.Address, error) {
	return _AssetForwarder.Contract.TokenMessenger(&_AssetForwarder.CallOpts)
}

// TotalStakedAmount is a free data retrieval call binding the contract method 0x567e98f9.
//
// Solidity: function totalStakedAmount() view returns(uint256)
func (_AssetForwarder *AssetForwarderCaller) TotalStakedAmount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "totalStakedAmount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalStakedAmount is a free data retrieval call binding the contract method 0x567e98f9.
//
// Solidity: function totalStakedAmount() view returns(uint256)
func (_AssetForwarder *AssetForwarderSession) TotalStakedAmount() (*big.Int, error) {
	return _AssetForwarder.Contract.TotalStakedAmount(&_AssetForwarder.CallOpts)
}

// TotalStakedAmount is a free data retrieval call binding the contract method 0x567e98f9.
//
// Solidity: function totalStakedAmount() view returns(uint256)
func (_AssetForwarder *AssetForwarderCallerSession) TotalStakedAmount() (*big.Int, error) {
	return _AssetForwarder.Contract.TotalStakedAmount(&_AssetForwarder.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_AssetForwarder *AssetForwarderCaller) Usdc(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "usdc")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_AssetForwarder *AssetForwarderSession) Usdc() (common.Address, error) {
	return _AssetForwarder.Contract.Usdc(&_AssetForwarder.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_AssetForwarder *AssetForwarderCallerSession) Usdc() (common.Address, error) {
	return _AssetForwarder.Contract.Usdc(&_AssetForwarder.CallOpts)
}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_AssetForwarder *AssetForwarderCaller) WrappedNativeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AssetForwarder.contract.Call(opts, &out, "wrappedNativeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_AssetForwarder *AssetForwarderSession) WrappedNativeToken() (common.Address, error) {
	return _AssetForwarder.Contract.WrappedNativeToken(&_AssetForwarder.CallOpts)
}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_AssetForwarder *AssetForwarderCallerSession) WrappedNativeToken() (common.Address, error) {
	return _AssetForwarder.Contract.WrappedNativeToken(&_AssetForwarder.CallOpts)
}

// CommunityPause is a paid mutator transaction binding the contract method 0x6696821b.
//
// Solidity: function communityPause() payable returns()
func (_AssetForwarder *AssetForwarderTransactor) CommunityPause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "communityPause")
}

// CommunityPause is a paid mutator transaction binding the contract method 0x6696821b.
//
// Solidity: function communityPause() payable returns()
func (_AssetForwarder *AssetForwarderSession) CommunityPause() (*types.Transaction, error) {
	return _AssetForwarder.Contract.CommunityPause(&_AssetForwarder.TransactOpts)
}

// CommunityPause is a paid mutator transaction binding the contract method 0x6696821b.
//
// Solidity: function communityPause() payable returns()
func (_AssetForwarder *AssetForwarderTransactorSession) CommunityPause() (*types.Transaction, error) {
	return _AssetForwarder.Contract.CommunityPause(&_AssetForwarder.TransactOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.GrantRole(&_AssetForwarder.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.GrantRole(&_AssetForwarder.TransactOpts, role, account)
}

// IDeposit is a paid mutator transaction binding the contract method 0xbf28ae63.
//
// Solidity: function iDeposit(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_AssetForwarder *AssetForwarderTransactor) IDeposit(opts *bind.TransactOpts, partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "iDeposit", partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// IDeposit is a paid mutator transaction binding the contract method 0xbf28ae63.
//
// Solidity: function iDeposit(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_AssetForwarder *AssetForwarderSession) IDeposit(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IDeposit(&_AssetForwarder.TransactOpts, partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// IDeposit is a paid mutator transaction binding the contract method 0xbf28ae63.
//
// Solidity: function iDeposit(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_AssetForwarder *AssetForwarderTransactorSession) IDeposit(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IDeposit(&_AssetForwarder.TransactOpts, partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_AssetForwarder *AssetForwarderTransactor) IDepositInfoUpdate(opts *bind.TransactOpts, srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "iDepositInfoUpdate", srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_AssetForwarder *AssetForwarderSession) IDepositInfoUpdate(srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IDepositInfoUpdate(&_AssetForwarder.TransactOpts, srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_AssetForwarder *AssetForwarderTransactorSession) IDepositInfoUpdate(srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IDepositInfoUpdate(&_AssetForwarder.TransactOpts, srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x5929aab4.
//
// Solidity: function iDepositMessage(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount, bytes message) payable returns()
func (_AssetForwarder *AssetForwarderTransactor) IDepositMessage(opts *bind.TransactOpts, partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int, message []byte) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "iDepositMessage", partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount, message)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x5929aab4.
//
// Solidity: function iDepositMessage(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount, bytes message) payable returns()
func (_AssetForwarder *AssetForwarderSession) IDepositMessage(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int, message []byte) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IDepositMessage(&_AssetForwarder.TransactOpts, partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount, message)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x5929aab4.
//
// Solidity: function iDepositMessage(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount, bytes message) payable returns()
func (_AssetForwarder *AssetForwarderTransactorSession) IDepositMessage(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int, message []byte) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IDepositMessage(&_AssetForwarder.TransactOpts, partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount, message)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0x3e28c7d2.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount) payable returns()
func (_AssetForwarder *AssetForwarderTransactor) IDepositUSDC(opts *bind.TransactOpts, partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "iDepositUSDC", partnerId, destChainIdBytes, recipient, amount)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0x3e28c7d2.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount) payable returns()
func (_AssetForwarder *AssetForwarderSession) IDepositUSDC(partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IDepositUSDC(&_AssetForwarder.TransactOpts, partnerId, destChainIdBytes, recipient, amount)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0x3e28c7d2.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount) payable returns()
func (_AssetForwarder *AssetForwarderTransactorSession) IDepositUSDC(partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IDepositUSDC(&_AssetForwarder.TransactOpts, partnerId, destChainIdBytes, recipient, amount)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_AssetForwarder *AssetForwarderTransactor) IReceive(opts *bind.TransactOpts, requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "iReceive", requestSender, packet, arg2)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_AssetForwarder *AssetForwarderSession) IReceive(requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IReceive(&_AssetForwarder.TransactOpts, requestSender, packet, arg2)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_AssetForwarder *AssetForwarderTransactorSession) IReceive(requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IReceive(&_AssetForwarder.TransactOpts, requestSender, packet, arg2)
}

// IRelay is a paid mutator transaction binding the contract method 0x28a8da26.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_AssetForwarder *AssetForwarderTransactor) IRelay(opts *bind.TransactOpts, relayData IAssetForwarderRelayData, forwarderRouterAddress string) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "iRelay", relayData, forwarderRouterAddress)
}

// IRelay is a paid mutator transaction binding the contract method 0x28a8da26.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_AssetForwarder *AssetForwarderSession) IRelay(relayData IAssetForwarderRelayData, forwarderRouterAddress string) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IRelay(&_AssetForwarder.TransactOpts, relayData, forwarderRouterAddress)
}

// IRelay is a paid mutator transaction binding the contract method 0x28a8da26.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_AssetForwarder *AssetForwarderTransactorSession) IRelay(relayData IAssetForwarderRelayData, forwarderRouterAddress string) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IRelay(&_AssetForwarder.TransactOpts, relayData, forwarderRouterAddress)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x3e52bc62.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_AssetForwarder *AssetForwarderTransactor) IRelayMessage(opts *bind.TransactOpts, relayData IAssetForwarderRelayDataMessage, forwarderRouterAddress string) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "iRelayMessage", relayData, forwarderRouterAddress)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x3e52bc62.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_AssetForwarder *AssetForwarderSession) IRelayMessage(relayData IAssetForwarderRelayDataMessage, forwarderRouterAddress string) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IRelayMessage(&_AssetForwarder.TransactOpts, relayData, forwarderRouterAddress)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x3e52bc62.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_AssetForwarder *AssetForwarderTransactorSession) IRelayMessage(relayData IAssetForwarderRelayDataMessage, forwarderRouterAddress string) (*types.Transaction, error) {
	return _AssetForwarder.Contract.IRelayMessage(&_AssetForwarder.TransactOpts, relayData, forwarderRouterAddress)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_AssetForwarder *AssetForwarderTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_AssetForwarder *AssetForwarderSession) Pause() (*types.Transaction, error) {
	return _AssetForwarder.Contract.Pause(&_AssetForwarder.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_AssetForwarder *AssetForwarderTransactorSession) Pause() (*types.Transaction, error) {
	return _AssetForwarder.Contract.Pause(&_AssetForwarder.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.RenounceRole(&_AssetForwarder.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.RenounceRole(&_AssetForwarder.TransactOpts, role, account)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_AssetForwarder *AssetForwarderTransactor) Rescue(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "rescue", token)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_AssetForwarder *AssetForwarderSession) Rescue(token common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.Rescue(&_AssetForwarder.TransactOpts, token)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_AssetForwarder *AssetForwarderTransactorSession) Rescue(token common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.Rescue(&_AssetForwarder.TransactOpts, token)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.RevokeRole(&_AssetForwarder.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_AssetForwarder *AssetForwarderTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.RevokeRole(&_AssetForwarder.TransactOpts, role, account)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x0171958a.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256,bool)[] _destDetails) returns()
func (_AssetForwarder *AssetForwarderTransactor) SetDestDetails(opts *bind.TransactOpts, _destChainIdBytes [][32]byte, _destDetails []IAssetForwarderDestDetails) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "setDestDetails", _destChainIdBytes, _destDetails)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x0171958a.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256,bool)[] _destDetails) returns()
func (_AssetForwarder *AssetForwarderSession) SetDestDetails(_destChainIdBytes [][32]byte, _destDetails []IAssetForwarderDestDetails) (*types.Transaction, error) {
	return _AssetForwarder.Contract.SetDestDetails(&_AssetForwarder.TransactOpts, _destChainIdBytes, _destDetails)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x0171958a.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256,bool)[] _destDetails) returns()
func (_AssetForwarder *AssetForwarderTransactorSession) SetDestDetails(_destChainIdBytes [][32]byte, _destDetails []IAssetForwarderDestDetails) (*types.Transaction, error) {
	return _AssetForwarder.Contract.SetDestDetails(&_AssetForwarder.TransactOpts, _destChainIdBytes, _destDetails)
}

// ToggleCommunityPause is a paid mutator transaction binding the contract method 0xf627df94.
//
// Solidity: function toggleCommunityPause() returns()
func (_AssetForwarder *AssetForwarderTransactor) ToggleCommunityPause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "toggleCommunityPause")
}

// ToggleCommunityPause is a paid mutator transaction binding the contract method 0xf627df94.
//
// Solidity: function toggleCommunityPause() returns()
func (_AssetForwarder *AssetForwarderSession) ToggleCommunityPause() (*types.Transaction, error) {
	return _AssetForwarder.Contract.ToggleCommunityPause(&_AssetForwarder.TransactOpts)
}

// ToggleCommunityPause is a paid mutator transaction binding the contract method 0xf627df94.
//
// Solidity: function toggleCommunityPause() returns()
func (_AssetForwarder *AssetForwarderTransactorSession) ToggleCommunityPause() (*types.Transaction, error) {
	return _AssetForwarder.Contract.ToggleCommunityPause(&_AssetForwarder.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_AssetForwarder *AssetForwarderTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_AssetForwarder *AssetForwarderSession) Unpause() (*types.Transaction, error) {
	return _AssetForwarder.Contract.Unpause(&_AssetForwarder.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_AssetForwarder *AssetForwarderTransactorSession) Unpause() (*types.Transaction, error) {
	return _AssetForwarder.Contract.Unpause(&_AssetForwarder.TransactOpts)
}

// Update is a paid mutator transaction binding the contract method 0x5ac62700.
//
// Solidity: function update(uint256 index, address _gatewayContract, bytes _routerMiddlewareBase, uint256 minPauseStakeAmount, uint256 maxPauseStakeAmount) returns()
func (_AssetForwarder *AssetForwarderTransactor) Update(opts *bind.TransactOpts, index *big.Int, _gatewayContract common.Address, _routerMiddlewareBase []byte, minPauseStakeAmount *big.Int, maxPauseStakeAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "update", index, _gatewayContract, _routerMiddlewareBase, minPauseStakeAmount, maxPauseStakeAmount)
}

// Update is a paid mutator transaction binding the contract method 0x5ac62700.
//
// Solidity: function update(uint256 index, address _gatewayContract, bytes _routerMiddlewareBase, uint256 minPauseStakeAmount, uint256 maxPauseStakeAmount) returns()
func (_AssetForwarder *AssetForwarderSession) Update(index *big.Int, _gatewayContract common.Address, _routerMiddlewareBase []byte, minPauseStakeAmount *big.Int, maxPauseStakeAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.Contract.Update(&_AssetForwarder.TransactOpts, index, _gatewayContract, _routerMiddlewareBase, minPauseStakeAmount, maxPauseStakeAmount)
}

// Update is a paid mutator transaction binding the contract method 0x5ac62700.
//
// Solidity: function update(uint256 index, address _gatewayContract, bytes _routerMiddlewareBase, uint256 minPauseStakeAmount, uint256 maxPauseStakeAmount) returns()
func (_AssetForwarder *AssetForwarderTransactorSession) Update(index *big.Int, _gatewayContract common.Address, _routerMiddlewareBase []byte, minPauseStakeAmount *big.Int, maxPauseStakeAmount *big.Int) (*types.Transaction, error) {
	return _AssetForwarder.Contract.Update(&_AssetForwarder.TransactOpts, index, _gatewayContract, _routerMiddlewareBase, minPauseStakeAmount, maxPauseStakeAmount)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_AssetForwarder *AssetForwarderTransactor) UpdateChainId(opts *bind.TransactOpts, _newChainId string) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "updateChainId", _newChainId)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_AssetForwarder *AssetForwarderSession) UpdateChainId(_newChainId string) (*types.Transaction, error) {
	return _AssetForwarder.Contract.UpdateChainId(&_AssetForwarder.TransactOpts, _newChainId)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_AssetForwarder *AssetForwarderTransactorSession) UpdateChainId(_newChainId string) (*types.Transaction, error) {
	return _AssetForwarder.Contract.UpdateChainId(&_AssetForwarder.TransactOpts, _newChainId)
}

// UpdateTokenMessenger is a paid mutator transaction binding the contract method 0x78e0f9bd.
//
// Solidity: function updateTokenMessenger(address _tokenMessenger) returns()
func (_AssetForwarder *AssetForwarderTransactor) UpdateTokenMessenger(opts *bind.TransactOpts, _tokenMessenger common.Address) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "updateTokenMessenger", _tokenMessenger)
}

// UpdateTokenMessenger is a paid mutator transaction binding the contract method 0x78e0f9bd.
//
// Solidity: function updateTokenMessenger(address _tokenMessenger) returns()
func (_AssetForwarder *AssetForwarderSession) UpdateTokenMessenger(_tokenMessenger common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.UpdateTokenMessenger(&_AssetForwarder.TransactOpts, _tokenMessenger)
}

// UpdateTokenMessenger is a paid mutator transaction binding the contract method 0x78e0f9bd.
//
// Solidity: function updateTokenMessenger(address _tokenMessenger) returns()
func (_AssetForwarder *AssetForwarderTransactorSession) UpdateTokenMessenger(_tokenMessenger common.Address) (*types.Transaction, error) {
	return _AssetForwarder.Contract.UpdateTokenMessenger(&_AssetForwarder.TransactOpts, _tokenMessenger)
}

// WithdrawStakeAmount is a paid mutator transaction binding the contract method 0x8a27fecb.
//
// Solidity: function withdrawStakeAmount() returns()
func (_AssetForwarder *AssetForwarderTransactor) WithdrawStakeAmount(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AssetForwarder.contract.Transact(opts, "withdrawStakeAmount")
}

// WithdrawStakeAmount is a paid mutator transaction binding the contract method 0x8a27fecb.
//
// Solidity: function withdrawStakeAmount() returns()
func (_AssetForwarder *AssetForwarderSession) WithdrawStakeAmount() (*types.Transaction, error) {
	return _AssetForwarder.Contract.WithdrawStakeAmount(&_AssetForwarder.TransactOpts)
}

// WithdrawStakeAmount is a paid mutator transaction binding the contract method 0x8a27fecb.
//
// Solidity: function withdrawStakeAmount() returns()
func (_AssetForwarder *AssetForwarderTransactorSession) WithdrawStakeAmount() (*types.Transaction, error) {
	return _AssetForwarder.Contract.WithdrawStakeAmount(&_AssetForwarder.TransactOpts)
}

// AssetForwarderCommunityPausedIterator is returned from FilterCommunityPaused and is used to iterate over the raw logs and unpacked data for CommunityPaused events raised by the AssetForwarder contract.
type AssetForwarderCommunityPausedIterator struct {
	Event *AssetForwarderCommunityPaused // Event containing the contract specifics and raw log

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
func (it *AssetForwarderCommunityPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderCommunityPaused)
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
		it.Event = new(AssetForwarderCommunityPaused)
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
func (it *AssetForwarderCommunityPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderCommunityPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderCommunityPaused represents a CommunityPaused event raised by the AssetForwarder contract.
type AssetForwarderCommunityPaused struct {
	Pauser       common.Address
	StakedAmount *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCommunityPaused is a free log retrieval operation binding the contract event 0x9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d.
//
// Solidity: event CommunityPaused(address indexed pauser, uint256 stakedAmount)
func (_AssetForwarder *AssetForwarderFilterer) FilterCommunityPaused(opts *bind.FilterOpts, pauser []common.Address) (*AssetForwarderCommunityPausedIterator, error) {

	var pauserRule []interface{}
	for _, pauserItem := range pauser {
		pauserRule = append(pauserRule, pauserItem)
	}

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "CommunityPaused", pauserRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderCommunityPausedIterator{contract: _AssetForwarder.contract, event: "CommunityPaused", logs: logs, sub: sub}, nil
}

// WatchCommunityPaused is a free log subscription operation binding the contract event 0x9593b43c20e09177a4170170ac564123ad8138e040e21eec96d1ae9db9ee5d6d.
//
// Solidity: event CommunityPaused(address indexed pauser, uint256 stakedAmount)
func (_AssetForwarder *AssetForwarderFilterer) WatchCommunityPaused(opts *bind.WatchOpts, sink chan<- *AssetForwarderCommunityPaused, pauser []common.Address) (event.Subscription, error) {

	var pauserRule []interface{}
	for _, pauserItem := range pauser {
		pauserRule = append(pauserRule, pauserItem)
	}

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "CommunityPaused", pauserRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderCommunityPaused)
				if err := _AssetForwarder.contract.UnpackLog(event, "CommunityPaused", log); err != nil {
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
func (_AssetForwarder *AssetForwarderFilterer) ParseCommunityPaused(log types.Log) (*AssetForwarderCommunityPaused, error) {
	event := new(AssetForwarderCommunityPaused)
	if err := _AssetForwarder.contract.UnpackLog(event, "CommunityPaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderDepositInfoUpdateIterator is returned from FilterDepositInfoUpdate and is used to iterate over the raw logs and unpacked data for DepositInfoUpdate events raised by the AssetForwarder contract.
type AssetForwarderDepositInfoUpdateIterator struct {
	Event *AssetForwarderDepositInfoUpdate // Event containing the contract specifics and raw log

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
func (it *AssetForwarderDepositInfoUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderDepositInfoUpdate)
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
		it.Event = new(AssetForwarderDepositInfoUpdate)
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
func (it *AssetForwarderDepositInfoUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderDepositInfoUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderDepositInfoUpdate represents a DepositInfoUpdate event raised by the AssetForwarder contract.
type AssetForwarderDepositInfoUpdate struct {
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
func (_AssetForwarder *AssetForwarderFilterer) FilterDepositInfoUpdate(opts *bind.FilterOpts) (*AssetForwarderDepositInfoUpdateIterator, error) {

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "DepositInfoUpdate")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderDepositInfoUpdateIterator{contract: _AssetForwarder.contract, event: "DepositInfoUpdate", logs: logs, sub: sub}, nil
}

// WatchDepositInfoUpdate is a free log subscription operation binding the contract event 0x86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal, address depositor)
func (_AssetForwarder *AssetForwarderFilterer) WatchDepositInfoUpdate(opts *bind.WatchOpts, sink chan<- *AssetForwarderDepositInfoUpdate) (event.Subscription, error) {

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "DepositInfoUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderDepositInfoUpdate)
				if err := _AssetForwarder.contract.UnpackLog(event, "DepositInfoUpdate", log); err != nil {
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
func (_AssetForwarder *AssetForwarderFilterer) ParseDepositInfoUpdate(log types.Log) (*AssetForwarderDepositInfoUpdate, error) {
	event := new(AssetForwarderDepositInfoUpdate)
	if err := _AssetForwarder.contract.UnpackLog(event, "DepositInfoUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderFundsDepositedIterator is returned from FilterFundsDeposited and is used to iterate over the raw logs and unpacked data for FundsDeposited events raised by the AssetForwarder contract.
type AssetForwarderFundsDepositedIterator struct {
	Event *AssetForwarderFundsDeposited // Event containing the contract specifics and raw log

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
func (it *AssetForwarderFundsDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderFundsDeposited)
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
		it.Event = new(AssetForwarderFundsDeposited)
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
func (it *AssetForwarderFundsDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderFundsDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderFundsDeposited represents a FundsDeposited event raised by the AssetForwarder contract.
type AssetForwarderFundsDeposited struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DestAmount       *big.Int
	DepositId        *big.Int
	SrcToken         common.Address
	Recipient        []byte
	Depositor        common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFundsDeposited is a free log retrieval operation binding the contract event 0x3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_AssetForwarder *AssetForwarderFilterer) FilterFundsDeposited(opts *bind.FilterOpts) (*AssetForwarderFundsDepositedIterator, error) {

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderFundsDepositedIterator{contract: _AssetForwarder.contract, event: "FundsDeposited", logs: logs, sub: sub}, nil
}

// WatchFundsDeposited is a free log subscription operation binding the contract event 0x3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_AssetForwarder *AssetForwarderFilterer) WatchFundsDeposited(opts *bind.WatchOpts, sink chan<- *AssetForwarderFundsDeposited) (event.Subscription, error) {

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderFundsDeposited)
				if err := _AssetForwarder.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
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

// ParseFundsDeposited is a log parse operation binding the contract event 0x3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_AssetForwarder *AssetForwarderFilterer) ParseFundsDeposited(log types.Log) (*AssetForwarderFundsDeposited, error) {
	event := new(AssetForwarderFundsDeposited)
	if err := _AssetForwarder.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderFundsDepositedWithMessageIterator is returned from FilterFundsDepositedWithMessage and is used to iterate over the raw logs and unpacked data for FundsDepositedWithMessage events raised by the AssetForwarder contract.
type AssetForwarderFundsDepositedWithMessageIterator struct {
	Event *AssetForwarderFundsDepositedWithMessage // Event containing the contract specifics and raw log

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
func (it *AssetForwarderFundsDepositedWithMessageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderFundsDepositedWithMessage)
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
		it.Event = new(AssetForwarderFundsDepositedWithMessage)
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
func (it *AssetForwarderFundsDepositedWithMessageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderFundsDepositedWithMessageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderFundsDepositedWithMessage represents a FundsDepositedWithMessage event raised by the AssetForwarder contract.
type AssetForwarderFundsDepositedWithMessage struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DestAmount       *big.Int
	DepositId        *big.Int
	SrcToken         common.Address
	Recipient        []byte
	Depositor        common.Address
	Message          []byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFundsDepositedWithMessage is a free log retrieval operation binding the contract event 0x044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes message)
func (_AssetForwarder *AssetForwarderFilterer) FilterFundsDepositedWithMessage(opts *bind.FilterOpts) (*AssetForwarderFundsDepositedWithMessageIterator, error) {

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "FundsDepositedWithMessage")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderFundsDepositedWithMessageIterator{contract: _AssetForwarder.contract, event: "FundsDepositedWithMessage", logs: logs, sub: sub}, nil
}

// WatchFundsDepositedWithMessage is a free log subscription operation binding the contract event 0x044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes message)
func (_AssetForwarder *AssetForwarderFilterer) WatchFundsDepositedWithMessage(opts *bind.WatchOpts, sink chan<- *AssetForwarderFundsDepositedWithMessage) (event.Subscription, error) {

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "FundsDepositedWithMessage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderFundsDepositedWithMessage)
				if err := _AssetForwarder.contract.UnpackLog(event, "FundsDepositedWithMessage", log); err != nil {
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

// ParseFundsDepositedWithMessage is a log parse operation binding the contract event 0x044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes message)
func (_AssetForwarder *AssetForwarderFilterer) ParseFundsDepositedWithMessage(log types.Log) (*AssetForwarderFundsDepositedWithMessage, error) {
	event := new(AssetForwarderFundsDepositedWithMessage)
	if err := _AssetForwarder.contract.UnpackLog(event, "FundsDepositedWithMessage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderFundsPaidIterator is returned from FilterFundsPaid and is used to iterate over the raw logs and unpacked data for FundsPaid events raised by the AssetForwarder contract.
type AssetForwarderFundsPaidIterator struct {
	Event *AssetForwarderFundsPaid // Event containing the contract specifics and raw log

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
func (it *AssetForwarderFundsPaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderFundsPaid)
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
		it.Event = new(AssetForwarderFundsPaid)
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
func (it *AssetForwarderFundsPaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderFundsPaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderFundsPaid represents a FundsPaid event raised by the AssetForwarder contract.
type AssetForwarderFundsPaid struct {
	MessageHash            [32]byte
	Forwarder              common.Address
	Nonce                  *big.Int
	ForwarderRouterAddress string
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterFundsPaid is a free log retrieval operation binding the contract event 0x99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e4.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress)
func (_AssetForwarder *AssetForwarderFilterer) FilterFundsPaid(opts *bind.FilterOpts) (*AssetForwarderFundsPaidIterator, error) {

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderFundsPaidIterator{contract: _AssetForwarder.contract, event: "FundsPaid", logs: logs, sub: sub}, nil
}

// WatchFundsPaid is a free log subscription operation binding the contract event 0x99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e4.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress)
func (_AssetForwarder *AssetForwarderFilterer) WatchFundsPaid(opts *bind.WatchOpts, sink chan<- *AssetForwarderFundsPaid) (event.Subscription, error) {

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderFundsPaid)
				if err := _AssetForwarder.contract.UnpackLog(event, "FundsPaid", log); err != nil {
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

// ParseFundsPaid is a log parse operation binding the contract event 0x99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e4.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress)
func (_AssetForwarder *AssetForwarderFilterer) ParseFundsPaid(log types.Log) (*AssetForwarderFundsPaid, error) {
	event := new(AssetForwarderFundsPaid)
	if err := _AssetForwarder.contract.UnpackLog(event, "FundsPaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderFundsPaidWithMessageIterator is returned from FilterFundsPaidWithMessage and is used to iterate over the raw logs and unpacked data for FundsPaidWithMessage events raised by the AssetForwarder contract.
type AssetForwarderFundsPaidWithMessageIterator struct {
	Event *AssetForwarderFundsPaidWithMessage // Event containing the contract specifics and raw log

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
func (it *AssetForwarderFundsPaidWithMessageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderFundsPaidWithMessage)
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
		it.Event = new(AssetForwarderFundsPaidWithMessage)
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
func (it *AssetForwarderFundsPaidWithMessageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderFundsPaidWithMessageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderFundsPaidWithMessage represents a FundsPaidWithMessage event raised by the AssetForwarder contract.
type AssetForwarderFundsPaidWithMessage struct {
	MessageHash            [32]byte
	Forwarder              common.Address
	Nonce                  *big.Int
	ForwarderRouterAddress string
	ExecFlag               bool
	ExecData               []byte
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterFundsPaidWithMessage is a free log retrieval operation binding the contract event 0xf251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress, bool execFlag, bytes execData)
func (_AssetForwarder *AssetForwarderFilterer) FilterFundsPaidWithMessage(opts *bind.FilterOpts) (*AssetForwarderFundsPaidWithMessageIterator, error) {

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "FundsPaidWithMessage")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderFundsPaidWithMessageIterator{contract: _AssetForwarder.contract, event: "FundsPaidWithMessage", logs: logs, sub: sub}, nil
}

// WatchFundsPaidWithMessage is a free log subscription operation binding the contract event 0xf251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress, bool execFlag, bytes execData)
func (_AssetForwarder *AssetForwarderFilterer) WatchFundsPaidWithMessage(opts *bind.WatchOpts, sink chan<- *AssetForwarderFundsPaidWithMessage) (event.Subscription, error) {

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "FundsPaidWithMessage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderFundsPaidWithMessage)
				if err := _AssetForwarder.contract.UnpackLog(event, "FundsPaidWithMessage", log); err != nil {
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

// ParseFundsPaidWithMessage is a log parse operation binding the contract event 0xf251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress, bool execFlag, bytes execData)
func (_AssetForwarder *AssetForwarderFilterer) ParseFundsPaidWithMessage(log types.Log) (*AssetForwarderFundsPaidWithMessage, error) {
	event := new(AssetForwarderFundsPaidWithMessage)
	if err := _AssetForwarder.contract.UnpackLog(event, "FundsPaidWithMessage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the AssetForwarder contract.
type AssetForwarderPausedIterator struct {
	Event *AssetForwarderPaused // Event containing the contract specifics and raw log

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
func (it *AssetForwarderPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderPaused)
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
		it.Event = new(AssetForwarderPaused)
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
func (it *AssetForwarderPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderPaused represents a Paused event raised by the AssetForwarder contract.
type AssetForwarderPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_AssetForwarder *AssetForwarderFilterer) FilterPaused(opts *bind.FilterOpts) (*AssetForwarderPausedIterator, error) {

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderPausedIterator{contract: _AssetForwarder.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_AssetForwarder *AssetForwarderFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *AssetForwarderPaused) (event.Subscription, error) {

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderPaused)
				if err := _AssetForwarder.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_AssetForwarder *AssetForwarderFilterer) ParsePaused(log types.Log) (*AssetForwarderPaused, error) {
	event := new(AssetForwarderPaused)
	if err := _AssetForwarder.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the AssetForwarder contract.
type AssetForwarderRoleAdminChangedIterator struct {
	Event *AssetForwarderRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *AssetForwarderRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderRoleAdminChanged)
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
		it.Event = new(AssetForwarderRoleAdminChanged)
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
func (it *AssetForwarderRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderRoleAdminChanged represents a RoleAdminChanged event raised by the AssetForwarder contract.
type AssetForwarderRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_AssetForwarder *AssetForwarderFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*AssetForwarderRoleAdminChangedIterator, error) {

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

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderRoleAdminChangedIterator{contract: _AssetForwarder.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_AssetForwarder *AssetForwarderFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *AssetForwarderRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderRoleAdminChanged)
				if err := _AssetForwarder.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_AssetForwarder *AssetForwarderFilterer) ParseRoleAdminChanged(log types.Log) (*AssetForwarderRoleAdminChanged, error) {
	event := new(AssetForwarderRoleAdminChanged)
	if err := _AssetForwarder.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the AssetForwarder contract.
type AssetForwarderRoleGrantedIterator struct {
	Event *AssetForwarderRoleGranted // Event containing the contract specifics and raw log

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
func (it *AssetForwarderRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderRoleGranted)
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
		it.Event = new(AssetForwarderRoleGranted)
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
func (it *AssetForwarderRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderRoleGranted represents a RoleGranted event raised by the AssetForwarder contract.
type AssetForwarderRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarder *AssetForwarderFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*AssetForwarderRoleGrantedIterator, error) {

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

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderRoleGrantedIterator{contract: _AssetForwarder.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarder *AssetForwarderFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *AssetForwarderRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderRoleGranted)
				if err := _AssetForwarder.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_AssetForwarder *AssetForwarderFilterer) ParseRoleGranted(log types.Log) (*AssetForwarderRoleGranted, error) {
	event := new(AssetForwarderRoleGranted)
	if err := _AssetForwarder.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the AssetForwarder contract.
type AssetForwarderRoleRevokedIterator struct {
	Event *AssetForwarderRoleRevoked // Event containing the contract specifics and raw log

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
func (it *AssetForwarderRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderRoleRevoked)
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
		it.Event = new(AssetForwarderRoleRevoked)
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
func (it *AssetForwarderRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderRoleRevoked represents a RoleRevoked event raised by the AssetForwarder contract.
type AssetForwarderRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarder *AssetForwarderFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*AssetForwarderRoleRevokedIterator, error) {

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

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &AssetForwarderRoleRevokedIterator{contract: _AssetForwarder.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_AssetForwarder *AssetForwarderFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *AssetForwarderRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderRoleRevoked)
				if err := _AssetForwarder.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_AssetForwarder *AssetForwarderFilterer) ParseRoleRevoked(log types.Log) (*AssetForwarderRoleRevoked, error) {
	event := new(AssetForwarderRoleRevoked)
	if err := _AssetForwarder.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the AssetForwarder contract.
type AssetForwarderUnpausedIterator struct {
	Event *AssetForwarderUnpaused // Event containing the contract specifics and raw log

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
func (it *AssetForwarderUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderUnpaused)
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
		it.Event = new(AssetForwarderUnpaused)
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
func (it *AssetForwarderUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderUnpaused represents a Unpaused event raised by the AssetForwarder contract.
type AssetForwarderUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_AssetForwarder *AssetForwarderFilterer) FilterUnpaused(opts *bind.FilterOpts) (*AssetForwarderUnpausedIterator, error) {

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderUnpausedIterator{contract: _AssetForwarder.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_AssetForwarder *AssetForwarderFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *AssetForwarderUnpaused) (event.Subscription, error) {

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderUnpaused)
				if err := _AssetForwarder.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_AssetForwarder *AssetForwarderFilterer) ParseUnpaused(log types.Log) (*AssetForwarderUnpaused, error) {
	event := new(AssetForwarderUnpaused)
	if err := _AssetForwarder.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AssetForwarderIUSDCDepositedIterator is returned from FilterIUSDCDeposited and is used to iterate over the raw logs and unpacked data for IUSDCDeposited events raised by the AssetForwarder contract.
type AssetForwarderIUSDCDepositedIterator struct {
	Event *AssetForwarderIUSDCDeposited // Event containing the contract specifics and raw log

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
func (it *AssetForwarderIUSDCDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AssetForwarderIUSDCDeposited)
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
		it.Event = new(AssetForwarderIUSDCDeposited)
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
func (it *AssetForwarderIUSDCDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AssetForwarderIUSDCDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AssetForwarderIUSDCDeposited represents a IUSDCDeposited event raised by the AssetForwarder contract.
type AssetForwarderIUSDCDeposited struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DepositId        *big.Int
	UsdcNonce        *big.Int
	SrcToken         common.Address
	Recipient        [32]byte
	Depositor        common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterIUSDCDeposited is a free log retrieval operation binding the contract event 0xfd1586e72406273d194477e178f4b51b1d4989f416771d471d97a514d188d4e1.
//
// Solidity: event iUSDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes32 recipient, address depositor)
func (_AssetForwarder *AssetForwarderFilterer) FilterIUSDCDeposited(opts *bind.FilterOpts) (*AssetForwarderIUSDCDepositedIterator, error) {

	logs, sub, err := _AssetForwarder.contract.FilterLogs(opts, "iUSDCDeposited")
	if err != nil {
		return nil, err
	}
	return &AssetForwarderIUSDCDepositedIterator{contract: _AssetForwarder.contract, event: "iUSDCDeposited", logs: logs, sub: sub}, nil
}

// WatchIUSDCDeposited is a free log subscription operation binding the contract event 0xfd1586e72406273d194477e178f4b51b1d4989f416771d471d97a514d188d4e1.
//
// Solidity: event iUSDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes32 recipient, address depositor)
func (_AssetForwarder *AssetForwarderFilterer) WatchIUSDCDeposited(opts *bind.WatchOpts, sink chan<- *AssetForwarderIUSDCDeposited) (event.Subscription, error) {

	logs, sub, err := _AssetForwarder.contract.WatchLogs(opts, "iUSDCDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AssetForwarderIUSDCDeposited)
				if err := _AssetForwarder.contract.UnpackLog(event, "iUSDCDeposited", log); err != nil {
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

// ParseIUSDCDeposited is a log parse operation binding the contract event 0xfd1586e72406273d194477e178f4b51b1d4989f416771d471d97a514d188d4e1.
//
// Solidity: event iUSDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes32 recipient, address depositor)
func (_AssetForwarder *AssetForwarderFilterer) ParseIUSDCDeposited(log types.Log) (*AssetForwarderIUSDCDeposited, error) {
	event := new(AssetForwarderIUSDCDeposited)
	if err := _AssetForwarder.contract.UnpackLog(event, "iUSDCDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
