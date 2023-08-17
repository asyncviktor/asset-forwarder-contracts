// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package Voyager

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

// IVoyagerDestDetails is an auto generated low-level Go binding around an user-defined struct.
type IVoyagerDestDetails struct {
	DomainId uint32
	Fee      *big.Int
}

// IVoyagerRelayData is an auto generated low-level Go binding around an user-defined struct.
type IVoyagerRelayData struct {
	Amount     *big.Int
	SrcChainId [32]byte
	DepositId  *big.Int
	DestToken  common.Address
	Recipient  common.Address
	Depositor  []byte
}

// IVoyagerRelayDataMessage is an auto generated low-level Go binding around an user-defined struct.
type IVoyagerRelayDataMessage struct {
	Amount     *big.Int
	SrcChainId [32]byte
	DepositId  *big.Int
	DestToken  common.Address
	Recipient  common.Address
	Depositor  []byte
	Message    []byte
}

// VoyagerMetaData contains all meta data concerning the Voyager contract.
var VoyagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wrappedNativeTokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_gatewayContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_usdcAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenMessenger\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"_chainId\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_minGasThreshhold\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AmountTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidGateway\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRefundData\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRequestSender\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MessageAlreadyExecuted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MessageExcecutionFailedWithLowGas\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"eventNonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"initiatewithdrawal\",\"type\":\"bool\"}],\"name\":\"DepositInfoUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"FundsDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"name\":\"FundsDepositedWithMessage\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"}],\"name\":\"FundsPaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"execFlag\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"execData\",\"type\":\"bytes\"}],\"name\":\"FundsPaidWithMessage\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"usdcNonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"USDCDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"HANDLE_VOYAGER_MESSAGE_SELECTOR\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_TRANSFER_SIZE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_GAS_THRESHHOLD\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSER\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"RESOURCE_SETTER\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"chainId\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositNonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"executeRecord\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gatewayContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"}],\"name\":\"iDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"initiatewithdrawal\",\"type\":\"bool\"}],\"name\":\"iDepositInfoUpdate\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"name\":\"iDepositMessage\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"iDepositUSDC\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"requestSender\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"packet\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"name\":\"iReceive\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"srcChainId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"depositor\",\"type\":\"bytes\"}],\"internalType\":\"structIVoyager.RelayData\",\"name\":\"relayData\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"}],\"name\":\"iRelay\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"srcChainId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"depositor\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"internalType\":\"structIVoyager.RelayDataMessage\",\"name\":\"relayData\",\"type\":\"tuple\"},{\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"}],\"name\":\"iRelayMessage\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"rescue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"routerMiddlewareBase\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"_destChainIdBytes\",\"type\":\"bytes32[]\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"domainId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"internalType\":\"structIVoyager.DestDetails[]\",\"name\":\"_destDetails\",\"type\":\"tuple[]\"}],\"name\":\"setDestDetails\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenMessenger\",\"outputs\":[{\"internalType\":\"contractITokenMessenger\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"value\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"value2\",\"type\":\"bytes\"}],\"name\":\"update\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_newChainId\",\"type\":\"string\"}],\"name\":\"updateChainId\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_tokenMessenger\",\"type\":\"address\"}],\"name\":\"updateTokenMessenger\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wrappedNativeToken\",\"outputs\":[{\"internalType\":\"contractIWETH\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60a06040523480156200001157600080fd5b50604051620046f6380380620046f68339810160408190526200003491620002aa565b6001805461ffff19168117905560026200004f838262000410565b506001600160a01b03878116608052600680546001600160a01b0319908116878416179091556004805482168984161790556005805490911691871691909117905582516020840120600355600a819055620000ad60003362000112565b620000d97f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0783362000112565b620001057f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c3362000112565b50505050505050620004dc565b6000828152602081815260408083206001600160a01b038516845290915290205460ff16620001af576000828152602081815260408083206001600160a01b03851684529091529020805460ff191660011790556200016e3390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45b5050565b80516001600160a01b0381168114620001cb57600080fd5b919050565b634e487b7160e01b600052604160045260246000fd5b60006001600160401b0380841115620002035762000203620001d0565b604051601f8501601f19908116603f011681019082821181831017156200022e576200022e620001d0565b816040528093508581528686860111156200024857600080fd5b600092505b858310156200026d5782850151602084830101526020830192506200024d565b6000602087830101525050509392505050565b600082601f8301126200029257600080fd5b620002a383835160208501620001e6565b9392505050565b600080600080600080600060e0888a031215620002c657600080fd5b620002d188620001b3565b9650620002e160208901620001b3565b9550620002f160408901620001b3565b94506200030160608901620001b3565b60808901519094506001600160401b03808211156200031f57600080fd5b818a0191508a601f8301126200033457600080fd5b620003458b835160208501620001e6565b945060a08a01519150808211156200035c57600080fd5b506200036b8a828b0162000280565b92505060c0880151905092959891949750929550565b600181811c908216806200039657607f821691505b602082108103620003b757634e487b7160e01b600052602260045260246000fd5b50919050565b601f8211156200040b57600081815260208120601f850160051c81016020861015620003e65750805b601f850160051c820191505b818110156200040757828155600101620003f2565b5050505b505050565b81516001600160401b038111156200042c576200042c620001d0565b62000444816200043d845462000381565b84620003bd565b602080601f8311600181146200047c5760008415620004635750858301515b600019600386901b1c1916600185901b17855562000407565b600085815260208120601f198616915b82811015620004ad578886015182559484019460019091019084016200048c565b5085821015620004cc5787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b6080516141b86200053e6000396000818161026501528181610b2f01528181610fcf0152818161137d0152818161140901528181611947015281816119d301528181611bb401528181611c40015281816122fb015261235101526141b86000f3fe6080604052600436106102195760003560e01c80638456cb591161011d578063c402e42f116100b0578063db618e2a1161007f578063de35f5cb11610064578063de35f5cb14610696578063eb0cde1d146106ac578063fd5ad37c146106d957600080fd5b8063db618e2a1461063f578063ddd224f11461067357600080fd5b8063c402e42f146105c2578063c44e947e146105d5578063d547741f146105eb578063d9dc86941461060b57600080fd5b8063a217fddf116100ec578063a217fddf14610567578063acad29891461057c578063ad7c17ee1461059c578063bf28ae63146105af57600080fd5b80638456cb59146104cc57806391d14854146104e15780639a8a059214610532578063a07d48211461054757600080fd5b80633e52bc62116101b05780635929aab41161017f5780635cccd358116101645780635cccd3581461042757806378e0f9bd1461048c578063839006f2146104ac57600080fd5b80635929aab4146103f75780635c975abb1461040a57600080fd5b80633e52bc621461038c5780633f4ba83a1461039f57806346117830146103b45780634b7b9476146103e157600080fd5b806328a8da26116101ec57806328a8da26146103175780632cc499ba1461032c5780632f2ff15d1461034c57806336568abe1461036c57600080fd5b806301ffc9a71461021e57806317fcb39b146102535780631aa6485a146102ac578063248a9ca3146102d9575b600080fd5b34801561022a57600080fd5b5061023e610239366004612ec1565b610709565b60405190151581526020015b60405180910390f35b34801561025f57600080fd5b506102877f000000000000000000000000000000000000000000000000000000000000000081565b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200161024a565b3480156102b857600080fd5b506102cc6102c73660046130d5565b6107a2565b60405161024a91906131d8565b3480156102e557600080fd5b506103096102f43660046131eb565b60009081526020819052604090206001015490565b60405190815260200161024a565b61032a610325366004613236565b6109ed565b005b34801561033857600080fd5b5061032a6103473660046133cd565b610c8a565b34801561035857600080fd5b5061032a61036736600461347c565b610dae565b34801561037857600080fd5b5061032a61038736600461347c565b610dd8565b61032a61039a3660046134ac565b610e87565b3480156103ab57600080fd5b5061032a6112ae565b3480156103c057600080fd5b506006546102879073ffffffffffffffffffffffffffffffffffffffff1681565b3480156103ed57600080fd5b50610309600a5481565b61032a61040536600461358b565b6112eb565b34801561041657600080fd5b50600154610100900460ff1661023e565b34801561043357600080fd5b5061045b7fccdde8d00000000000000000000000000000000000000000000000000000000081565b6040517fffffffff00000000000000000000000000000000000000000000000000000000909116815260200161024a565b34801561049857600080fd5b5061032a6104a736600461362f565b611544565b3480156104b857600080fd5b5061032a6104c736600461362f565b6115b6565b3480156104d857600080fd5b5061032a6116d7565b3480156104ed57600080fd5b5061023e6104fc36600461347c565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b34801561053e57600080fd5b506102cc611711565b34801561055357600080fd5b5061032a61056236600461364c565b61179f565b34801561057357600080fd5b50610309600081565b34801561058857600080fd5b5061032a610597366004613681565b6117d5565b61032a6105aa3660046136eb565b611878565b61032a6105bd366004613735565b611b22565b61032a6105d03660046137b2565b611d78565b3480156105e157600080fd5b5061030960035481565b3480156105f757600080fd5b5061032a61060636600461347c565b6120a3565b34801561061757600080fd5b506103097f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b34801561064b57600080fd5b506103097f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b34801561067f57600080fd5b506103096ec097ce7bc90715b34b9f100000000081565b3480156106a257600080fd5b5061030960075481565b3480156106b857600080fd5b506004546102879073ffffffffffffffffffffffffffffffffffffffff1681565b3480156106e557600080fd5b5061023e6106f43660046131eb565b60096020526000908152604090205460ff1681565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b00000000000000000000000000000000000000000000000000000000148061079c57507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b60045460609073ffffffffffffffffffffffffffffffffffffffff1633146107f6576040517ffc9dfe8500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b858560405161080692919061380a565b604051809103902060035414610848576040517f23dfe1fb00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008480602001905181019061085e919061381a565b90508060010361096e5760008060008780602001905181019061088191906138d3565b935093509350506000610895846014015190565b835183519192509081146108d5576040517f94809d2700000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60005b84518110156109505761093e838583815181106108f7576108f76139c6565b6020026020010151878481518110610911576109116139c6565b602002602001015173ffffffffffffffffffffffffffffffffffffffff166120c89092919063ffffffff16565b8061094881613a24565b9150506108d8565b506040518060200160405280600081525096505050505050506109e4565b806002036109e25760008060008780602001905181019061098f9190613a5c565b9350935093505060006109a3846014015190565b90506109c673ffffffffffffffffffffffffffffffffffffffff841682846120c8565b60405180602001604052806000815250955050505050506109e4565b505b95945050505050565b6109f561219c565b610a22600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610a2a61220a565b81516020808401516040808601516060870151608088015160a08901519351600097610a5c9790969591309101613abd565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe081840301815291815281516020928301206000818152600990935291205490915060ff1615610adc576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260096020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055606083015173ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000008116911603610bd55782513414610b91576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b82516060840151610bbe9173ffffffffffffffffffffffffffffffffffffffff909116903390309061227c565b610bd0836080015184600001516122da565b610c06565b608083015183516060850151610c069273ffffffffffffffffffffffffffffffffffffffff9091169133919061227c565b7f99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e48133600760008154610c3890613a24565b9182905550604051610c4e939291908790613b1e565b60405180910390a150610c86600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b5050565b6000610c9581612405565b8151835114610d05576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152600e60248201527f696e76616c6964206c656e67746800000000000000000000000000000000000060448201526064015b60405180910390fd5b60005b8251811015610da857828181518110610d2357610d236139c6565b602002602001015160086000868481518110610d4157610d416139c6565b602090810291909101810151825281810192909252604001600020825181547fffffffffffffffffffffffffffffffffffffffffffffffffffffffff000000001663ffffffff90911617815591015160019091015580610da081613a24565b915050610d08565b50505050565b600082815260208190526040902060010154610dc981612405565b610dd3838361240f565b505050565b73ffffffffffffffffffffffffffffffffffffffff81163314610e7d576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c6600000000000000000000000000000000006064820152608401610cfc565b610c8682826124ff565b610e8f61219c565b610ebc600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610ec461220a565b81516020808401516040808601516060870151608088015160a089015160c08a01519451600098610efc989097963092909101613b63565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe081840301815291815281516020928301206000818152600990935291205490915060ff1615610f7c576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260096020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055606083015173ffffffffffffffffffffffffffffffffffffffff7f000000000000000000000000000000000000000000000000000000000000000081169116036110755782513414611031576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8251606084015161105e9173ffffffffffffffffffffffffffffffffffffffff909116903390309061227c565b611070836080015184600001516122da565b6110a6565b6080830151835160608501516110a69273ffffffffffffffffffffffffffffffffffffffff9091169133919061227c565b606060006110b885608001513b151590565b80156110c9575060008560c0015151115b1561122857846080015173ffffffffffffffffffffffffffffffffffffffff1663ccdde8d060e01b866060015187600001518860c0015160405160240161111293929190613bd9565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090941693909317909252905161119b9190613c0e565b6000604051808303816000865af19150503d80600081146111d8576040519150601f19603f3d011682016040523d82523d6000602084013e6111dd565b606091505b5092509050801580156111f15750600a545a105b15611228576040517f9e82ca7900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7ff251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a833360076000815461125a90613a24565b918290555060405161127493929190899087908990613c2a565b60405180910390a1505050610c86600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c6112d881612405565b6112e06125b6565b6112e8612627565b50565b6112f361219c565b611320600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b61132861220a565b6ec097ce7bc90715b34b9f100000000083118061134457508282115b1561137b576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff160361148d57348314611407576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561146f57600080fd5b505af1158015611483573d6000803e3d6000fd5b50505050506114af565b6114af73ffffffffffffffffffffffffffffffffffffffff851633308661227c565b7f044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31888489856007600081546114e390613a24565b91829055506040516115039594939291908b908e908e9033908c90613cd5565b60405180910390a161153a600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b5050505050505050565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07861156e81612405565b50600680547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff92909216919091179055565b60006115c181612405565b6115c961219c565b6115f6600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6040517f70a082310000000000000000000000000000000000000000000000000000000081523060048201526116a890339073ffffffffffffffffffffffffffffffffffffffff8516906370a0823190602401602060405180830381865afa158015611666573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061168a919061381a565b73ffffffffffffffffffffffffffffffffffffffff851691906120c8565b610c86600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c61170181612405565b61170961220a565b6112e86126a4565b6002805461171e90613d53565b80601f016020809104026020016040519081016040528092919081815260200182805461174a90613d53565b80156117975780601f1061176c57610100808354040283529160200191611797565b820191906000526020600020905b81548152906001019060200180831161177a57829003601f168201915b505050505081565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0786117c981612405565b6002610dd38382613df4565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0786117ff81612405565b8360010361184c57600480547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff8716179055611871565b8360020361187157828260405161186492919061380a565b6040519081900390206003555b5050505050565b61188061219c565b6118ad600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6118b561220a565b80156119455734156118c9576118c9613f0e565b7f2ff801d663c7da6b5ada3105e956df9c2b516b80e5c5c4fa5788b2c0ecca4987846000846007600081546118fd90613a24565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152821515608082015260a00160405180910390a15b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff1603611a57573483146119d1576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b158015611a3957600080fd5b505af1158015611a4d573d6000803e3d6000fd5b5050505050611a79565b611a7973ffffffffffffffffffffffffffffffffffffffff851633308661227c565b7f2ff801d663c7da6b5ada3105e956df9c2b516b80e5c5c4fa5788b2c0ecca4987848484600760008154611aac90613a24565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152821515608082015260a00160405180910390a1610da8600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b611b2a61219c565b611b57600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b611b5f61220a565b6ec097ce7bc90715b34b9f1000000000821180611b7b57508181115b15611bb2576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603611cc457348214611c3e576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b158015611ca657600080fd5b505af1158015611cba573d6000803e3d6000fd5b5050505050611ce6565b611ce673ffffffffffffffffffffffffffffffffffffffff841633308561227c565b7f3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f9687838884600760008154611d1a90613a24565b9182905550604051611d389594939291908a908d908d903390613f3d565b60405180910390a1611d6f600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b50505050505050565b611d8061219c565b611dad600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b611db561220a565b60008381526008602052604090205463ffffffff1615801590611def575060055473ffffffffffffffffffffffffffffffffffffffff1615155b611e7b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602d60248201527f75736463206e6f7420737570706f7274656420656974686572206f6e2073726360448201527f206f6e2064737420636861696e000000000000000000000000000000000000006064820152608401610cfc565b6ec097ce7bc90715b34b9f1000000000811115611ec4576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600554611ee99073ffffffffffffffffffffffffffffffffffffffff1633308461227c565b600654600554611f139173ffffffffffffffffffffffffffffffffffffffff918216911683612700565b600654600084815260086020526040812054909173ffffffffffffffffffffffffffffffffffffffff1690636fd3504e90849063ffffffff16611f5587613fa7565b60055460405160e086901b7fffffffff00000000000000000000000000000000000000000000000000000000168152600481019490945263ffffffff9092166024840152604483015273ffffffffffffffffffffffffffffffffffffffff1660648201526084016020604051808303816000875af1158015611fdb573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611fff9190613fe9565b90507fe87533be71e5bd88ef3a966dd80df4ea8ab25afc62c631369d6c3e46b45dd6c585838660076000815461203490613a24565b918290555060055460405161206b9594939291889173ffffffffffffffffffffffffffffffffffffffff909116908b903390614013565b60405180910390a150610da8600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b6000828152602081905260409020600101546120be81612405565b610dd383836124ff565b60405173ffffffffffffffffffffffffffffffffffffffff8316602482015260448101829052610dd39084907fa9059cbb00000000000000000000000000000000000000000000000000000000906064015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090931692909217909152612882565b60015460ff16612208576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c006044820152606401610cfc565b565b600154610100900460ff1615612208576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a20706175736564000000000000000000000000000000006044820152606401610cfc565b60405173ffffffffffffffffffffffffffffffffffffffff80851660248301528316604482015260648101829052610da89085907f23b872dd000000000000000000000000000000000000000000000000000000009060840161211a565b813b1561232257610c8673ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000001683836120c8565b6040517f2e1a7d4d000000000000000000000000000000000000000000000000000000008152600481018290527f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1690632e1a7d4d90602401600060405180830381600087803b1580156123aa57600080fd5b505af11580156123be573d6000803e3d6000fd5b505060405173ffffffffffffffffffffffffffffffffffffffff8516925083156108fc02915083906000818181858888f19350505050158015610dd3573d6000803e3d6000fd5b6112e88133612991565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610c865760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556124a13390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1615610c865760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b600154610100900460ff16612208576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601460248201527f5061757361626c653a206e6f74207061757365640000000000000000000000006044820152606401610cfc565b61262f6125b6565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff1690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b6126ac61220a565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a25861267a3390565b8015806127a057506040517fdd62ed3e00000000000000000000000000000000000000000000000000000000815230600482015273ffffffffffffffffffffffffffffffffffffffff838116602483015284169063dd62ed3e90604401602060405180830381865afa15801561277a573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061279e919061381a565b155b61282c576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152603660248201527f5361666545524332303a20617070726f76652066726f6d206e6f6e2d7a65726f60448201527f20746f206e6f6e2d7a65726f20616c6c6f77616e6365000000000000000000006064820152608401610cfc565b60405173ffffffffffffffffffffffffffffffffffffffff8316602482015260448101829052610dd39084907f095ea7b3000000000000000000000000000000000000000000000000000000009060640161211a565b60006128e4826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff16612a499092919063ffffffff16565b90508051600014806129055750808060200190518101906129059190614085565b610dd3576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f742073756363656564000000000000000000000000000000000000000000006064820152608401610cfc565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610c86576129cf81612a60565b6129da836020612a7f565b6040516020016129eb9291906140a2565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a0000000000000000000000000000000000000000000000000000000008252610cfc916004016131d8565b6060612a588484600085612cc9565b949350505050565b606061079c73ffffffffffffffffffffffffffffffffffffffff831660145b60606000612a8e836002614123565b612a9990600261413a565b67ffffffffffffffff811115612ab157612ab1612f4c565b6040519080825280601f01601f191660200182016040528015612adb576020820181803683370190505b5090507f300000000000000000000000000000000000000000000000000000000000000081600081518110612b1257612b126139c6565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f780000000000000000000000000000000000000000000000000000000000000081600181518110612b7557612b756139c6565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053506000612bb1846002614123565b612bbc90600161413a565b90505b6001811115612c59577f303132333435363738396162636465660000000000000000000000000000000085600f1660108110612bfd57612bfd6139c6565b1a60f81b828281518110612c1357612c136139c6565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c93612c528161414d565b9050612bbf565b508315612cc2576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e746044820152606401610cfc565b9392505050565b606082471015612d5b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c00000000000000000000000000000000000000000000000000006064820152608401610cfc565b6000808673ffffffffffffffffffffffffffffffffffffffff168587604051612d849190613c0e565b60006040518083038185875af1925050503d8060008114612dc1576040519150601f19603f3d011682016040523d82523d6000602084013e612dc6565b606091505b5091509150612dd787838387612de2565b979650505050505050565b60608315612e78578251600003612e715773ffffffffffffffffffffffffffffffffffffffff85163b612e71576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e74726163740000006044820152606401610cfc565b5081612a58565b612a588383815115612e8d5781518083602001fd5b806040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610cfc91906131d8565b600060208284031215612ed357600080fd5b81357fffffffff0000000000000000000000000000000000000000000000000000000081168114612cc257600080fd5b60008083601f840112612f1557600080fd5b50813567ffffffffffffffff811115612f2d57600080fd5b602083019150836020828501011115612f4557600080fd5b9250929050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b60405160c0810167ffffffffffffffff81118282101715612f9e57612f9e612f4c565b60405290565b6040805190810167ffffffffffffffff81118282101715612f9e57612f9e612f4c565b60405160e0810167ffffffffffffffff81118282101715612f9e57612f9e612f4c565b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff8111828210171561303157613031612f4c565b604052919050565b600067ffffffffffffffff82111561305357613053612f4c565b50601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe01660200190565b600082601f83011261309057600080fd5b81356130a361309e82613039565b612fea565b8181528460208386010111156130b857600080fd5b816020850160208301376000918101602001919091529392505050565b6000806000806000606086880312156130ed57600080fd5b853567ffffffffffffffff8082111561310557600080fd5b61311189838a01612f03565b9097509550602088013591508082111561312a57600080fd5b61313689838a0161307f565b9450604088013591508082111561314c57600080fd5b5061315988828901612f03565b969995985093965092949392505050565b60005b8381101561318557818101518382015260200161316d565b50506000910152565b600081518084526131a681602086016020860161316a565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b602081526000612cc2602083018461318e565b6000602082840312156131fd57600080fd5b5035919050565b73ffffffffffffffffffffffffffffffffffffffff811681146112e857600080fd5b803561323181613204565b919050565b6000806040838503121561324957600080fd5b823567ffffffffffffffff8082111561326157600080fd5b9084019060c0828703121561327557600080fd5b61327d612f7b565b82358152602083013560208201526040830135604082015260608301356132a381613204565b606082015260808301356132b681613204565b608082015260a0830135828111156132cd57600080fd5b6132d98882860161307f565b60a083015250935060208501359150808211156132f557600080fd5b506133028582860161307f565b9150509250929050565b600067ffffffffffffffff82111561332657613326612f4c565b5060051b60200190565b600082601f83011261334157600080fd5b8135602061335161309e8361330c565b82815260069290921b8401810191818101908684111561337057600080fd5b8286015b848110156133c2576040818903121561338d5760008081fd5b613395612fa4565b813563ffffffff811681146133aa5760008081fd5b81528185013585820152835291830191604001613374565b509695505050505050565b600080604083850312156133e057600080fd5b823567ffffffffffffffff808211156133f857600080fd5b818501915085601f83011261340c57600080fd5b8135602061341c61309e8361330c565b82815260059290921b8401810191818101908984111561343b57600080fd5b948201945b8386101561345957853582529482019490820190613440565b9650508601359250508082111561346f57600080fd5b5061330285828601613330565b6000806040838503121561348f57600080fd5b8235915060208301356134a181613204565b809150509250929050565b600080604083850312156134bf57600080fd5b823567ffffffffffffffff808211156134d757600080fd5b9084019060e082870312156134eb57600080fd5b6134f3612fc7565b82358152602083013560208201526040830135604082015261351760608401613226565b606082015261352860808401613226565b608082015260a08301358281111561353f57600080fd5b61354b8882860161307f565b60a08301525060c08301358281111561356357600080fd5b61356f8882860161307f565b60c083015250935060208501359150808211156132f557600080fd5b60008060008060008060008060e0898b0312156135a757600080fd5b8835975060208901359650604089013567ffffffffffffffff808211156135cd57600080fd5b6135d98c838d01612f03565b909850965060608b013591506135ee82613204565b90945060808a0135935060a08a0135925060c08a0135908082111561361257600080fd5b5061361f8b828c0161307f565b9150509295985092959890939650565b60006020828403121561364157600080fd5b8135612cc281613204565b60006020828403121561365e57600080fd5b813567ffffffffffffffff81111561367557600080fd5b612a588482850161307f565b6000806000806060858703121561369757600080fd5b84356136a281613204565b935060208501359250604085013567ffffffffffffffff8111156136c557600080fd5b6136d187828801612f03565b95989497509550505050565b80151581146112e857600080fd5b6000806000806080858703121561370157600080fd5b843561370c81613204565b93506020850135925060408501359150606085013561372a816136dd565b939692955090935050565b600080600080600080600060c0888a03121561375057600080fd5b8735965060208801359550604088013567ffffffffffffffff81111561377557600080fd5b6137818a828b01612f03565b909650945050606088013561379581613204565b969995985093969295946080840135945060a09093013592915050565b600080600080608085870312156137c857600080fd5b8435935060208501359250604085013567ffffffffffffffff8111156137ed57600080fd5b6137f98782880161307f565b949793965093946060013593505050565b8183823760009101908152919050565b60006020828403121561382c57600080fd5b5051919050565b600082601f83011261384457600080fd5b815161385261309e82613039565b81815284602083860101111561386757600080fd5b612a5882602083016020870161316a565b600082601f83011261388957600080fd5b8151602061389961309e8361330c565b82815260059290921b840181019181810190868411156138b857600080fd5b8286015b848110156133c257805183529183019183016138bc565b600080600080608085870312156138e957600080fd5b8451935060208086015167ffffffffffffffff8082111561390957600080fd5b61391589838a01613833565b9550604088015191508082111561392b57600080fd5b818801915088601f83011261393f57600080fd5b815161394d61309e8261330c565b81815260059190911b8301840190848101908b83111561396c57600080fd5b938501935b8285101561399357845161398481613204565b82529385019390850190613971565b60608b015190975094505050808311156139ac57600080fd5b50506139ba87828801613878565b91505092959194509250565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203613a5557613a556139f5565b5060010190565b60008060008060808587031215613a7257600080fd5b84519350602085015167ffffffffffffffff811115613a9057600080fd5b613a9c87828801613833565b9350506040850151613aad81613204565b6060959095015193969295505050565b878152866020820152856040820152600073ffffffffffffffffffffffffffffffffffffffff8087166060840152808616608084015260e060a0840152613b0760e084018661318e565b915080841660c08401525098975050505050505050565b84815273ffffffffffffffffffffffffffffffffffffffff84166020820152826040820152608060608201526000613b59608083018461318e565b9695505050505050565b60006101008a835289602084015288604084015273ffffffffffffffffffffffffffffffffffffffff808916606085015280881660808501528160a0850152613bae8285018861318e565b90861660c085015283810360e08501529050613bca818561318e565b9b9a5050505050505050505050565b73ffffffffffffffffffffffffffffffffffffffff841681528260208201526060604082015260006109e4606083018461318e565b60008251613c2081846020870161316a565b9190910192915050565b86815273ffffffffffffffffffffffffffffffffffffffff8616602082015284604082015260c060608201526000613c6560c083018661318e565b841515608084015282810360a0840152613c7f818561318e565b9998505050505050505050565b8183528181602085013750600060208284010152600060207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f840116840101905092915050565b60006101208c83528b60208401528a604084015289606084015288608084015273ffffffffffffffffffffffffffffffffffffffff80891660a08501528160c0850152613d25828501888a613c8c565b90861660e08501528381036101008501529050613d42818561318e565b9d9c50505050505050505050505050565b600181811c90821680613d6757607f821691505b602082108103613da0577f4e487b7100000000000000000000000000000000000000000000000000000000600052602260045260246000fd5b50919050565b601f821115610dd357600081815260208120601f850160051c81016020861015613dcd5750805b601f850160051c820191505b81811015613dec57828155600101613dd9565b505050505050565b815167ffffffffffffffff811115613e0e57613e0e612f4c565b613e2281613e1c8454613d53565b84613da6565b602080601f831160018114613e755760008415613e3f5750858301515b7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600386901b1c1916600185901b178555613dec565b6000858152602081207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08616915b82811015613ec257888601518255948401946001909101908401613ea3565b5085821015613efe57878501517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600388901b60f8161c191681555b5050505050600190811b01905550565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052600160045260246000fd5b60006101008b83528a602084015289604084015288606084015287608084015273ffffffffffffffffffffffffffffffffffffffff80881660a08501528160c0850152613f8d8285018789613c8c565b925080851660e085015250509a9950505050505050505050565b80516020808301519190811015613da0577fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff60209190910360031b1b16919050565b600060208284031215613ffb57600080fd5b815167ffffffffffffffff81168114612cc257600080fd5b60006101008a835289602084015288604084015287606084015267ffffffffffffffff8716608084015273ffffffffffffffffffffffffffffffffffffffff80871660a08501528160c085015261406c8285018761318e565b925080851660e085015250509998505050505050505050565b60006020828403121561409757600080fd5b8151612cc2816136dd565b7f416363657373436f6e74726f6c3a206163636f756e74200000000000000000008152600083516140da81601785016020880161316a565b7f206973206d697373696e6720726f6c6520000000000000000000000000000000601791840191820152835161411781602884016020880161316a565b01602801949350505050565b808202811582820484141761079c5761079c6139f5565b8082018082111561079c5761079c6139f5565b60008161415c5761415c6139f5565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fea2646970667358221220502b876d8c3912ba3d6ef738ce0e514c9b6f346150b760d637f70d4be9cdf6bd64736f6c63430008150033",
}

