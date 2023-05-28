// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IOneSplitWrap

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

// IOneSplitWrapMetaData contains all meta data concerning the IOneSplitWrap contract.
var IOneSplitWrapMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"parts\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"name\":\"getExpectedReturn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"distribution\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"parts\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"destTokenEthPriceTimesGasPrice\",\"type\":\"uint256\"}],\"name\":\"getExpectedReturnWithGas\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"estimateGasAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"distribution\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"parts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"flags\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"destTokenEthPriceTimesGasPrices\",\"type\":\"uint256[]\"}],\"name\":\"getExpectedReturnWithGasMulti\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"returnAmounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"estimateGasAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"distribution\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"dataTx\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isWrapper\",\"type\":\"bool\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"flags\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes[]\",\"name\":\"dataTx\",\"type\":\"bytes[]\"},{\"internalType\":\"bool\",\"name\":\"isWrapper\",\"type\":\"bool\"}],\"name\":\"swapMulti\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IOneSplitWrapABI is the input ABI used to generate the binding from.
// Deprecated: Use IOneSplitWrapMetaData.ABI instead.
var IOneSplitWrapABI = IOneSplitWrapMetaData.ABI

// IOneSplitWrap is an auto generated Go binding around an Ethereum contract.
type IOneSplitWrap struct {
	IOneSplitWrapCaller     // Read-only binding to the contract
	IOneSplitWrapTransactor // Write-only binding to the contract
	IOneSplitWrapFilterer   // Log filterer for contract events
}

