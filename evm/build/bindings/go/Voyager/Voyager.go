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
	Bin: "0x60a06040523480156200001157600080fd5b506040516200458e3803806200458e8339810160408190526200003491620002aa565b6001805461ffff19168117905560026200004f838262000410565b506001600160a01b03878116608052600680546001600160a01b0319908116878416179091556004805482168984161790556005805490911691871691909117905582516020840120600355600a819055620000ad60003362000112565b620000d97f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0783362000112565b620001057f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c3362000112565b50505050505050620004dc565b6000828152602081815260408083206001600160a01b038516845290915290205460ff16620001af576000828152602081815260408083206001600160a01b03851684529091529020805460ff191660011790556200016e3390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45b5050565b80516001600160a01b0381168114620001cb57600080fd5b919050565b634e487b7160e01b600052604160045260246000fd5b60006001600160401b0380841115620002035762000203620001d0565b604051601f8501601f19908116603f011681019082821181831017156200022e576200022e620001d0565b816040528093508581528686860111156200024857600080fd5b600092505b858310156200026d5782850151602084830101526020830192506200024d565b6000602087830101525050509392505050565b600082601f8301126200029257600080fd5b620002a383835160208501620001e6565b9392505050565b600080600080600080600060e0888a031215620002c657600080fd5b620002d188620001b3565b9650620002e160208901620001b3565b9550620002f160408901620001b3565b94506200030160608901620001b3565b60808901519094506001600160401b03808211156200031f57600080fd5b818a0191508a601f8301126200033457600080fd5b620003458b835160208501620001e6565b945060a08a01519150808211156200035c57600080fd5b506200036b8a828b0162000280565b92505060c0880151905092959891949750929550565b600181811c908216806200039657607f821691505b602082108103620003b757634e487b7160e01b600052602260045260246000fd5b50919050565b601f8211156200040b57600081815260208120601f850160051c81016020861015620003e65750805b601f850160051c820191505b818110156200040757828155600101620003f2565b5050505b505050565b81516001600160401b038111156200042c576200042c620001d0565b62000444816200043d845462000381565b84620003bd565b602080601f8311600181146200047c5760008415620004635750858301515b600019600386901b1c1916600185901b17855562000407565b600085815260208120601f198616915b82811015620004ad578886015182559484019460019091019084016200048c565b5085821015620004cc5787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b6080516140506200053e6000396000818161026501528181610a8201528181610f22015281816112d00152818161135c0152818161189e0152818161192a01528181611b0c01528181611b980152818161225301526122a901526140506000f3fe6080604052600436106102195760003560e01c80638456cb591161011d578063c402e42f116100b0578063db618e2a1161007f578063de35f5cb11610064578063de35f5cb14610696578063eb0cde1d146106ac578063fd5ad37c146106d957600080fd5b8063db618e2a1461063f578063ddd224f11461067357600080fd5b8063c402e42f146105c2578063c44e947e146105d5578063d547741f146105eb578063d9dc86941461060b57600080fd5b8063a217fddf116100ec578063a217fddf14610567578063acad29891461057c578063ad7c17ee1461059c578063bf28ae63146105af57600080fd5b80638456cb59146104cc57806391d14854146104e15780639a8a059214610532578063a07d48211461054757600080fd5b80633e52bc62116101b05780635929aab41161017f5780635cccd358116101645780635cccd3581461042757806378e0f9bd1461048c578063839006f2146104ac57600080fd5b80635929aab4146103f75780635c975abb1461040a57600080fd5b80633e52bc621461038c5780633f4ba83a1461039f57806346117830146103b45780634b7b9476146103e157600080fd5b806328a8da26116101ec57806328a8da26146103175780632cc499ba1461032c5780632f2ff15d1461034c57806336568abe1461036c57600080fd5b806301ffc9a71461021e57806317fcb39b146102535780631aa6485a146102ac578063248a9ca3146102d9575b600080fd5b34801561022a57600080fd5b5061023e610239366004612e19565b610709565b60405190151581526020015b60405180910390f35b34801561025f57600080fd5b506102877f000000000000000000000000000000000000000000000000000000000000000081565b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200161024a565b3480156102b857600080fd5b506102cc6102c736600461301f565b6107a2565b60405161024a9190613122565b3480156102e557600080fd5b506103096102f4366004613135565b60009081526020819052604090206001015490565b60405190815260200161024a565b61032a610325366004613180565b610940565b005b34801561033857600080fd5b5061032a61034736600461331c565b610bdd565b34801561035857600080fd5b5061032a6103673660046133cb565b610d01565b34801561037857600080fd5b5061032a6103873660046133cb565b610d2b565b61032a61039a3660046133fb565b610dda565b3480156103ab57600080fd5b5061032a611201565b3480156103c057600080fd5b506006546102879073ffffffffffffffffffffffffffffffffffffffff1681565b3480156103ed57600080fd5b50610309600a5481565b61032a6104053660046134da565b61123e565b34801561041657600080fd5b50600154610100900460ff1661023e565b34801561043357600080fd5b5061045b7fccdde8d00000000000000000000000000000000000000000000000000000000081565b6040517fffffffff00000000000000000000000000000000000000000000000000000000909116815260200161024a565b34801561049857600080fd5b5061032a6104a736600461357e565b611497565b3480156104b857600080fd5b5061032a6104c736600461357e565b611509565b3480156104d857600080fd5b5061032a61162a565b3480156104ed57600080fd5b5061023e6104fc3660046133cb565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b34801561053e57600080fd5b506102cc611664565b34801561055357600080fd5b5061032a61056236600461359b565b6116f2565b34801561057357600080fd5b50610309600081565b34801561058857600080fd5b5061032a6105973660046135d0565b611728565b61032a6105aa36600461363a565b6117cb565b61032a6105bd366004613684565b611a7a565b61032a6105d0366004613701565b611cd0565b3480156105e157600080fd5b5061030960035481565b3480156105f757600080fd5b5061032a6106063660046133cb565b611ffb565b34801561061757600080fd5b506103097f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b34801561064b57600080fd5b506103097f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b34801561067f57600080fd5b506103096ec097ce7bc90715b34b9f100000000081565b3480156106a257600080fd5b5061030960075481565b3480156106b857600080fd5b506004546102879073ffffffffffffffffffffffffffffffffffffffff1681565b3480156106e557600080fd5b5061023e6106f4366004613135565b60096020526000908152604090205460ff1681565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b00000000000000000000000000000000000000000000000000000000148061079c57507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b60045460609073ffffffffffffffffffffffffffffffffffffffff1633146107f6576040517ffc9dfe8500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8585604051610806929190613759565b604051809103902060035414610848576040517f23dfe1fb00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008060008680602001905181019061086191906137c4565b925092509250600082519050815181146108a7576040517f94809d2700000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60005b835181101561092257610910858483815181106108c9576108c961389d565b60200260200101518684815181106108e3576108e361389d565b602002602001015173ffffffffffffffffffffffffffffffffffffffff166120209092919063ffffffff16565b8061091a816138fb565b9150506108aa565b50506040805160208101909152600081529998505050505050505050565b6109486120f4565b610975600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b61097d612162565b81516020808401516040808601516060870151608088015160a089015193516000976109af9790969591309101613933565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe081840301815291815281516020928301206000818152600990935291205490915060ff1615610a2f576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260096020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055606083015173ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000008116911603610b285782513414610ae4576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b82516060840151610b119173ffffffffffffffffffffffffffffffffffffffff90911690339030906121d4565b610b2383608001518460000151612232565b610b59565b608083015183516060850151610b599273ffffffffffffffffffffffffffffffffffffffff909116913391906121d4565b7f99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e48133600760008154610b8b906138fb565b9182905550604051610ba1939291908790613994565b60405180910390a150610bd9600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b5050565b6000610be88161235d565b8151835114610c58576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152600e60248201527f696e76616c6964206c656e67746800000000000000000000000000000000000060448201526064015b60405180910390fd5b60005b8251811015610cfb57828181518110610c7657610c7661389d565b602002602001015160086000868481518110610c9457610c9461389d565b602090810291909101810151825281810192909252604001600020825181547fffffffffffffffffffffffffffffffffffffffffffffffffffffffff000000001663ffffffff90911617815591015160019091015580610cf3816138fb565b915050610c5b565b50505050565b600082815260208190526040902060010154610d1c8161235d565b610d268383612367565b505050565b73ffffffffffffffffffffffffffffffffffffffff81163314610dd0576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c6600000000000000000000000000000000006064820152608401610c4f565b610bd98282612457565b610de26120f4565b610e0f600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610e17612162565b81516020808401516040808601516060870151608088015160a089015160c08a01519451600098610e4f9890979630929091016139d9565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe081840301815291815281516020928301206000818152600990935291205490915060ff1615610ecf576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260096020526040902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055606083015173ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000008116911603610fc85782513414610f84576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b82516060840151610fb19173ffffffffffffffffffffffffffffffffffffffff90911690339030906121d4565b610fc383608001518460000151612232565b610ff9565b608083015183516060850151610ff99273ffffffffffffffffffffffffffffffffffffffff909116913391906121d4565b6060600061100b85608001513b151590565b801561101c575060008560c0015151115b1561117b57846080015173ffffffffffffffffffffffffffffffffffffffff1663ccdde8d060e01b866060015187600001518860c0015160405160240161106593929190613a4f565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff000000000000000000000000000000000000000000000000000000009094169390931790925290516110ee9190613a8d565b6000604051808303816000865af19150503d806000811461112b576040519150601f19603f3d011682016040523d82523d6000602084013e611130565b606091505b5092509050801580156111445750600a545a105b1561117b576040517f9e82ca7900000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7ff251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a83336007600081546111ad906138fb565b91829055506040516111c793929190899087908990613aa9565b60405180910390a1505050610bd9600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c61122b8161235d565b61123361250e565b61123b61257f565b50565b6112466120f4565b611273600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b61127b612162565b6ec097ce7bc90715b34b9f100000000083118061129757508282115b156112ce576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff16036113e05734831461135a576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b1580156113c257600080fd5b505af11580156113d6573d6000803e3d6000fd5b5050505050611402565b61140273ffffffffffffffffffffffffffffffffffffffff85163330866121d4565b7f044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b3188848985600760008154611436906138fb565b91829055506040516114569594939291908b908e908e9033908c90613b54565b60405180910390a161148d600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b5050505050505050565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0786114c18161235d565b50600680547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff92909216919091179055565b60006115148161235d565b61151c6120f4565b611549600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6040517f70a082310000000000000000000000000000000000000000000000000000000081523060048201526115fb90339073ffffffffffffffffffffffffffffffffffffffff8516906370a0823190602401602060405180830381865afa1580156115b9573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906115dd9190613bd2565b73ffffffffffffffffffffffffffffffffffffffff85169190612020565b610bd9600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c6116548161235d565b61165c612162565b61123b6125fc565b6002805461167190613beb565b80601f016020809104026020016040519081016040528092919081815260200182805461169d90613beb565b80156116ea5780601f106116bf576101008083540402835291602001916116ea565b820191906000526020600020905b8154815290600101906020018083116116cd57829003601f168201915b505050505081565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07861171c8161235d565b6002610d268382613c8c565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0786117528161235d565b8360010361179f57600480547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff87161790556117c4565b836002036117c45782826040516117b7929190613759565b6040519081900390206003555b5050505050565b6117d36120f4565b611800600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b611808612162565b801561189c57341561181c5761181c613da6565b7f2ff801d663c7da6b5ada3105e956df9c2b516b80e5c5c4fa5788b2c0ecca498784600084600760008154611850906138fb565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152821515608082015260a00160405180910390a1611a4b565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff168473ffffffffffffffffffffffffffffffffffffffff16036119ae57348314611928576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561199057600080fd5b505af11580156119a4573d6000803e3d6000fd5b50505050506119d0565b6119d073ffffffffffffffffffffffffffffffffffffffff85163330866121d4565b7f2ff801d663c7da6b5ada3105e956df9c2b516b80e5c5c4fa5788b2c0ecca4987848484600760008154611a03906138fb565b91829055506040805173ffffffffffffffffffffffffffffffffffffffff90951685526020850193909352918301526060820152821515608082015260a00160405180910390a15b610cfb600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b611a826120f4565b611aaf600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b611ab7612162565b6ec097ce7bc90715b34b9f1000000000821180611ad357508181115b15611b0a576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff1603611c1c57348214611b96576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b158015611bfe57600080fd5b505af1158015611c12573d6000803e3d6000fd5b5050505050611c3e565b611c3e73ffffffffffffffffffffffffffffffffffffffff84163330856121d4565b7f3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f9687838884600760008154611c72906138fb565b9182905550604051611c909594939291908a908d908d903390613dd5565b60405180910390a1611cc7600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b50505050505050565b611cd86120f4565b611d05600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b611d0d612162565b60008381526008602052604090205463ffffffff1615801590611d47575060055473ffffffffffffffffffffffffffffffffffffffff1615155b611dd3576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602d60248201527f75736463206e6f7420737570706f7274656420656974686572206f6e2073726360448201527f206f6e2064737420636861696e000000000000000000000000000000000000006064820152608401610c4f565b6ec097ce7bc90715b34b9f1000000000811115611e1c576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600554611e419073ffffffffffffffffffffffffffffffffffffffff163330846121d4565b600654600554611e6b9173ffffffffffffffffffffffffffffffffffffffff918216911683612658565b600654600084815260086020526040812054909173ffffffffffffffffffffffffffffffffffffffff1690636fd3504e90849063ffffffff16611ead87613e3f565b60055460405160e086901b7fffffffff00000000000000000000000000000000000000000000000000000000168152600481019490945263ffffffff9092166024840152604483015273ffffffffffffffffffffffffffffffffffffffff1660648201526084016020604051808303816000875af1158015611f33573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611f579190613e81565b90507fe87533be71e5bd88ef3a966dd80df4ea8ab25afc62c631369d6c3e46b45dd6c5858386600760008154611f8c906138fb565b9182905550600554604051611fc39594939291889173ffffffffffffffffffffffffffffffffffffffff909116908b903390613eab565b60405180910390a150610cfb600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b6000828152602081905260409020600101546120168161235d565b610d268383612457565b60405173ffffffffffffffffffffffffffffffffffffffff8316602482015260448101829052610d269084907fa9059cbb00000000000000000000000000000000000000000000000000000000906064015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff00000000000000000000000000000000000000000000000000000000909316929092179091526127da565b60015460ff16612160576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c006044820152606401610c4f565b565b600154610100900460ff1615612160576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a20706175736564000000000000000000000000000000006044820152606401610c4f565b60405173ffffffffffffffffffffffffffffffffffffffff80851660248301528316604482015260648101829052610cfb9085907f23b872dd0000000000000000000000000000000000000000000000000000000090608401612072565b813b1561227a57610bd973ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000168383612020565b6040517f2e1a7d4d000000000000000000000000000000000000000000000000000000008152600481018290527f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1690632e1a7d4d90602401600060405180830381600087803b15801561230257600080fd5b505af1158015612316573d6000803e3d6000fd5b505060405173ffffffffffffffffffffffffffffffffffffffff8516925083156108fc02915083906000818181858888f19350505050158015610d26573d6000803e3d6000fd5b61123b81336128e9565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610bd95760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556123f93390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1615610bd95760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b600154610100900460ff16612160576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601460248201527f5061757361626c653a206e6f74207061757365640000000000000000000000006044820152606401610c4f565b61258761250e565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff1690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b612604612162565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a2586125d23390565b8015806126f857506040517fdd62ed3e00000000000000000000000000000000000000000000000000000000815230600482015273ffffffffffffffffffffffffffffffffffffffff838116602483015284169063dd62ed3e90604401602060405180830381865afa1580156126d2573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906126f69190613bd2565b155b612784576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152603660248201527f5361666545524332303a20617070726f76652066726f6d206e6f6e2d7a65726f60448201527f20746f206e6f6e2d7a65726f20616c6c6f77616e6365000000000000000000006064820152608401610c4f565b60405173ffffffffffffffffffffffffffffffffffffffff8316602482015260448101829052610d269084907f095ea7b30000000000000000000000000000000000000000000000000000000090606401612072565b600061283c826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff166129a19092919063ffffffff16565b905080516000148061285d57508080602001905181019061285d9190613f1d565b610d26576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f742073756363656564000000000000000000000000000000000000000000006064820152608401610c4f565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610bd957612927816129b8565b6129328360206129d7565b604051602001612943929190613f3a565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a0000000000000000000000000000000000000000000000000000000008252610c4f91600401613122565b60606129b08484600085612c21565b949350505050565b606061079c73ffffffffffffffffffffffffffffffffffffffff831660145b606060006129e6836002613fbb565b6129f1906002613fd2565b67ffffffffffffffff811115612a0957612a09612ea4565b6040519080825280601f01601f191660200182016040528015612a33576020820181803683370190505b5090507f300000000000000000000000000000000000000000000000000000000000000081600081518110612a6a57612a6a61389d565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f780000000000000000000000000000000000000000000000000000000000000081600181518110612acd57612acd61389d565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053506000612b09846002613fbb565b612b14906001613fd2565b90505b6001811115612bb1577f303132333435363738396162636465660000000000000000000000000000000085600f1660108110612b5557612b5561389d565b1a60f81b828281518110612b6b57612b6b61389d565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c93612baa81613fe5565b9050612b17565b508315612c1a576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e746044820152606401610c4f565b9392505050565b606082471015612cb3576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c00000000000000000000000000000000000000000000000000006064820152608401610c4f565b6000808673ffffffffffffffffffffffffffffffffffffffff168587604051612cdc9190613a8d565b60006040518083038185875af1925050503d8060008114612d19576040519150601f19603f3d011682016040523d82523d6000602084013e612d1e565b606091505b5091509150612d2f87838387612d3a565b979650505050505050565b60608315612dd0578251600003612dc95773ffffffffffffffffffffffffffffffffffffffff85163b612dc9576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e74726163740000006044820152606401610c4f565b50816129b0565b6129b08383815115612de55781518083602001fd5b806040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610c4f9190613122565b600060208284031215612e2b57600080fd5b81357fffffffff0000000000000000000000000000000000000000000000000000000081168114612c1a57600080fd5b60008083601f840112612e6d57600080fd5b50813567ffffffffffffffff811115612e8557600080fd5b602083019150836020828501011115612e9d57600080fd5b9250929050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b60405160c0810167ffffffffffffffff81118282101715612ef657612ef6612ea4565b60405290565b6040805190810167ffffffffffffffff81118282101715612ef657612ef6612ea4565b60405160e0810167ffffffffffffffff81118282101715612ef657612ef6612ea4565b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff81118282101715612f8957612f89612ea4565b604052919050565b600082601f830112612fa257600080fd5b813567ffffffffffffffff811115612fbc57612fbc612ea4565b612fed60207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f84011601612f42565b81815284602083860101111561300257600080fd5b816020850160208301376000918101602001919091529392505050565b60008060008060006060868803121561303757600080fd5b853567ffffffffffffffff8082111561304f57600080fd5b61305b89838a01612e5b565b9097509550602088013591508082111561307457600080fd5b61308089838a01612f91565b9450604088013591508082111561309657600080fd5b506130a388828901612e5b565b969995985093965092949392505050565b60005b838110156130cf5781810151838201526020016130b7565b50506000910152565b600081518084526130f08160208601602086016130b4565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b602081526000612c1a60208301846130d8565b60006020828403121561314757600080fd5b5035919050565b73ffffffffffffffffffffffffffffffffffffffff8116811461123b57600080fd5b803561317b8161314e565b919050565b6000806040838503121561319357600080fd5b823567ffffffffffffffff808211156131ab57600080fd5b9084019060c082870312156131bf57600080fd5b6131c7612ed3565b82358152602083013560208201526040830135604082015260608301356131ed8161314e565b606082015260808301356132008161314e565b608082015260a08301358281111561321757600080fd5b61322388828601612f91565b60a0830152509350602085013591508082111561323f57600080fd5b5061324c85828601612f91565b9150509250929050565b600067ffffffffffffffff82111561327057613270612ea4565b5060051b60200190565b600082601f83011261328b57600080fd5b813560206132a061329b83613256565b612f42565b82815260069290921b840181019181810190868411156132bf57600080fd5b8286015b8481101561331157604081890312156132dc5760008081fd5b6132e4612efc565b813563ffffffff811681146132f95760008081fd5b815281850135858201528352918301916040016132c3565b509695505050505050565b6000806040838503121561332f57600080fd5b823567ffffffffffffffff8082111561334757600080fd5b818501915085601f83011261335b57600080fd5b8135602061336b61329b83613256565b82815260059290921b8401810191818101908984111561338a57600080fd5b948201945b838610156133a85785358252948201949082019061338f565b965050860135925050808211156133be57600080fd5b5061324c8582860161327a565b600080604083850312156133de57600080fd5b8235915060208301356133f08161314e565b809150509250929050565b6000806040838503121561340e57600080fd5b823567ffffffffffffffff8082111561342657600080fd5b9084019060e0828703121561343a57600080fd5b613442612f1f565b82358152602083013560208201526040830135604082015261346660608401613170565b606082015261347760808401613170565b608082015260a08301358281111561348e57600080fd5b61349a88828601612f91565b60a08301525060c0830135828111156134b257600080fd5b6134be88828601612f91565b60c0830152509350602085013591508082111561323f57600080fd5b60008060008060008060008060e0898b0312156134f657600080fd5b8835975060208901359650604089013567ffffffffffffffff8082111561351c57600080fd5b6135288c838d01612e5b565b909850965060608b0135915061353d8261314e565b90945060808a0135935060a08a0135925060c08a0135908082111561356157600080fd5b5061356e8b828c01612f91565b9150509295985092959890939650565b60006020828403121561359057600080fd5b8135612c1a8161314e565b6000602082840312156135ad57600080fd5b813567ffffffffffffffff8111156135c457600080fd5b6129b084828501612f91565b600080600080606085870312156135e657600080fd5b84356135f18161314e565b935060208501359250604085013567ffffffffffffffff81111561361457600080fd5b61362087828801612e5b565b95989497509550505050565b801515811461123b57600080fd5b6000806000806080858703121561365057600080fd5b843561365b8161314e565b9350602085013592506040850135915060608501356136798161362c565b939692955090935050565b600080600080600080600060c0888a03121561369f57600080fd5b8735965060208801359550604088013567ffffffffffffffff8111156136c457600080fd5b6136d08a828b01612e5b565b90965094505060608801356136e48161314e565b969995985093969295946080840135945060a09093013592915050565b6000806000806080858703121561371757600080fd5b8435935060208501359250604085013567ffffffffffffffff81111561373c57600080fd5b61374887828801612f91565b949793965093946060013593505050565b8183823760009101908152919050565b600082601f83011261377a57600080fd5b8151602061378a61329b83613256565b82815260059290921b840181019181810190868411156137a957600080fd5b8286015b8481101561331157805183529183019183016137ad565b6000806000606084860312156137d957600080fd5b83516137e48161314e565b8093505060208085015167ffffffffffffffff8082111561380457600080fd5b818701915087601f83011261381857600080fd5b815161382661329b82613256565b81815260059190911b8301840190848101908a83111561384557600080fd5b938501935b8285101561386c57845161385d8161314e565b8252938501939085019061384a565b60408a0151909750945050508083111561388557600080fd5b505061389386828701613769565b9150509250925092565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff820361392c5761392c6138cc565b5060010190565b878152866020820152856040820152600073ffffffffffffffffffffffffffffffffffffffff8087166060840152808616608084015260e060a084015261397d60e08401866130d8565b915080841660c08401525098975050505050505050565b84815273ffffffffffffffffffffffffffffffffffffffff841660208201528260408201526080606082015260006139cf60808301846130d8565b9695505050505050565b60006101008a835289602084015288604084015273ffffffffffffffffffffffffffffffffffffffff808916606085015280881660808501528160a0850152613a24828501886130d8565b90861660c085015283810360e08501529050613a4081856130d8565b9b9a5050505050505050505050565b73ffffffffffffffffffffffffffffffffffffffff84168152826020820152606060408201526000613a8460608301846130d8565b95945050505050565b60008251613a9f8184602087016130b4565b9190910192915050565b86815273ffffffffffffffffffffffffffffffffffffffff8616602082015284604082015260c060608201526000613ae460c08301866130d8565b841515608084015282810360a0840152613afe81856130d8565b9998505050505050505050565b8183528181602085013750600060208284010152600060207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f840116840101905092915050565b60006101208c83528b60208401528a604084015289606084015288608084015273ffffffffffffffffffffffffffffffffffffffff80891660a08501528160c0850152613ba4828501888a613b0b565b90861660e08501528381036101008501529050613bc181856130d8565b9d9c50505050505050505050505050565b600060208284031215613be457600080fd5b5051919050565b600181811c90821680613bff57607f821691505b602082108103613c38577f4e487b7100000000000000000000000000000000000000000000000000000000600052602260045260246000fd5b50919050565b601f821115610d2657600081815260208120601f850160051c81016020861015613c655750805b601f850160051c820191505b81811015613c8457828155600101613c71565b505050505050565b815167ffffffffffffffff811115613ca657613ca6612ea4565b613cba81613cb48454613beb565b84613c3e565b602080601f831160018114613d0d5760008415613cd75750858301515b7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600386901b1c1916600185901b178555613c84565b6000858152602081207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08616915b82811015613d5a57888601518255948401946001909101908401613d3b565b5085821015613d9657878501517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600388901b60f8161c191681555b5050505050600190811b01905550565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052600160045260246000fd5b60006101008b83528a602084015289604084015288606084015287608084015273ffffffffffffffffffffffffffffffffffffffff80881660a08501528160c0850152613e258285018789613b0b565b925080851660e085015250509a9950505050505050505050565b80516020808301519190811015613c38577fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff60209190910360031b1b16919050565b600060208284031215613e9357600080fd5b815167ffffffffffffffff81168114612c1a57600080fd5b60006101008a835289602084015288604084015287606084015267ffffffffffffffff8716608084015273ffffffffffffffffffffffffffffffffffffffff80871660a08501528160c0850152613f04828501876130d8565b925080851660e085015250509998505050505050505050565b600060208284031215613f2f57600080fd5b8151612c1a8161362c565b7f416363657373436f6e74726f6c3a206163636f756e7420000000000000000000815260008351613f728160178501602088016130b4565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351613faf8160288401602088016130b4565b01602801949350505050565b808202811582820484141761079c5761079c6138cc565b8082018082111561079c5761079c6138cc565b600081613ff457613ff46138cc565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fea2646970667358221220dd002d582ee8b8a72b36cded587201b0c291ce856aa619254f50f43d9162ede564736f6c63430008150033",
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