// VoyagerABI is the input ABI used to generate the binding from.
// Deprecated: Use VoyagerMetaData.ABI instead.
var VoyagerABI = VoyagerMetaData.ABI

// VoyagerBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VoyagerMetaData.Bin instead.
var VoyagerBin = VoyagerMetaData.Bin

// DeployVoyager deploys a new Ethereum contract, binding an instance of Voyager to it.
func DeployVoyager(auth *bind.TransactOpts, backend bind.ContractBackend, _wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _usdcAddress common.Address, _tokenMessenger common.Address, _routerMiddlewareBase []byte, _chainId string, _minGasThreshhold *big.Int) (common.Address, *types.Transaction, *Voyager, error) {
	parsed, err := VoyagerMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VoyagerBin), backend, _wrappedNativeTokenAddress, _gatewayContract, _usdcAddress, _tokenMessenger, _routerMiddlewareBase, _chainId, _minGasThreshhold)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Voyager{VoyagerCaller: VoyagerCaller{contract: contract}, VoyagerTransactor: VoyagerTransactor{contract: contract}, VoyagerFilterer: VoyagerFilterer{contract: contract}}, nil
}

// Voyager is an auto generated Go binding around an Ethereum contract.
type Voyager struct {
	VoyagerCaller     // Read-only binding to the contract
	VoyagerTransactor // Write-only binding to the contract
	VoyagerFilterer   // Log filterer for contract events
}

// VoyagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type VoyagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VoyagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VoyagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VoyagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VoyagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VoyagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VoyagerSession struct {
	Contract     *Voyager          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VoyagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VoyagerCallerSession struct {
	Contract *VoyagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// VoyagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VoyagerTransactorSession struct {
	Contract     *VoyagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// VoyagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type VoyagerRaw struct {
	Contract *Voyager // Generic contract binding to access the raw methods on
}

// VoyagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VoyagerCallerRaw struct {
	Contract *VoyagerCaller // Generic read-only contract binding to access the raw methods on
}

// VoyagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VoyagerTransactorRaw struct {
	Contract *VoyagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVoyager creates a new instance of Voyager, bound to a specific deployed contract.
func NewVoyager(address common.Address, backend bind.ContractBackend) (*Voyager, error) {
	contract, err := bindVoyager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Voyager{VoyagerCaller: VoyagerCaller{contract: contract}, VoyagerTransactor: VoyagerTransactor{contract: contract}, VoyagerFilterer: VoyagerFilterer{contract: contract}}, nil
}

// NewVoyagerCaller creates a new read-only instance of Voyager, bound to a specific deployed contract.
func NewVoyagerCaller(address common.Address, caller bind.ContractCaller) (*VoyagerCaller, error) {
	contract, err := bindVoyager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VoyagerCaller{contract: contract}, nil
}

