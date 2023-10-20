// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IInstructionHandler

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

// IInstructionHandlerMetaData contains all meta data concerning the IInstructionHandler contract.
var IInstructionHandlerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"instruction\",\"type\":\"bytes\"}],\"name\":\"handleInstruction\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IInstructionHandlerABI is the input ABI used to generate the binding from.
// Deprecated: Use IInstructionHandlerMetaData.ABI instead.
var IInstructionHandlerABI = IInstructionHandlerMetaData.ABI

// IInstructionHandler is an auto generated Go binding around an Ethereum contract.
type IInstructionHandler struct {
	IInstructionHandlerCaller     // Read-only binding to the contract
	IInstructionHandlerTransactor // Write-only binding to the contract
	IInstructionHandlerFilterer   // Log filterer for contract events
}

// IInstructionHandlerCaller is an auto generated read-only Go binding around an Ethereum contract.
type IInstructionHandlerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IInstructionHandlerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IInstructionHandlerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IInstructionHandlerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IInstructionHandlerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IInstructionHandlerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IInstructionHandlerSession struct {
	Contract     *IInstructionHandler // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// IInstructionHandlerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IInstructionHandlerCallerSession struct {
	Contract *IInstructionHandlerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// IInstructionHandlerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IInstructionHandlerTransactorSession struct {
	Contract     *IInstructionHandlerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// IInstructionHandlerRaw is an auto generated low-level Go binding around an Ethereum contract.
type IInstructionHandlerRaw struct {
	Contract *IInstructionHandler // Generic contract binding to access the raw methods on
}

// IInstructionHandlerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IInstructionHandlerCallerRaw struct {
	Contract *IInstructionHandlerCaller // Generic read-only contract binding to access the raw methods on
}

// IInstructionHandlerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IInstructionHandlerTransactorRaw struct {
	Contract *IInstructionHandlerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIInstructionHandler creates a new instance of IInstructionHandler, bound to a specific deployed contract.
func NewIInstructionHandler(address common.Address, backend bind.ContractBackend) (*IInstructionHandler, error) {
	contract, err := bindIInstructionHandler(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IInstructionHandler{IInstructionHandlerCaller: IInstructionHandlerCaller{contract: contract}, IInstructionHandlerTransactor: IInstructionHandlerTransactor{contract: contract}, IInstructionHandlerFilterer: IInstructionHandlerFilterer{contract: contract}}, nil
}

// NewIInstructionHandlerCaller creates a new read-only instance of IInstructionHandler, bound to a specific deployed contract.
func NewIInstructionHandlerCaller(address common.Address, caller bind.ContractCaller) (*IInstructionHandlerCaller, error) {
	contract, err := bindIInstructionHandler(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IInstructionHandlerCaller{contract: contract}, nil
}

// NewIInstructionHandlerTransactor creates a new write-only instance of IInstructionHandler, bound to a specific deployed contract.
func NewIInstructionHandlerTransactor(address common.Address, transactor bind.ContractTransactor) (*IInstructionHandlerTransactor, error) {
	contract, err := bindIInstructionHandler(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IInstructionHandlerTransactor{contract: contract}, nil
}

// NewIInstructionHandlerFilterer creates a new log filterer instance of IInstructionHandler, bound to a specific deployed contract.
func NewIInstructionHandlerFilterer(address common.Address, filterer bind.ContractFilterer) (*IInstructionHandlerFilterer, error) {
	contract, err := bindIInstructionHandler(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IInstructionHandlerFilterer{contract: contract}, nil
}

// bindIInstructionHandler binds a generic wrapper to an already deployed contract.
func bindIInstructionHandler(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IInstructionHandlerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IInstructionHandler *IInstructionHandlerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IInstructionHandler.Contract.IInstructionHandlerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IInstructionHandler *IInstructionHandlerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IInstructionHandler.Contract.IInstructionHandlerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IInstructionHandler *IInstructionHandlerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IInstructionHandler.Contract.IInstructionHandlerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IInstructionHandler *IInstructionHandlerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IInstructionHandler.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IInstructionHandler *IInstructionHandlerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IInstructionHandler.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IInstructionHandler *IInstructionHandlerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IInstructionHandler.Contract.contract.Transact(opts, method, params...)
}

// HandleInstruction is a paid mutator transaction binding the contract method 0xd8fa8b65.
//
// Solidity: function handleInstruction(address token, uint256 amount, bytes instruction) returns()
func (_IInstructionHandler *IInstructionHandlerTransactor) HandleInstruction(opts *bind.TransactOpts, token common.Address, amount *big.Int, instruction []byte) (*types.Transaction, error) {
	return _IInstructionHandler.contract.Transact(opts, "handleInstruction", token, amount, instruction)
}

// HandleInstruction is a paid mutator transaction binding the contract method 0xd8fa8b65.
//
// Solidity: function handleInstruction(address token, uint256 amount, bytes instruction) returns()
func (_IInstructionHandler *IInstructionHandlerSession) HandleInstruction(token common.Address, amount *big.Int, instruction []byte) (*types.Transaction, error) {
	return _IInstructionHandler.Contract.HandleInstruction(&_IInstructionHandler.TransactOpts, token, amount, instruction)
}

// HandleInstruction is a paid mutator transaction binding the contract method 0xd8fa8b65.
//
// Solidity: function handleInstruction(address token, uint256 amount, bytes instruction) returns()
func (_IInstructionHandler *IInstructionHandlerTransactorSession) HandleInstruction(token common.Address, amount *big.Int, instruction []byte) (*types.Transaction, error) {
	return _IInstructionHandler.Contract.HandleInstruction(&_IInstructionHandler.TransactOpts, token, amount, instruction)
}
