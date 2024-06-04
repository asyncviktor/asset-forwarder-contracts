// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package Faucet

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

// FaucetMetaData contains all meta data concerning the Faucet contract.
var FaucetMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"tokens\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"limits\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"receive\",\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"distributeToken\",\"inputs\":[{\"name\":\"tokenAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"fetchBalance\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"lastSent\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"timeLimit\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tokenAmount\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"updateTimeLimit\",\"inputs\":[{\"name\":\"newTimeLimit\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"whitelistToken\",\"inputs\":[{\"name\":\"tokens\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"amounts\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawFee\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"addresspayable\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"error\",\"name\":\"InsufficientFunds\",\"inputs\":[{\"name\":\"tokenAddress\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"TokenAlreadySent\",\"inputs\":[{\"name\":\"tokenAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"user\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x6080604052620151806002553480156200001857600080fd5b5060405162001524380380620015248339810160408190526200003b91620001d1565b600080546001600160a01b031916331790558051825114620000615762000061620002af565b60005b8251811015620000e657818181518110620000835762000083620002c5565b602002602001015160016000858481518110620000a457620000a4620002c5565b60200260200101516001600160a01b03166001600160a01b03168152602001908152602001600020819055508080620000dd90620002db565b91505062000064565b50505062000303565b634e487b7160e01b600052604160045260246000fd5b604051601f8201601f191681016001600160401b0381118282101715620001305762000130620000ef565b604052919050565b60006001600160401b03821115620001545762000154620000ef565b5060051b60200190565b600082601f8301126200017057600080fd5b8151602062000189620001838362000138565b62000105565b82815260059290921b84018101918181019086841115620001a957600080fd5b8286015b84811015620001c65780518352918301918301620001ad565b509695505050505050565b60008060408385031215620001e557600080fd5b82516001600160401b0380821115620001fd57600080fd5b818501915085601f8301126200021257600080fd5b8151602062000225620001838362000138565b82815260059290921b840181019181810190898411156200024557600080fd5b948201945b838610156200027c5785516001600160a01b03811681146200026c5760008081fd5b825294820194908201906200024a565b918801519196509093505050808211156200029657600080fd5b50620002a5858286016200015e565b9150509250929050565b634e487b7160e01b600052600160045260246000fd5b634e487b7160e01b600052603260045260246000fd5b600060018201620002fc57634e487b7160e01b600052601160045260246000fd5b5060010190565b61121180620003136000396000f3fe60806040526004361061009a5760003560e01c80638e4a9a9a11610069578063a96b7f051161004e578063a96b7f05146101b8578063c08d1fe5146101e5578063ed2872b1146101fb57600080fd5b80638e4a9a9a14610178578063a312ac971461019857600080fd5b80631ac3ddeb146100a65780636667b3e3146100c857806386d74037146101135780638da5cb5b1461012657600080fd5b366100a157005b600080fd5b3480156100b257600080fd5b506100c66100c1366004610f38565b61021b565b005b3480156100d457600080fd5b506101006100e3366004610f5c565b600360209081526000928352604080842090915290825290205481565b6040519081526020015b60405180910390f35b6100c6610121366004610f38565b610471565b34801561013257600080fd5b506000546101539073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200161010a565b34801561018457600080fd5b506100c6610193366004610fe1565b6108a0565b3480156101a457600080fd5b506100c66101b336600461104d565b610a19565b3480156101c457600080fd5b506101006101d3366004610f38565b60016020526000908152604090205481565b3480156101f157600080fd5b5061010060025481565b34801561020757600080fd5b50610100610216366004610f38565b610a9f565b60005473ffffffffffffffffffffffffffffffffffffffff1633146102a1576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601c60248201527f4f6e6c79206f776e65722063616e20776974686472617720666565730000000060448201526064015b60405180910390fd5b4773eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff831614610364576040517f70a0823100000000000000000000000000000000000000000000000000000000815230600482015273ffffffffffffffffffffffffffffffffffffffff8316906370a0823190602401602060405180830381865afa15801561033d573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906103619190611066565b90505b73eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff83160361044c57604051600090339083908381818185875af1925050503d80600081146103d7576040519150601f19603f3d011682016040523d82523d6000602084013e6103dc565b606091505b5050905080610447576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601c60248201527f4e617469766520746f6b656e207472616e73666572206661696c6564000000006044820152606401610298565b505050565b61046d73ffffffffffffffffffffffffffffffffffffffff83163383610b6d565b5050565b60025473ffffffffffffffffffffffffffffffffffffffff821660009081526003602090815260408083203384529091529020546104af90426110ae565b1015610517576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601660248201527f54696d65206c696d6974206e6f742072656163686564000000000000000000006044820152606401610298565b6040517fed2872b100000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff82166004820152600090309063ed2872b190602401602060405180830381865afa158015610584573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906105a89190611066565b73ffffffffffffffffffffffffffffffffffffffff831660009081526001602052604090205490915081811115610623576040517f9fc47b7700000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff84166004820152602401610298565b73eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff84160361070c57604051600090339083908381818185875af1925050503d8060008114610696576040519150601f19603f3d011682016040523d82523d6000602084013e61069b565b606091505b5050905080610706576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601c60248201527f4e617469766520746f6b656e207472616e73666572206661696c6564000000006044820152606401610298565b5061086a565b6040513360248201526044810182905260009073ffffffffffffffffffffffffffffffffffffffff851690606401604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb00000000000000000000000000000000000000000000000000000000179052516107bb91906110e5565b6000604051808303816000865af19150503d80600081146107f8576040519150601f19603f3d011682016040523d82523d6000602084013e6107fd565b606091505b5050905080610868576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601560248201527f546f6b656e205472616e73666572204661696c656400000000000000000000006044820152606401610298565b505b505073ffffffffffffffffffffffffffffffffffffffff1660009081526003602090815260408083203384529091529020429055565b60005473ffffffffffffffffffffffffffffffffffffffff163314610921576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f4f6e6c79206f776e65722063616e2077686974656c69737420746f6b656e73006044820152606401610298565b82811461098a576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601660248201527f417272617973206c656e677468206d69736d61746368000000000000000000006044820152606401610298565b60005b83811015610a12578282828181106109a7576109a7611101565b90506020020135600160008787858181106109c4576109c4611101565b90506020020160208101906109d99190610f38565b73ffffffffffffffffffffffffffffffffffffffff16815260208101919091526040016000205580610a0a81611130565b91505061098d565b5050505050565b60005473ffffffffffffffffffffffffffffffffffffffff163314610a9a576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f4f6e6c79206f776e65722063616e207570646174652074696d65206c696d69746044820152606401610298565b600255565b600073eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff831603610ad9575047919050565b6040517f70a0823100000000000000000000000000000000000000000000000000000000815230600482015273ffffffffffffffffffffffffffffffffffffffff8316906370a0823190602401602060405180830381865afa158015610b43573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610b679190611066565b92915050565b6040805173ffffffffffffffffffffffffffffffffffffffff8416602482015260448082018490528251808303909101815260649091019091526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb000000000000000000000000000000000000000000000000000000001790526104479084906000610c57826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff16610d049092919063ffffffff16565b9050805160001480610c78575080806020019051810190610c789190611168565b610447576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f742073756363656564000000000000000000000000000000000000000000006064820152608401610298565b6060610d138484600085610d1b565b949350505050565b606082471015610dad576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c00000000000000000000000000000000000000000000000000006064820152608401610298565b6000808673ffffffffffffffffffffffffffffffffffffffff168587604051610dd691906110e5565b60006040518083038185875af1925050503d8060008114610e13576040519150601f19603f3d011682016040523d82523d6000602084013e610e18565b606091505b5091509150610e2987838387610e34565b979650505050505050565b60608315610eca578251600003610ec35773ffffffffffffffffffffffffffffffffffffffff85163b610ec3576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e74726163740000006044820152606401610298565b5081610d13565b610d138383815115610edf5781518083602001fd5b806040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610298919061118a565b73ffffffffffffffffffffffffffffffffffffffff81168114610f3557600080fd5b50565b600060208284031215610f4a57600080fd5b8135610f5581610f13565b9392505050565b60008060408385031215610f6f57600080fd5b8235610f7a81610f13565b91506020830135610f8a81610f13565b809150509250929050565b60008083601f840112610fa757600080fd5b50813567ffffffffffffffff811115610fbf57600080fd5b6020830191508360208260051b8501011115610fda57600080fd5b9250929050565b60008060008060408587031215610ff757600080fd5b843567ffffffffffffffff8082111561100f57600080fd5b61101b88838901610f95565b9096509450602087013591508082111561103457600080fd5b5061104187828801610f95565b95989497509550505050565b60006020828403121561105f57600080fd5b5035919050565b60006020828403121561107857600080fd5b5051919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b81810381811115610b6757610b6761107f565b60005b838110156110dc5781810151838201526020016110c4565b50506000910152565b600082516110f78184602087016110c1565b9190910192915050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82036111615761116161107f565b5060010190565b60006020828403121561117a57600080fd5b81518015158114610f5557600080fd5b60208152600082518060208401526111a98160408501602087016110c1565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016919091016040019291505056fea26469706673582212200efd045ba94ea0c2137c8de9c1cb93d8de964fbf389c942f881a2a343f9ff48564736f6c63430008140033",
}