// NewVoyagerTransactor creates a new write-only instance of Voyager, bound to a specific deployed contract.
func NewVoyagerTransactor(address common.Address, transactor bind.ContractTransactor) (*VoyagerTransactor, error) {
	contract, err := bindVoyager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VoyagerTransactor{contract: contract}, nil
}

// NewVoyagerFilterer creates a new log filterer instance of Voyager, bound to a specific deployed contract.
func NewVoyagerFilterer(address common.Address, filterer bind.ContractFilterer) (*VoyagerFilterer, error) {
	contract, err := bindVoyager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VoyagerFilterer{contract: contract}, nil
}

// bindVoyager binds a generic wrapper to an already deployed contract.
func bindVoyager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VoyagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Voyager *VoyagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Voyager.Contract.VoyagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Voyager *VoyagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voyager.Contract.VoyagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Voyager *VoyagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Voyager.Contract.VoyagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Voyager *VoyagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Voyager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Voyager *VoyagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voyager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Voyager *VoyagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Voyager.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Voyager *VoyagerCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Voyager *VoyagerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Voyager.Contract.DEFAULTADMINROLE(&_Voyager.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Voyager *VoyagerCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Voyager.Contract.DEFAULTADMINROLE(&_Voyager.CallOpts)
}

// HANDLEVOYAGERMESSAGESELECTOR is a free data retrieval call binding the contract method 0x5cccd358.
//
// Solidity: function HANDLE_VOYAGER_MESSAGE_SELECTOR() view returns(bytes4)
func (_Voyager *VoyagerCaller) HANDLEVOYAGERMESSAGESELECTOR(opts *bind.CallOpts) ([4]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "HANDLE_VOYAGER_MESSAGE_SELECTOR")

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// HANDLEVOYAGERMESSAGESELECTOR is a free data retrieval call binding the contract method 0x5cccd358.
//
// Solidity: function HANDLE_VOYAGER_MESSAGE_SELECTOR() view returns(bytes4)
func (_Voyager *VoyagerSession) HANDLEVOYAGERMESSAGESELECTOR() ([4]byte, error) {
	return _Voyager.Contract.HANDLEVOYAGERMESSAGESELECTOR(&_Voyager.CallOpts)
}

