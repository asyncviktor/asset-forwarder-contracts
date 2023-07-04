// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IUsdcMinter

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

// IUsdcMinterMetaData contains all meta data concerning the IUsdcMinter contract.
var IUsdcMinterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"attestation\",\"type\":\"bytes\"}],\"name\":\"mintUsdcToReserveHandler\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IUsdcMinterABI is the input ABI used to generate the binding from.
// Deprecated: Use IUsdcMinterMetaData.ABI instead.
var IUsdcMinterABI = IUsdcMinterMetaData.ABI

// IUsdcMinter is an auto generated Go binding around an Ethereum contract.
type IUsdcMinter struct {
	IUsdcMinterCaller     // Read-only binding to the contract
	IUsdcMinterTransactor // Write-only binding to the contract
	IUsdcMinterFilterer   // Log filterer for contract events
}

// IUsdcMinterCaller is an auto generated read-only Go binding around an Ethereum contract.
type IUsdcMinterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IUsdcMinterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IUsdcMinterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IUsdcMinterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IUsdcMinterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IUsdcMinterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IUsdcMinterSession struct {
	Contract     *IUsdcMinter      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IUsdcMinterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IUsdcMinterCallerSession struct {
	Contract *IUsdcMinterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// IUsdcMinterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IUsdcMinterTransactorSession struct {
	Contract     *IUsdcMinterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// IUsdcMinterRaw is an auto generated low-level Go binding around an Ethereum contract.
type IUsdcMinterRaw struct {
	Contract *IUsdcMinter // Generic contract binding to access the raw methods on
}

// IUsdcMinterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IUsdcMinterCallerRaw struct {
	Contract *IUsdcMinterCaller // Generic read-only contract binding to access the raw methods on
}

// IUsdcMinterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IUsdcMinterTransactorRaw struct {
	Contract *IUsdcMinterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIUsdcMinter creates a new instance of IUsdcMinter, bound to a specific deployed contract.
func NewIUsdcMinter(address common.Address, backend bind.ContractBackend) (*IUsdcMinter, error) {
	contract, err := bindIUsdcMinter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IUsdcMinter{IUsdcMinterCaller: IUsdcMinterCaller{contract: contract}, IUsdcMinterTransactor: IUsdcMinterTransactor{contract: contract}, IUsdcMinterFilterer: IUsdcMinterFilterer{contract: contract}}, nil
}

// NewIUsdcMinterCaller creates a new read-only instance of IUsdcMinter, bound to a specific deployed contract.
func NewIUsdcMinterCaller(address common.Address, caller bind.ContractCaller) (*IUsdcMinterCaller, error) {
	contract, err := bindIUsdcMinter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IUsdcMinterCaller{contract: contract}, nil
}

// NewIUsdcMinterTransactor creates a new write-only instance of IUsdcMinter, bound to a specific deployed contract.
func NewIUsdcMinterTransactor(address common.Address, transactor bind.ContractTransactor) (*IUsdcMinterTransactor, error) {
	contract, err := bindIUsdcMinter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IUsdcMinterTransactor{contract: contract}, nil
}

// NewIUsdcMinterFilterer creates a new log filterer instance of IUsdcMinter, bound to a specific deployed contract.
func NewIUsdcMinterFilterer(address common.Address, filterer bind.ContractFilterer) (*IUsdcMinterFilterer, error) {
	contract, err := bindIUsdcMinter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IUsdcMinterFilterer{contract: contract}, nil
}

// bindIUsdcMinter binds a generic wrapper to an already deployed contract.
func bindIUsdcMinter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IUsdcMinterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IUsdcMinter *IUsdcMinterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IUsdcMinter.Contract.IUsdcMinterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IUsdcMinter *IUsdcMinterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IUsdcMinter.Contract.IUsdcMinterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IUsdcMinter *IUsdcMinterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IUsdcMinter.Contract.IUsdcMinterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IUsdcMinter *IUsdcMinterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IUsdcMinter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IUsdcMinter *IUsdcMinterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IUsdcMinter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IUsdcMinter *IUsdcMinterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IUsdcMinter.Contract.contract.Transact(opts, method, params...)
}

// MintUsdcToReserveHandler is a paid mutator transaction binding the contract method 0x49f918d9.
//
// Solidity: function mintUsdcToReserveHandler(bytes message, bytes attestation) returns()
func (_IUsdcMinter *IUsdcMinterTransactor) MintUsdcToReserveHandler(opts *bind.TransactOpts, message []byte, attestation []byte) (*types.Transaction, error) {
	return _IUsdcMinter.contract.Transact(opts, "mintUsdcToReserveHandler", message, attestation)
}

// MintUsdcToReserveHandler is a paid mutator transaction binding the contract method 0x49f918d9.
//
// Solidity: function mintUsdcToReserveHandler(bytes message, bytes attestation) returns()
func (_IUsdcMinter *IUsdcMinterSession) MintUsdcToReserveHandler(message []byte, attestation []byte) (*types.Transaction, error) {
	return _IUsdcMinter.Contract.MintUsdcToReserveHandler(&_IUsdcMinter.TransactOpts, message, attestation)
}

// MintUsdcToReserveHandler is a paid mutator transaction binding the contract method 0x49f918d9.
//
// Solidity: function mintUsdcToReserveHandler(bytes message, bytes attestation) returns()
func (_IUsdcMinter *IUsdcMinterTransactorSession) MintUsdcToReserveHandler(message []byte, attestation []byte) (*types.Transaction, error) {
	return _IUsdcMinter.Contract.MintUsdcToReserveHandler(&_IUsdcMinter.TransactOpts, message, attestation)
}