// FaucetABI is the input ABI used to generate the binding from.
// Deprecated: Use FaucetMetaData.ABI instead.
var FaucetABI = FaucetMetaData.ABI

// FaucetBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use FaucetMetaData.Bin instead.
var FaucetBin = FaucetMetaData.Bin

// DeployFaucet deploys a new Ethereum contract, binding an instance of Faucet to it.
func DeployFaucet(auth *bind.TransactOpts, backend bind.ContractBackend, tokens []common.Address, limits []*big.Int) (common.Address, *types.Transaction, *Faucet, error) {
	parsed, err := FaucetMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(FaucetBin), backend, tokens, limits)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Faucet{FaucetCaller: FaucetCaller{contract: contract}, FaucetTransactor: FaucetTransactor{contract: contract}, FaucetFilterer: FaucetFilterer{contract: contract}}, nil
}

// Faucet is an auto generated Go binding around an Ethereum contract.
type Faucet struct {
	FaucetCaller     // Read-only binding to the contract
	FaucetTransactor // Write-only binding to the contract
	FaucetFilterer   // Log filterer for contract events
}

// FaucetCaller is an auto generated read-only Go binding around an Ethereum contract.
type FaucetCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FaucetTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FaucetTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FaucetFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FaucetFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FaucetSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FaucetSession struct {
	Contract     *Faucet           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FaucetCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FaucetCallerSession struct {
	Contract *FaucetCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// FaucetTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FaucetTransactorSession struct {
	Contract     *FaucetTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FaucetRaw is an auto generated low-level Go binding around an Ethereum contract.
type FaucetRaw struct {
	Contract *Faucet // Generic contract binding to access the raw methods on
}

// FaucetCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FaucetCallerRaw struct {
	Contract *FaucetCaller // Generic read-only contract binding to access the raw methods on
}

// FaucetTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FaucetTransactorRaw struct {
	Contract *FaucetTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFaucet creates a new instance of Faucet, bound to a specific deployed contract.
func NewFaucet(address common.Address, backend bind.ContractBackend) (*Faucet, error) {
	contract, err := bindFaucet(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Faucet{FaucetCaller: FaucetCaller{contract: contract}, FaucetTransactor: FaucetTransactor{contract: contract}, FaucetFilterer: FaucetFilterer{contract: contract}}, nil
}

// NewFaucetCaller creates a new read-only instance of Faucet, bound to a specific deployed contract.
func NewFaucetCaller(address common.Address, caller bind.ContractCaller) (*FaucetCaller, error) {
	contract, err := bindFaucet(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FaucetCaller{contract: contract}, nil
}

// NewFaucetTransactor creates a new write-only instance of Faucet, bound to a specific deployed contract.
func NewFaucetTransactor(address common.Address, transactor bind.ContractTransactor) (*FaucetTransactor, error) {
	contract, err := bindFaucet(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FaucetTransactor{contract: contract}, nil
}

// NewFaucetFilterer creates a new log filterer instance of Faucet, bound to a specific deployed contract.
func NewFaucetFilterer(address common.Address, filterer bind.ContractFilterer) (*FaucetFilterer, error) {
	contract, err := bindFaucet(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FaucetFilterer{contract: contract}, nil
}

// bindFaucet binds a generic wrapper to an already deployed contract.
func bindFaucet(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FaucetMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Faucet *FaucetRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Faucet.Contract.FaucetCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Faucet *FaucetRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Faucet.Contract.FaucetTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Faucet *FaucetRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Faucet.Contract.FaucetTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Faucet *FaucetCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Faucet.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Faucet *FaucetTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Faucet.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Faucet *FaucetTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Faucet.Contract.contract.Transact(opts, method, params...)
}

// FetchBalance is a free data retrieval call binding the contract method 0xed2872b1.
//
// Solidity: function fetchBalance(address token) view returns(uint256)
func (_Faucet *FaucetCaller) FetchBalance(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Faucet.contract.Call(opts, &out, "fetchBalance", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FetchBalance is a free data retrieval call binding the contract method 0xed2872b1.
//
// Solidity: function fetchBalance(address token) view returns(uint256)
func (_Faucet *FaucetSession) FetchBalance(token common.Address) (*big.Int, error) {
	return _Faucet.Contract.FetchBalance(&_Faucet.CallOpts, token)
}

// FetchBalance is a free data retrieval call binding the contract method 0xed2872b1.
//
// Solidity: function fetchBalance(address token) view returns(uint256)
func (_Faucet *FaucetCallerSession) FetchBalance(token common.Address) (*big.Int, error) {
	return _Faucet.Contract.FetchBalance(&_Faucet.CallOpts, token)
}

// LastSent is a free data retrieval call binding the contract method 0x6667b3e3.
//
// Solidity: function lastSent(address , address ) view returns(uint256)
func (_Faucet *FaucetCaller) LastSent(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Faucet.contract.Call(opts, &out, "lastSent", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastSent is a free data retrieval call binding the contract method 0x6667b3e3.
//
// Solidity: function lastSent(address , address ) view returns(uint256)
func (_Faucet *FaucetSession) LastSent(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _Faucet.Contract.LastSent(&_Faucet.CallOpts, arg0, arg1)
}

// LastSent is a free data retrieval call binding the contract method 0x6667b3e3.
//
// Solidity: function lastSent(address , address ) view returns(uint256)
func (_Faucet *FaucetCallerSession) LastSent(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _Faucet.Contract.LastSent(&_Faucet.CallOpts, arg0, arg1)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Faucet *FaucetCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Faucet.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Faucet *FaucetSession) Owner() (common.Address, error) {
	return _Faucet.Contract.Owner(&_Faucet.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Faucet *FaucetCallerSession) Owner() (common.Address, error) {
	return _Faucet.Contract.Owner(&_Faucet.CallOpts)
}

// TimeLimit is a free data retrieval call binding the contract method 0xc08d1fe5.
//
// Solidity: function timeLimit() view returns(uint256)
func (_Faucet *FaucetCaller) TimeLimit(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Faucet.contract.Call(opts, &out, "timeLimit")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TimeLimit is a free data retrieval call binding the contract method 0xc08d1fe5.
//
// Solidity: function timeLimit() view returns(uint256)
func (_Faucet *FaucetSession) TimeLimit() (*big.Int, error) {
	return _Faucet.Contract.TimeLimit(&_Faucet.CallOpts)
}

// TimeLimit is a free data retrieval call binding the contract method 0xc08d1fe5.
//
// Solidity: function timeLimit() view returns(uint256)
func (_Faucet *FaucetCallerSession) TimeLimit() (*big.Int, error) {
	return _Faucet.Contract.TimeLimit(&_Faucet.CallOpts)
}

// TokenAmount is a free data retrieval call binding the contract method 0xa96b7f05.
//
// Solidity: function tokenAmount(address ) view returns(uint256)
func (_Faucet *FaucetCaller) TokenAmount(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Faucet.contract.Call(opts, &out, "tokenAmount", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TokenAmount is a free data retrieval call binding the contract method 0xa96b7f05.
//
// Solidity: function tokenAmount(address ) view returns(uint256)
func (_Faucet *FaucetSession) TokenAmount(arg0 common.Address) (*big.Int, error) {
	return _Faucet.Contract.TokenAmount(&_Faucet.CallOpts, arg0)
}

// TokenAmount is a free data retrieval call binding the contract method 0xa96b7f05.
//
// Solidity: function tokenAmount(address ) view returns(uint256)
func (_Faucet *FaucetCallerSession) TokenAmount(arg0 common.Address) (*big.Int, error) {
	return _Faucet.Contract.TokenAmount(&_Faucet.CallOpts, arg0)
}

// DistributeToken is a paid mutator transaction binding the contract method 0x86d74037.
//
// Solidity: function distributeToken(address tokenAddress) payable returns()
func (_Faucet *FaucetTransactor) DistributeToken(opts *bind.TransactOpts, tokenAddress common.Address) (*types.Transaction, error) {
	return _Faucet.contract.Transact(opts, "distributeToken", tokenAddress)
}

// DistributeToken is a paid mutator transaction binding the contract method 0x86d74037.
//
// Solidity: function distributeToken(address tokenAddress) payable returns()
func (_Faucet *FaucetSession) DistributeToken(tokenAddress common.Address) (*types.Transaction, error) {
	return _Faucet.Contract.DistributeToken(&_Faucet.TransactOpts, tokenAddress)
}

// DistributeToken is a paid mutator transaction binding the contract method 0x86d74037.
//
// Solidity: function distributeToken(address tokenAddress) payable returns()
func (_Faucet *FaucetTransactorSession) DistributeToken(tokenAddress common.Address) (*types.Transaction, error) {
	return _Faucet.Contract.DistributeToken(&_Faucet.TransactOpts, tokenAddress)
}

// UpdateTimeLimit is a paid mutator transaction binding the contract method 0xa312ac97.
//
// Solidity: function updateTimeLimit(uint256 newTimeLimit) returns()
func (_Faucet *FaucetTransactor) UpdateTimeLimit(opts *bind.TransactOpts, newTimeLimit *big.Int) (*types.Transaction, error) {
	return _Faucet.contract.Transact(opts, "updateTimeLimit", newTimeLimit)
}

// UpdateTimeLimit is a paid mutator transaction binding the contract method 0xa312ac97.
//
// Solidity: function updateTimeLimit(uint256 newTimeLimit) returns()
func (_Faucet *FaucetSession) UpdateTimeLimit(newTimeLimit *big.Int) (*types.Transaction, error) {
	return _Faucet.Contract.UpdateTimeLimit(&_Faucet.TransactOpts, newTimeLimit)
}

// UpdateTimeLimit is a paid mutator transaction binding the contract method 0xa312ac97.
//
// Solidity: function updateTimeLimit(uint256 newTimeLimit) returns()
func (_Faucet *FaucetTransactorSession) UpdateTimeLimit(newTimeLimit *big.Int) (*types.Transaction, error) {
	return _Faucet.Contract.UpdateTimeLimit(&_Faucet.TransactOpts, newTimeLimit)
}

// WhitelistToken is a paid mutator transaction binding the contract method 0x8e4a9a9a.
//
// Solidity: function whitelistToken(address[] tokens, uint256[] amounts) returns()
func (_Faucet *FaucetTransactor) WhitelistToken(opts *bind.TransactOpts, tokens []common.Address, amounts []*big.Int) (*types.Transaction, error) {
	return _Faucet.contract.Transact(opts, "whitelistToken", tokens, amounts)
}

// WhitelistToken is a paid mutator transaction binding the contract method 0x8e4a9a9a.
//
// Solidity: function whitelistToken(address[] tokens, uint256[] amounts) returns()
func (_Faucet *FaucetSession) WhitelistToken(tokens []common.Address, amounts []*big.Int) (*types.Transaction, error) {
	return _Faucet.Contract.WhitelistToken(&_Faucet.TransactOpts, tokens, amounts)
}

// WhitelistToken is a paid mutator transaction binding the contract method 0x8e4a9a9a.
//
// Solidity: function whitelistToken(address[] tokens, uint256[] amounts) returns()
func (_Faucet *FaucetTransactorSession) WhitelistToken(tokens []common.Address, amounts []*big.Int) (*types.Transaction, error) {
	return _Faucet.Contract.WhitelistToken(&_Faucet.TransactOpts, tokens, amounts)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0x1ac3ddeb.
//
// Solidity: function withdrawFee(address token) returns()
func (_Faucet *FaucetTransactor) WithdrawFee(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _Faucet.contract.Transact(opts, "withdrawFee", token)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0x1ac3ddeb.
//
// Solidity: function withdrawFee(address token) returns()
func (_Faucet *FaucetSession) WithdrawFee(token common.Address) (*types.Transaction, error) {
	return _Faucet.Contract.WithdrawFee(&_Faucet.TransactOpts, token)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0x1ac3ddeb.
//
// Solidity: function withdrawFee(address token) returns()
func (_Faucet *FaucetTransactorSession) WithdrawFee(token common.Address) (*types.Transaction, error) {
	return _Faucet.Contract.WithdrawFee(&_Faucet.TransactOpts, token)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Faucet *FaucetTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Faucet.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Faucet *FaucetSession) Receive() (*types.Transaction, error) {
	return _Faucet.Contract.Receive(&_Faucet.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_Faucet *FaucetTransactorSession) Receive() (*types.Transaction, error) {
	return _Faucet.Contract.Receive(&_Faucet.TransactOpts)
}