// HANDLEVOYAGERMESSAGESELECTOR is a free data retrieval call binding the contract method 0x5cccd358.
//
// Solidity: function HANDLE_VOYAGER_MESSAGE_SELECTOR() view returns(bytes4)
func (_Voyager *VoyagerCallerSession) HANDLEVOYAGERMESSAGESELECTOR() ([4]byte, error) {
	return _Voyager.Contract.HANDLEVOYAGERMESSAGESELECTOR(&_Voyager.CallOpts)
}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_Voyager *VoyagerCaller) MAXTRANSFERSIZE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "MAX_TRANSFER_SIZE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_Voyager *VoyagerSession) MAXTRANSFERSIZE() (*big.Int, error) {
	return _Voyager.Contract.MAXTRANSFERSIZE(&_Voyager.CallOpts)
}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_Voyager *VoyagerCallerSession) MAXTRANSFERSIZE() (*big.Int, error) {
	return _Voyager.Contract.MAXTRANSFERSIZE(&_Voyager.CallOpts)
}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_Voyager *VoyagerCaller) MINGASTHRESHHOLD(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "MIN_GAS_THRESHHOLD")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_Voyager *VoyagerSession) MINGASTHRESHHOLD() (*big.Int, error) {
	return _Voyager.Contract.MINGASTHRESHHOLD(&_Voyager.CallOpts)
}

// MINGASTHRESHHOLD is a free data retrieval call binding the contract method 0x4b7b9476.
//
// Solidity: function MIN_GAS_THRESHHOLD() view returns(uint256)
func (_Voyager *VoyagerCallerSession) MINGASTHRESHHOLD() (*big.Int, error) {
	return _Voyager.Contract.MINGASTHRESHHOLD(&_Voyager.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_Voyager *VoyagerCaller) PAUSER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "PAUSER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_Voyager *VoyagerSession) PAUSER() ([32]byte, error) {
	return _Voyager.Contract.PAUSER(&_Voyager.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_Voyager *VoyagerCallerSession) PAUSER() ([32]byte, error) {
	return _Voyager.Contract.PAUSER(&_Voyager.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_Voyager *VoyagerCaller) RESOURCESETTER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "RESOURCE_SETTER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_Voyager *VoyagerSession) RESOURCESETTER() ([32]byte, error) {
	return _Voyager.Contract.RESOURCESETTER(&_Voyager.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_Voyager *VoyagerCallerSession) RESOURCESETTER() ([32]byte, error) {
	return _Voyager.Contract.RESOURCESETTER(&_Voyager.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_Voyager *VoyagerCaller) ChainId(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "chainId")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_Voyager *VoyagerSession) ChainId() (string, error) {
	return _Voyager.Contract.ChainId(&_Voyager.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_Voyager *VoyagerCallerSession) ChainId() (string, error) {
	return _Voyager.Contract.ChainId(&_Voyager.CallOpts)
}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_Voyager *VoyagerCaller) DepositNonce(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "depositNonce")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_Voyager *VoyagerSession) DepositNonce() (*big.Int, error) {
	return _Voyager.Contract.DepositNonce(&_Voyager.CallOpts)
}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_Voyager *VoyagerCallerSession) DepositNonce() (*big.Int, error) {
	return _Voyager.Contract.DepositNonce(&_Voyager.CallOpts)
}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_Voyager *VoyagerCaller) ExecuteRecord(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "executeRecord", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_Voyager *VoyagerSession) ExecuteRecord(arg0 [32]byte) (bool, error) {
	return _Voyager.Contract.ExecuteRecord(&_Voyager.CallOpts, arg0)
}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_Voyager *VoyagerCallerSession) ExecuteRecord(arg0 [32]byte) (bool, error) {
	return _Voyager.Contract.ExecuteRecord(&_Voyager.CallOpts, arg0)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_Voyager *VoyagerCaller) GatewayContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "gatewayContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_Voyager *VoyagerSession) GatewayContract() (common.Address, error) {
	return _Voyager.Contract.GatewayContract(&_Voyager.CallOpts)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_Voyager *VoyagerCallerSession) GatewayContract() (common.Address, error) {
	return _Voyager.Contract.GatewayContract(&_Voyager.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Voyager *VoyagerCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Voyager *VoyagerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Voyager.Contract.GetRoleAdmin(&_Voyager.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Voyager *VoyagerCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Voyager.Contract.GetRoleAdmin(&_Voyager.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Voyager *VoyagerCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Voyager *VoyagerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Voyager.Contract.HasRole(&_Voyager.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Voyager *VoyagerCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Voyager.Contract.HasRole(&_Voyager.CallOpts, role, account)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Voyager *VoyagerCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Voyager *VoyagerSession) Paused() (bool, error) {
	return _Voyager.Contract.Paused(&_Voyager.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Voyager *VoyagerCallerSession) Paused() (bool, error) {
	return _Voyager.Contract.Paused(&_Voyager.CallOpts)
}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_Voyager *VoyagerCaller) RouterMiddlewareBase(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "routerMiddlewareBase")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_Voyager *VoyagerSession) RouterMiddlewareBase() ([32]byte, error) {
	return _Voyager.Contract.RouterMiddlewareBase(&_Voyager.CallOpts)
}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_Voyager *VoyagerCallerSession) RouterMiddlewareBase() ([32]byte, error) {
	return _Voyager.Contract.RouterMiddlewareBase(&_Voyager.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Voyager *VoyagerCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Voyager *VoyagerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Voyager.Contract.SupportsInterface(&_Voyager.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Voyager *VoyagerCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Voyager.Contract.SupportsInterface(&_Voyager.CallOpts, interfaceId)
}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_Voyager *VoyagerCaller) TokenMessenger(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "tokenMessenger")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_Voyager *VoyagerSession) TokenMessenger() (common.Address, error) {
	return _Voyager.Contract.TokenMessenger(&_Voyager.CallOpts)
}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_Voyager *VoyagerCallerSession) TokenMessenger() (common.Address, error) {
	return _Voyager.Contract.TokenMessenger(&_Voyager.CallOpts)
}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_Voyager *VoyagerCaller) WrappedNativeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "wrappedNativeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_Voyager *VoyagerSession) WrappedNativeToken() (common.Address, error) {
	return _Voyager.Contract.WrappedNativeToken(&_Voyager.CallOpts)
}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_Voyager *VoyagerCallerSession) WrappedNativeToken() (common.Address, error) {
	return _Voyager.Contract.WrappedNativeToken(&_Voyager.CallOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.GrantRole(&_Voyager.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.GrantRole(&_Voyager.TransactOpts, role, account)
}

// IDeposit is a paid mutator transaction binding the contract method 0xbf28ae63.
//
// Solidity: function iDeposit(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_Voyager *VoyagerTransactor) IDeposit(opts *bind.TransactOpts, partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iDeposit", partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// IDeposit is a paid mutator transaction binding the contract method 0xbf28ae63.
//
// Solidity: function iDeposit(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_Voyager *VoyagerSession) IDeposit(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _Voyager.Contract.IDeposit(&_Voyager.TransactOpts, partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// IDeposit is a paid mutator transaction binding the contract method 0xbf28ae63.
//
// Solidity: function iDeposit(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_Voyager *VoyagerTransactorSession) IDeposit(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _Voyager.Contract.IDeposit(&_Voyager.TransactOpts, partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_Voyager *VoyagerTransactor) IDepositInfoUpdate(opts *bind.TransactOpts, srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iDepositInfoUpdate", srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_Voyager *VoyagerSession) IDepositInfoUpdate(srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _Voyager.Contract.IDepositInfoUpdate(&_Voyager.TransactOpts, srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositInfoUpdate is a paid mutator transaction binding the contract method 0xad7c17ee.
//
// Solidity: function iDepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, bool initiatewithdrawal) payable returns()
func (_Voyager *VoyagerTransactorSession) IDepositInfoUpdate(srcToken common.Address, feeAmount *big.Int, depositId *big.Int, initiatewithdrawal bool) (*types.Transaction, error) {
	return _Voyager.Contract.IDepositInfoUpdate(&_Voyager.TransactOpts, srcToken, feeAmount, depositId, initiatewithdrawal)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x5929aab4.
//
// Solidity: function iDepositMessage(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount, bytes message) payable returns()
func (_Voyager *VoyagerTransactor) IDepositMessage(opts *bind.TransactOpts, partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int, message []byte) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iDepositMessage", partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount, message)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x5929aab4.
//
// Solidity: function iDepositMessage(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount, bytes message) payable returns()
func (_Voyager *VoyagerSession) IDepositMessage(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int, message []byte) (*types.Transaction, error) {
	return _Voyager.Contract.IDepositMessage(&_Voyager.TransactOpts, partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount, message)
}

// IDepositMessage is a paid mutator transaction binding the contract method 0x5929aab4.
//
// Solidity: function iDepositMessage(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount, bytes message) payable returns()
func (_Voyager *VoyagerTransactorSession) IDepositMessage(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int, message []byte) (*types.Transaction, error) {
	return _Voyager.Contract.IDepositMessage(&_Voyager.TransactOpts, partnerId, destChainIdBytes, recipient, srcToken, amount, destAmount, message)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0xc402e42f.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, uint256 amount) payable returns()
func (_Voyager *VoyagerTransactor) IDepositUSDC(opts *bind.TransactOpts, partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, amount *big.Int) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iDepositUSDC", partnerId, destChainIdBytes, recipient, amount)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0xc402e42f.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, uint256 amount) payable returns()
func (_Voyager *VoyagerSession) IDepositUSDC(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, amount *big.Int) (*types.Transaction, error) {
	return _Voyager.Contract.IDepositUSDC(&_Voyager.TransactOpts, partnerId, destChainIdBytes, recipient, amount)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0xc402e42f.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes recipient, uint256 amount) payable returns()
func (_Voyager *VoyagerTransactorSession) IDepositUSDC(partnerId *big.Int, destChainIdBytes [32]byte, recipient []byte, amount *big.Int) (*types.Transaction, error) {
	return _Voyager.Contract.IDepositUSDC(&_Voyager.TransactOpts, partnerId, destChainIdBytes, recipient, amount)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_Voyager *VoyagerTransactor) IReceive(opts *bind.TransactOpts, requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iReceive", requestSender, packet, arg2)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_Voyager *VoyagerSession) IReceive(requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _Voyager.Contract.IReceive(&_Voyager.TransactOpts, requestSender, packet, arg2)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_Voyager *VoyagerTransactorSession) IReceive(requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _Voyager.Contract.IReceive(&_Voyager.TransactOpts, requestSender, packet, arg2)
}

// IRelay is a paid mutator transaction binding the contract method 0x28a8da26.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_Voyager *VoyagerTransactor) IRelay(opts *bind.TransactOpts, relayData IVoyagerRelayData, forwarderRouterAddress string) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iRelay", relayData, forwarderRouterAddress)
}

// IRelay is a paid mutator transaction binding the contract method 0x28a8da26.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_Voyager *VoyagerSession) IRelay(relayData IVoyagerRelayData, forwarderRouterAddress string) (*types.Transaction, error) {
	return _Voyager.Contract.IRelay(&_Voyager.TransactOpts, relayData, forwarderRouterAddress)
}

// IRelay is a paid mutator transaction binding the contract method 0x28a8da26.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,address,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_Voyager *VoyagerTransactorSession) IRelay(relayData IVoyagerRelayData, forwarderRouterAddress string) (*types.Transaction, error) {
	return _Voyager.Contract.IRelay(&_Voyager.TransactOpts, relayData, forwarderRouterAddress)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x3e52bc62.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_Voyager *VoyagerTransactor) IRelayMessage(opts *bind.TransactOpts, relayData IVoyagerRelayDataMessage, forwarderRouterAddress string) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iRelayMessage", relayData, forwarderRouterAddress)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x3e52bc62.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_Voyager *VoyagerSession) IRelayMessage(relayData IVoyagerRelayDataMessage, forwarderRouterAddress string) (*types.Transaction, error) {
	return _Voyager.Contract.IRelayMessage(&_Voyager.TransactOpts, relayData, forwarderRouterAddress)
}