// IOneSplitWrapCaller is an auto generated read-only Go binding around an Ethereum contract.
type IOneSplitWrapCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IOneSplitWrapTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IOneSplitWrapTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IOneSplitWrapFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IOneSplitWrapFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IOneSplitWrapSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IOneSplitWrapSession struct {
	Contract     *IOneSplitWrap    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IOneSplitWrapCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IOneSplitWrapCallerSession struct {
	Contract *IOneSplitWrapCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// IOneSplitWrapTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IOneSplitWrapTransactorSession struct {
	Contract     *IOneSplitWrapTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// IOneSplitWrapRaw is an auto generated low-level Go binding around an Ethereum contract.
type IOneSplitWrapRaw struct {
	Contract *IOneSplitWrap // Generic contract binding to access the raw methods on
}

// IOneSplitWrapCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IOneSplitWrapCallerRaw struct {
	Contract *IOneSplitWrapCaller // Generic read-only contract binding to access the raw methods on
}

// IOneSplitWrapTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IOneSplitWrapTransactorRaw struct {
	Contract *IOneSplitWrapTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIOneSplitWrap creates a new instance of IOneSplitWrap, bound to a specific deployed contract.
func NewIOneSplitWrap(address common.Address, backend bind.ContractBackend) (*IOneSplitWrap, error) {
	contract, err := bindIOneSplitWrap(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IOneSplitWrap{IOneSplitWrapCaller: IOneSplitWrapCaller{contract: contract}, IOneSplitWrapTransactor: IOneSplitWrapTransactor{contract: contract}, IOneSplitWrapFilterer: IOneSplitWrapFilterer{contract: contract}}, nil
}

// NewIOneSplitWrapCaller creates a new read-only instance of IOneSplitWrap, bound to a specific deployed contract.
func NewIOneSplitWrapCaller(address common.Address, caller bind.ContractCaller) (*IOneSplitWrapCaller, error) {
	contract, err := bindIOneSplitWrap(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IOneSplitWrapCaller{contract: contract}, nil
}

// NewIOneSplitWrapTransactor creates a new write-only instance of IOneSplitWrap, bound to a specific deployed contract.
func NewIOneSplitWrapTransactor(address common.Address, transactor bind.ContractTransactor) (*IOneSplitWrapTransactor, error) {
	contract, err := bindIOneSplitWrap(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IOneSplitWrapTransactor{contract: contract}, nil
}

// NewIOneSplitWrapFilterer creates a new log filterer instance of IOneSplitWrap, bound to a specific deployed contract.
func NewIOneSplitWrapFilterer(address common.Address, filterer bind.ContractFilterer) (*IOneSplitWrapFilterer, error) {
	contract, err := bindIOneSplitWrap(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IOneSplitWrapFilterer{contract: contract}, nil
}

// bindIOneSplitWrap binds a generic wrapper to an already deployed contract.
func bindIOneSplitWrap(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IOneSplitWrapMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IOneSplitWrap *IOneSplitWrapRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IOneSplitWrap.Contract.IOneSplitWrapCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IOneSplitWrap *IOneSplitWrapRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.IOneSplitWrapTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IOneSplitWrap *IOneSplitWrapRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.IOneSplitWrapTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IOneSplitWrap *IOneSplitWrapCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IOneSplitWrap.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IOneSplitWrap *IOneSplitWrapTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IOneSplitWrap *IOneSplitWrapTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.contract.Transact(opts, method, params...)
}

// GetExpectedReturn is a free data retrieval call binding the contract method 0x085e2c5b.
//
// Solidity: function getExpectedReturn(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags) view returns(uint256 returnAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapCaller) GetExpectedReturn(opts *bind.CallOpts, fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int) (struct {
	ReturnAmount *big.Int
	Distribution []*big.Int
}, error) {
	var out []interface{}
	err := _IOneSplitWrap.contract.Call(opts, &out, "getExpectedReturn", fromToken, destToken, amount, parts, flags)

	outstruct := new(struct {
		ReturnAmount *big.Int
		Distribution []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReturnAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Distribution = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetExpectedReturn is a free data retrieval call binding the contract method 0x085e2c5b.
//
// Solidity: function getExpectedReturn(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags) view returns(uint256 returnAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapSession) GetExpectedReturn(fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int) (struct {
	ReturnAmount *big.Int
	Distribution []*big.Int
}, error) {
	return _IOneSplitWrap.Contract.GetExpectedReturn(&_IOneSplitWrap.CallOpts, fromToken, destToken, amount, parts, flags)
}

// GetExpectedReturn is a free data retrieval call binding the contract method 0x085e2c5b.
//
// Solidity: function getExpectedReturn(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags) view returns(uint256 returnAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapCallerSession) GetExpectedReturn(fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int) (struct {
	ReturnAmount *big.Int
	Distribution []*big.Int
}, error) {
	return _IOneSplitWrap.Contract.GetExpectedReturn(&_IOneSplitWrap.CallOpts, fromToken, destToken, amount, parts, flags)
}

// GetExpectedReturnWithGas is a free data retrieval call binding the contract method 0x8373f265.
//
// Solidity: function getExpectedReturnWithGas(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags, uint256 destTokenEthPriceTimesGasPrice) view returns(uint256 returnAmount, uint256 estimateGasAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapCaller) GetExpectedReturnWithGas(opts *bind.CallOpts, fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int, destTokenEthPriceTimesGasPrice *big.Int) (struct {
	ReturnAmount      *big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	var out []interface{}
	err := _IOneSplitWrap.contract.Call(opts, &out, "getExpectedReturnWithGas", fromToken, destToken, amount, parts, flags, destTokenEthPriceTimesGasPrice)

	outstruct := new(struct {
		ReturnAmount      *big.Int
		EstimateGasAmount *big.Int
		Distribution      []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReturnAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.EstimateGasAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Distribution = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetExpectedReturnWithGas is a free data retrieval call binding the contract method 0x8373f265.
//
// Solidity: function getExpectedReturnWithGas(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags, uint256 destTokenEthPriceTimesGasPrice) view returns(uint256 returnAmount, uint256 estimateGasAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapSession) GetExpectedReturnWithGas(fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int, destTokenEthPriceTimesGasPrice *big.Int) (struct {
	ReturnAmount      *big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	return _IOneSplitWrap.Contract.GetExpectedReturnWithGas(&_IOneSplitWrap.CallOpts, fromToken, destToken, amount, parts, flags, destTokenEthPriceTimesGasPrice)
}

// GetExpectedReturnWithGas is a free data retrieval call binding the contract method 0x8373f265.
//
// Solidity: function getExpectedReturnWithGas(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags, uint256 destTokenEthPriceTimesGasPrice) view returns(uint256 returnAmount, uint256 estimateGasAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapCallerSession) GetExpectedReturnWithGas(fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int, destTokenEthPriceTimesGasPrice *big.Int) (struct {
	ReturnAmount      *big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	return _IOneSplitWrap.Contract.GetExpectedReturnWithGas(&_IOneSplitWrap.CallOpts, fromToken, destToken, amount, parts, flags, destTokenEthPriceTimesGasPrice)
}

// GetExpectedReturnWithGasMulti is a free data retrieval call binding the contract method 0x7b33701a.
//
// Solidity: function getExpectedReturnWithGasMulti(address[] tokens, uint256 amount, uint256[] parts, uint256[] flags, uint256[] destTokenEthPriceTimesGasPrices) view returns(uint256[] returnAmounts, uint256 estimateGasAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapCaller) GetExpectedReturnWithGasMulti(opts *bind.CallOpts, tokens []common.Address, amount *big.Int, parts []*big.Int, flags []*big.Int, destTokenEthPriceTimesGasPrices []*big.Int) (struct {
	ReturnAmounts     []*big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	var out []interface{}
	err := _IOneSplitWrap.contract.Call(opts, &out, "getExpectedReturnWithGasMulti", tokens, amount, parts, flags, destTokenEthPriceTimesGasPrices)

	outstruct := new(struct {
		ReturnAmounts     []*big.Int
		EstimateGasAmount *big.Int
		Distribution      []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReturnAmounts = *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	outstruct.EstimateGasAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Distribution = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetExpectedReturnWithGasMulti is a free data retrieval call binding the contract method 0x7b33701a.
//
// Solidity: function getExpectedReturnWithGasMulti(address[] tokens, uint256 amount, uint256[] parts, uint256[] flags, uint256[] destTokenEthPriceTimesGasPrices) view returns(uint256[] returnAmounts, uint256 estimateGasAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapSession) GetExpectedReturnWithGasMulti(tokens []common.Address, amount *big.Int, parts []*big.Int, flags []*big.Int, destTokenEthPriceTimesGasPrices []*big.Int) (struct {
	ReturnAmounts     []*big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	return _IOneSplitWrap.Contract.GetExpectedReturnWithGasMulti(&_IOneSplitWrap.CallOpts, tokens, amount, parts, flags, destTokenEthPriceTimesGasPrices)
}

// GetExpectedReturnWithGasMulti is a free data retrieval call binding the contract method 0x7b33701a.
//
// Solidity: function getExpectedReturnWithGasMulti(address[] tokens, uint256 amount, uint256[] parts, uint256[] flags, uint256[] destTokenEthPriceTimesGasPrices) view returns(uint256[] returnAmounts, uint256 estimateGasAmount, uint256[] distribution)
func (_IOneSplitWrap *IOneSplitWrapCallerSession) GetExpectedReturnWithGasMulti(tokens []common.Address, amount *big.Int, parts []*big.Int, flags []*big.Int, destTokenEthPriceTimesGasPrices []*big.Int) (struct {
	ReturnAmounts     []*big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	return _IOneSplitWrap.Contract.GetExpectedReturnWithGasMulti(&_IOneSplitWrap.CallOpts, tokens, amount, parts, flags, destTokenEthPriceTimesGasPrices)
}

// Swap is a paid mutator transaction binding the contract method 0x67c52efe.
//
// Solidity: function swap(address fromToken, address destToken, uint256 amount, uint256 minReturn, uint256 flags, bytes dataTx, bool isWrapper) payable returns(uint256 returnAmount)
func (_IOneSplitWrap *IOneSplitWrapTransactor) Swap(opts *bind.TransactOpts, fromToken common.Address, destToken common.Address, amount *big.Int, minReturn *big.Int, flags *big.Int, dataTx []byte, isWrapper bool) (*types.Transaction, error) {
	return _IOneSplitWrap.contract.Transact(opts, "swap", fromToken, destToken, amount, minReturn, flags, dataTx, isWrapper)
}

// Swap is a paid mutator transaction binding the contract method 0x67c52efe.
//
// Solidity: function swap(address fromToken, address destToken, uint256 amount, uint256 minReturn, uint256 flags, bytes dataTx, bool isWrapper) payable returns(uint256 returnAmount)
func (_IOneSplitWrap *IOneSplitWrapSession) Swap(fromToken common.Address, destToken common.Address, amount *big.Int, minReturn *big.Int, flags *big.Int, dataTx []byte, isWrapper bool) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.Swap(&_IOneSplitWrap.TransactOpts, fromToken, destToken, amount, minReturn, flags, dataTx, isWrapper)
}

// Swap is a paid mutator transaction binding the contract method 0x67c52efe.
//
// Solidity: function swap(address fromToken, address destToken, uint256 amount, uint256 minReturn, uint256 flags, bytes dataTx, bool isWrapper) payable returns(uint256 returnAmount)
func (_IOneSplitWrap *IOneSplitWrapTransactorSession) Swap(fromToken common.Address, destToken common.Address, amount *big.Int, minReturn *big.Int, flags *big.Int, dataTx []byte, isWrapper bool) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.Swap(&_IOneSplitWrap.TransactOpts, fromToken, destToken, amount, minReturn, flags, dataTx, isWrapper)
}

// SwapMulti is a paid mutator transaction binding the contract method 0xd835b069.
//
// Solidity: function swapMulti(address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx, bool isWrapper) payable returns(uint256 returnAmount)
func (_IOneSplitWrap *IOneSplitWrapTransactor) SwapMulti(opts *bind.TransactOpts, tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte, isWrapper bool) (*types.Transaction, error) {
	return _IOneSplitWrap.contract.Transact(opts, "swapMulti", tokens, amount, minReturn, flags, dataTx, isWrapper)
}

// SwapMulti is a paid mutator transaction binding the contract method 0xd835b069.
//
// Solidity: function swapMulti(address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx, bool isWrapper) payable returns(uint256 returnAmount)
func (_IOneSplitWrap *IOneSplitWrapSession) SwapMulti(tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte, isWrapper bool) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.SwapMulti(&_IOneSplitWrap.TransactOpts, tokens, amount, minReturn, flags, dataTx, isWrapper)
}

// SwapMulti is a paid mutator transaction binding the contract method 0xd835b069.
//
// Solidity: function swapMulti(address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx, bool isWrapper) payable returns(uint256 returnAmount)
func (_IOneSplitWrap *IOneSplitWrapTransactorSession) SwapMulti(tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte, isWrapper bool) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.SwapMulti(&_IOneSplitWrap.TransactOpts, tokens, amount, minReturn, flags, dataTx, isWrapper)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd9caed12.
//
// Solidity: function withdraw(address tokenAddress, address recipient, uint256 amount) returns(bool)
func (_IOneSplitWrap *IOneSplitWrapTransactor) Withdraw(opts *bind.TransactOpts, tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IOneSplitWrap.contract.Transact(opts, "withdraw", tokenAddress, recipient, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd9caed12.
//
// Solidity: function withdraw(address tokenAddress, address recipient, uint256 amount) returns(bool)
func (_IOneSplitWrap *IOneSplitWrapSession) Withdraw(tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.Withdraw(&_IOneSplitWrap.TransactOpts, tokenAddress, recipient, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0xd9caed12.
//
// Solidity: function withdraw(address tokenAddress, address recipient, uint256 amount) returns(bool)
func (_IOneSplitWrap *IOneSplitWrapTransactorSession) Withdraw(tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IOneSplitWrap.Contract.Withdraw(&_IOneSplitWrap.TransactOpts, tokenAddress, recipient, amount)
}