// IRelayMessage is a paid mutator transaction binding the contract method 0x3e52bc62.
//
// Solidity: function iRelayMessage((uint256,bytes32,uint256,address,address,bytes,bytes) relayData, string forwarderRouterAddress) payable returns()
func (_Voyager *VoyagerTransactorSession) IRelayMessage(relayData IVoyagerRelayDataMessage, forwarderRouterAddress string) (*types.Transaction, error) {
	return _Voyager.Contract.IRelayMessage(&_Voyager.TransactOpts, relayData, forwarderRouterAddress)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Voyager *VoyagerTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Voyager *VoyagerSession) Pause() (*types.Transaction, error) {
	return _Voyager.Contract.Pause(&_Voyager.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Voyager *VoyagerTransactorSession) Pause() (*types.Transaction, error) {
	return _Voyager.Contract.Pause(&_Voyager.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RenounceRole(&_Voyager.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RenounceRole(&_Voyager.TransactOpts, role, account)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_Voyager *VoyagerTransactor) Rescue(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "rescue", token)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_Voyager *VoyagerSession) Rescue(token common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.Rescue(&_Voyager.TransactOpts, token)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_Voyager *VoyagerTransactorSession) Rescue(token common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.Rescue(&_Voyager.TransactOpts, token)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RevokeRole(&_Voyager.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RevokeRole(&_Voyager.TransactOpts, role, account)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x2cc499ba.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256)[] _destDetails) returns()
func (_Voyager *VoyagerTransactor) SetDestDetails(opts *bind.TransactOpts, _destChainIdBytes [][32]byte, _destDetails []IVoyagerDestDetails) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "setDestDetails", _destChainIdBytes, _destDetails)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x2cc499ba.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256)[] _destDetails) returns()
func (_Voyager *VoyagerSession) SetDestDetails(_destChainIdBytes [][32]byte, _destDetails []IVoyagerDestDetails) (*types.Transaction, error) {
	return _Voyager.Contract.SetDestDetails(&_Voyager.TransactOpts, _destChainIdBytes, _destDetails)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x2cc499ba.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256)[] _destDetails) returns()
func (_Voyager *VoyagerTransactorSession) SetDestDetails(_destChainIdBytes [][32]byte, _destDetails []IVoyagerDestDetails) (*types.Transaction, error) {
	return _Voyager.Contract.SetDestDetails(&_Voyager.TransactOpts, _destChainIdBytes, _destDetails)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Voyager *VoyagerTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Voyager *VoyagerSession) Unpause() (*types.Transaction, error) {
	return _Voyager.Contract.Unpause(&_Voyager.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Voyager *VoyagerTransactorSession) Unpause() (*types.Transaction, error) {
	return _Voyager.Contract.Unpause(&_Voyager.TransactOpts)
}

// Update is a paid mutator transaction binding the contract method 0xacad2989.
//
// Solidity: function update(address value, uint256 index, bytes value2) returns()
func (_Voyager *VoyagerTransactor) Update(opts *bind.TransactOpts, value common.Address, index *big.Int, value2 []byte) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "update", value, index, value2)
}

// Update is a paid mutator transaction binding the contract method 0xacad2989.
//
// Solidity: function update(address value, uint256 index, bytes value2) returns()
func (_Voyager *VoyagerSession) Update(value common.Address, index *big.Int, value2 []byte) (*types.Transaction, error) {
	return _Voyager.Contract.Update(&_Voyager.TransactOpts, value, index, value2)
}

// Update is a paid mutator transaction binding the contract method 0xacad2989.
//
// Solidity: function update(address value, uint256 index, bytes value2) returns()
func (_Voyager *VoyagerTransactorSession) Update(value common.Address, index *big.Int, value2 []byte) (*types.Transaction, error) {
	return _Voyager.Contract.Update(&_Voyager.TransactOpts, value, index, value2)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_Voyager *VoyagerTransactor) UpdateChainId(opts *bind.TransactOpts, _newChainId string) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "updateChainId", _newChainId)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_Voyager *VoyagerSession) UpdateChainId(_newChainId string) (*types.Transaction, error) {
	return _Voyager.Contract.UpdateChainId(&_Voyager.TransactOpts, _newChainId)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_Voyager *VoyagerTransactorSession) UpdateChainId(_newChainId string) (*types.Transaction, error) {
	return _Voyager.Contract.UpdateChainId(&_Voyager.TransactOpts, _newChainId)
}

// UpdateTokenMessenger is a paid mutator transaction binding the contract method 0x78e0f9bd.
//
// Solidity: function updateTokenMessenger(address _tokenMessenger) returns()
func (_Voyager *VoyagerTransactor) UpdateTokenMessenger(opts *bind.TransactOpts, _tokenMessenger common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "updateTokenMessenger", _tokenMessenger)
}

// UpdateTokenMessenger is a paid mutator transaction binding the contract method 0x78e0f9bd.
//
// Solidity: function updateTokenMessenger(address _tokenMessenger) returns()
func (_Voyager *VoyagerSession) UpdateTokenMessenger(_tokenMessenger common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.UpdateTokenMessenger(&_Voyager.TransactOpts, _tokenMessenger)
}

// UpdateTokenMessenger is a paid mutator transaction binding the contract method 0x78e0f9bd.
//
// Solidity: function updateTokenMessenger(address _tokenMessenger) returns()
func (_Voyager *VoyagerTransactorSession) UpdateTokenMessenger(_tokenMessenger common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.UpdateTokenMessenger(&_Voyager.TransactOpts, _tokenMessenger)
}

// VoyagerDepositInfoUpdateIterator is returned from FilterDepositInfoUpdate and is used to iterate over the raw logs and unpacked data for DepositInfoUpdate events raised by the Voyager contract.
type VoyagerDepositInfoUpdateIterator struct {
	Event *VoyagerDepositInfoUpdate // Event containing the contract specifics and raw log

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
func (it *VoyagerDepositInfoUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerDepositInfoUpdate)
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
		it.Event = new(VoyagerDepositInfoUpdate)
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
func (it *VoyagerDepositInfoUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerDepositInfoUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerDepositInfoUpdate represents a DepositInfoUpdate event raised by the Voyager contract.
type VoyagerDepositInfoUpdate struct {
	SrcToken           common.Address
	FeeAmount          *big.Int
	DepositId          *big.Int
	EventNonce         *big.Int
	Initiatewithdrawal bool
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterDepositInfoUpdate is a free log retrieval operation binding the contract event 0x2ff801d663c7da6b5ada3105e956df9c2b516b80e5c5c4fa5788b2c0ecca4987.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal)
func (_Voyager *VoyagerFilterer) FilterDepositInfoUpdate(opts *bind.FilterOpts) (*VoyagerDepositInfoUpdateIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "DepositInfoUpdate")
	if err != nil {
		return nil, err
	}
	return &VoyagerDepositInfoUpdateIterator{contract: _Voyager.contract, event: "DepositInfoUpdate", logs: logs, sub: sub}, nil
}

// WatchDepositInfoUpdate is a free log subscription operation binding the contract event 0x2ff801d663c7da6b5ada3105e956df9c2b516b80e5c5c4fa5788b2c0ecca4987.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal)
func (_Voyager *VoyagerFilterer) WatchDepositInfoUpdate(opts *bind.WatchOpts, sink chan<- *VoyagerDepositInfoUpdate) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "DepositInfoUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerDepositInfoUpdate)
				if err := _Voyager.contract.UnpackLog(event, "DepositInfoUpdate", log); err != nil {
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

// ParseDepositInfoUpdate is a log parse operation binding the contract event 0x2ff801d663c7da6b5ada3105e956df9c2b516b80e5c5c4fa5788b2c0ecca4987.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal)
func (_Voyager *VoyagerFilterer) ParseDepositInfoUpdate(log types.Log) (*VoyagerDepositInfoUpdate, error) {
	event := new(VoyagerDepositInfoUpdate)
	if err := _Voyager.contract.UnpackLog(event, "DepositInfoUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerFundsDepositedIterator is returned from FilterFundsDeposited and is used to iterate over the raw logs and unpacked data for FundsDeposited events raised by the Voyager contract.
type VoyagerFundsDepositedIterator struct {
	Event *VoyagerFundsDeposited // Event containing the contract specifics and raw log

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
func (it *VoyagerFundsDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerFundsDeposited)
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
		it.Event = new(VoyagerFundsDeposited)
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
func (it *VoyagerFundsDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerFundsDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerFundsDeposited represents a FundsDeposited event raised by the Voyager contract.
type VoyagerFundsDeposited struct {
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
func (_Voyager *VoyagerFilterer) FilterFundsDeposited(opts *bind.FilterOpts) (*VoyagerFundsDepositedIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return &VoyagerFundsDepositedIterator{contract: _Voyager.contract, event: "FundsDeposited", logs: logs, sub: sub}, nil
}

// WatchFundsDeposited is a free log subscription operation binding the contract event 0x3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_Voyager *VoyagerFilterer) WatchFundsDeposited(opts *bind.WatchOpts, sink chan<- *VoyagerFundsDeposited) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerFundsDeposited)
				if err := _Voyager.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseFundsDeposited(log types.Log) (*VoyagerFundsDeposited, error) {
	event := new(VoyagerFundsDeposited)
	if err := _Voyager.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerFundsDepositedWithMessageIterator is returned from FilterFundsDepositedWithMessage and is used to iterate over the raw logs and unpacked data for FundsDepositedWithMessage events raised by the Voyager contract.
type VoyagerFundsDepositedWithMessageIterator struct {
	Event *VoyagerFundsDepositedWithMessage // Event containing the contract specifics and raw log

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
func (it *VoyagerFundsDepositedWithMessageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerFundsDepositedWithMessage)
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
		it.Event = new(VoyagerFundsDepositedWithMessage)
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
func (it *VoyagerFundsDepositedWithMessageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerFundsDepositedWithMessageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerFundsDepositedWithMessage represents a FundsDepositedWithMessage event raised by the Voyager contract.
type VoyagerFundsDepositedWithMessage struct {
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
func (_Voyager *VoyagerFilterer) FilterFundsDepositedWithMessage(opts *bind.FilterOpts) (*VoyagerFundsDepositedWithMessageIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "FundsDepositedWithMessage")
	if err != nil {
		return nil, err
	}
	return &VoyagerFundsDepositedWithMessageIterator{contract: _Voyager.contract, event: "FundsDepositedWithMessage", logs: logs, sub: sub}, nil
}

// WatchFundsDepositedWithMessage is a free log subscription operation binding the contract event 0x044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes message)
func (_Voyager *VoyagerFilterer) WatchFundsDepositedWithMessage(opts *bind.WatchOpts, sink chan<- *VoyagerFundsDepositedWithMessage) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "FundsDepositedWithMessage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerFundsDepositedWithMessage)
				if err := _Voyager.contract.UnpackLog(event, "FundsDepositedWithMessage", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseFundsDepositedWithMessage(log types.Log) (*VoyagerFundsDepositedWithMessage, error) {
	event := new(VoyagerFundsDepositedWithMessage)
	if err := _Voyager.contract.UnpackLog(event, "FundsDepositedWithMessage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerFundsPaidIterator is returned from FilterFundsPaid and is used to iterate over the raw logs and unpacked data for FundsPaid events raised by the Voyager contract.
type VoyagerFundsPaidIterator struct {
	Event *VoyagerFundsPaid // Event containing the contract specifics and raw log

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
func (it *VoyagerFundsPaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerFundsPaid)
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
		it.Event = new(VoyagerFundsPaid)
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
func (it *VoyagerFundsPaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerFundsPaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerFundsPaid represents a FundsPaid event raised by the Voyager contract.
type VoyagerFundsPaid struct {
	MessageHash            [32]byte
	Forwarder              common.Address
	Nonce                  *big.Int
	ForwarderRouterAddress string
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterFundsPaid is a free log retrieval operation binding the contract event 0x99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e4.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress)
func (_Voyager *VoyagerFilterer) FilterFundsPaid(opts *bind.FilterOpts) (*VoyagerFundsPaidIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return &VoyagerFundsPaidIterator{contract: _Voyager.contract, event: "FundsPaid", logs: logs, sub: sub}, nil
}

// WatchFundsPaid is a free log subscription operation binding the contract event 0x99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e4.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress)
func (_Voyager *VoyagerFilterer) WatchFundsPaid(opts *bind.WatchOpts, sink chan<- *VoyagerFundsPaid) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerFundsPaid)
				if err := _Voyager.contract.UnpackLog(event, "FundsPaid", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseFundsPaid(log types.Log) (*VoyagerFundsPaid, error) {
	event := new(VoyagerFundsPaid)
	if err := _Voyager.contract.UnpackLog(event, "FundsPaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerFundsPaidWithMessageIterator is returned from FilterFundsPaidWithMessage and is used to iterate over the raw logs and unpacked data for FundsPaidWithMessage events raised by the Voyager contract.
type VoyagerFundsPaidWithMessageIterator struct {
	Event *VoyagerFundsPaidWithMessage // Event containing the contract specifics and raw log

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
func (it *VoyagerFundsPaidWithMessageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerFundsPaidWithMessage)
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
		it.Event = new(VoyagerFundsPaidWithMessage)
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
func (it *VoyagerFundsPaidWithMessageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerFundsPaidWithMessageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerFundsPaidWithMessage represents a FundsPaidWithMessage event raised by the Voyager contract.
type VoyagerFundsPaidWithMessage struct {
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
func (_Voyager *VoyagerFilterer) FilterFundsPaidWithMessage(opts *bind.FilterOpts) (*VoyagerFundsPaidWithMessageIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "FundsPaidWithMessage")
	if err != nil {
		return nil, err
	}
	return &VoyagerFundsPaidWithMessageIterator{contract: _Voyager.contract, event: "FundsPaidWithMessage", logs: logs, sub: sub}, nil
}

// WatchFundsPaidWithMessage is a free log subscription operation binding the contract event 0xf251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress, bool execFlag, bytes execData)
func (_Voyager *VoyagerFilterer) WatchFundsPaidWithMessage(opts *bind.WatchOpts, sink chan<- *VoyagerFundsPaidWithMessage) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "FundsPaidWithMessage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerFundsPaidWithMessage)
				if err := _Voyager.contract.UnpackLog(event, "FundsPaidWithMessage", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseFundsPaidWithMessage(log types.Log) (*VoyagerFundsPaidWithMessage, error) {
	event := new(VoyagerFundsPaidWithMessage)
	if err := _Voyager.contract.UnpackLog(event, "FundsPaidWithMessage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Voyager contract.
type VoyagerPausedIterator struct {
	Event *VoyagerPaused // Event containing the contract specifics and raw log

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
func (it *VoyagerPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerPaused)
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
		it.Event = new(VoyagerPaused)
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
func (it *VoyagerPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerPaused represents a Paused event raised by the Voyager contract.
type VoyagerPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Voyager *VoyagerFilterer) FilterPaused(opts *bind.FilterOpts) (*VoyagerPausedIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &VoyagerPausedIterator{contract: _Voyager.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Voyager *VoyagerFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *VoyagerPaused) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerPaused)
				if err := _Voyager.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParsePaused(log types.Log) (*VoyagerPaused, error) {
	event := new(VoyagerPaused)
	if err := _Voyager.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Voyager contract.
type VoyagerRoleAdminChangedIterator struct {
	Event *VoyagerRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *VoyagerRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerRoleAdminChanged)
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
		it.Event = new(VoyagerRoleAdminChanged)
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
func (it *VoyagerRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerRoleAdminChanged represents a RoleAdminChanged event raised by the Voyager contract.
type VoyagerRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Voyager *VoyagerFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*VoyagerRoleAdminChangedIterator, error) {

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

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &VoyagerRoleAdminChangedIterator{contract: _Voyager.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Voyager *VoyagerFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *VoyagerRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerRoleAdminChanged)
				if err := _Voyager.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseRoleAdminChanged(log types.Log) (*VoyagerRoleAdminChanged, error) {
	event := new(VoyagerRoleAdminChanged)
	if err := _Voyager.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Voyager contract.
type VoyagerRoleGrantedIterator struct {
	Event *VoyagerRoleGranted // Event containing the contract specifics and raw log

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
func (it *VoyagerRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerRoleGranted)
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
		it.Event = new(VoyagerRoleGranted)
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
func (it *VoyagerRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerRoleGranted represents a RoleGranted event raised by the Voyager contract.
type VoyagerRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Voyager *VoyagerFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*VoyagerRoleGrantedIterator, error) {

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

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &VoyagerRoleGrantedIterator{contract: _Voyager.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Voyager *VoyagerFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *VoyagerRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerRoleGranted)
				if err := _Voyager.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseRoleGranted(log types.Log) (*VoyagerRoleGranted, error) {
	event := new(VoyagerRoleGranted)
	if err := _Voyager.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Voyager contract.
type VoyagerRoleRevokedIterator struct {
	Event *VoyagerRoleRevoked // Event containing the contract specifics and raw log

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
func (it *VoyagerRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerRoleRevoked)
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
		it.Event = new(VoyagerRoleRevoked)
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
func (it *VoyagerRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerRoleRevoked represents a RoleRevoked event raised by the Voyager contract.
type VoyagerRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Voyager *VoyagerFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*VoyagerRoleRevokedIterator, error) {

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

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &VoyagerRoleRevokedIterator{contract: _Voyager.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Voyager *VoyagerFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *VoyagerRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerRoleRevoked)
				if err := _Voyager.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseRoleRevoked(log types.Log) (*VoyagerRoleRevoked, error) {
	event := new(VoyagerRoleRevoked)
	if err := _Voyager.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerUSDCDepositedIterator is returned from FilterUSDCDeposited and is used to iterate over the raw logs and unpacked data for USDCDeposited events raised by the Voyager contract.
type VoyagerUSDCDepositedIterator struct {
	Event *VoyagerUSDCDeposited // Event containing the contract specifics and raw log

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
func (it *VoyagerUSDCDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerUSDCDeposited)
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
		it.Event = new(VoyagerUSDCDeposited)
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
func (it *VoyagerUSDCDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerUSDCDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerUSDCDeposited represents a USDCDeposited event raised by the Voyager contract.
type VoyagerUSDCDeposited struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DepositId        *big.Int
	UsdcNonce        *big.Int
	SrcToken         common.Address
	Recipient        []byte
	Depositor        common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterUSDCDeposited is a free log retrieval operation binding the contract event 0xe87533be71e5bd88ef3a966dd80df4ea8ab25afc62c631369d6c3e46b45dd6c5.
//
// Solidity: event USDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes recipient, address depositor)
func (_Voyager *VoyagerFilterer) FilterUSDCDeposited(opts *bind.FilterOpts) (*VoyagerUSDCDepositedIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "USDCDeposited")
	if err != nil {
		return nil, err
	}
	return &VoyagerUSDCDepositedIterator{contract: _Voyager.contract, event: "USDCDeposited", logs: logs, sub: sub}, nil
}

// WatchUSDCDeposited is a free log subscription operation binding the contract event 0xe87533be71e5bd88ef3a966dd80df4ea8ab25afc62c631369d6c3e46b45dd6c5.
//
// Solidity: event USDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes recipient, address depositor)
func (_Voyager *VoyagerFilterer) WatchUSDCDeposited(opts *bind.WatchOpts, sink chan<- *VoyagerUSDCDeposited) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "USDCDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerUSDCDeposited)
				if err := _Voyager.contract.UnpackLog(event, "USDCDeposited", log); err != nil {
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

// ParseUSDCDeposited is a log parse operation binding the contract event 0xe87533be71e5bd88ef3a966dd80df4ea8ab25afc62c631369d6c3e46b45dd6c5.
//
// Solidity: event USDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes recipient, address depositor)
func (_Voyager *VoyagerFilterer) ParseUSDCDeposited(log types.Log) (*VoyagerUSDCDeposited, error) {
	event := new(VoyagerUSDCDeposited)
	if err := _Voyager.contract.UnpackLog(event, "USDCDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Voyager contract.
type VoyagerUnpausedIterator struct {
	Event *VoyagerUnpaused // Event containing the contract specifics and raw log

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
func (it *VoyagerUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerUnpaused)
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
		it.Event = new(VoyagerUnpaused)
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
func (it *VoyagerUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerUnpaused represents a Unpaused event raised by the Voyager contract.
type VoyagerUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Voyager *VoyagerFilterer) FilterUnpaused(opts *bind.FilterOpts) (*VoyagerUnpausedIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &VoyagerUnpausedIterator{contract: _Voyager.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Voyager *VoyagerFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *VoyagerUnpaused) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerUnpaused)
				if err := _Voyager.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseUnpaused(log types.Log) (*VoyagerUnpaused, error) {
	event := new(VoyagerUnpaused)
	if err := _Voyager.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
