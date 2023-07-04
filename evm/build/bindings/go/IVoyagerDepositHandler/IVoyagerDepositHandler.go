// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IVoyagerDepositHandler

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

// IVoyagerDepositHandlerMetaData contains all meta data concerning the IVoyagerDepositHandler contract.
var IVoyagerDepositHandlerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"swapData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"executeData\",\"type\":\"bytes\"}],\"name\":\"depositLPToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"swapData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"executeData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"arbitraryData\",\"type\":\"bytes\"}],\"name\":\"depositLPTokenAndExecute\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"isSourceNative\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"swapData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"executeData\",\"type\":\"bytes\"}],\"name\":\"depositNonReserveToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"isSourceNative\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"swapData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"executeData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"arbitraryData\",\"type\":\"bytes\"}],\"name\":\"depositNonReserveTokenAndExecute\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"isSourceNative\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"swapData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"executeData\",\"type\":\"bytes\"}],\"name\":\"depositReserveToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"isSourceNative\",\"type\":\"bool\"},{\"internalType\":\"bytes\",\"name\":\"swapData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"executeData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"arbitraryData\",\"type\":\"bytes\"}],\"name\":\"depositReseveTokenAndExecute\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"srcTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"widgetId\",\"type\":\"uint256\"}],\"name\":\"transferNativeToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"srcTokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"srcTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"widgetId\",\"type\":\"uint256\"}],\"name\":\"transferReserveToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"routeAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"widgetId\",\"type\":\"uint256\"}],\"name\":\"transferRouteToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
}

// IVoyagerDepositHandlerABI is the input ABI used to generate the binding from.
// Deprecated: Use IVoyagerDepositHandlerMetaData.ABI instead.
var IVoyagerDepositHandlerABI = IVoyagerDepositHandlerMetaData.ABI

// IVoyagerDepositHandler is an auto generated Go binding around an Ethereum contract.
type IVoyagerDepositHandler struct {
	IVoyagerDepositHandlerCaller     // Read-only binding to the contract
	IVoyagerDepositHandlerTransactor // Write-only binding to the contract
	IVoyagerDepositHandlerFilterer   // Log filterer for contract events
}

// IVoyagerDepositHandlerCaller is an auto generated read-only Go binding around an Ethereum contract.
type IVoyagerDepositHandlerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerDepositHandlerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IVoyagerDepositHandlerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerDepositHandlerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IVoyagerDepositHandlerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerDepositHandlerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IVoyagerDepositHandlerSession struct {
	Contract     *IVoyagerDepositHandler // Generic contract binding to set the session for
	CallOpts     bind.CallOpts           // Call options to use throughout this session
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// IVoyagerDepositHandlerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IVoyagerDepositHandlerCallerSession struct {
	Contract *IVoyagerDepositHandlerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                 // Call options to use throughout this session
}

// IVoyagerDepositHandlerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IVoyagerDepositHandlerTransactorSession struct {
	Contract     *IVoyagerDepositHandlerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                 // Transaction auth options to use throughout this session
}

// IVoyagerDepositHandlerRaw is an auto generated low-level Go binding around an Ethereum contract.
type IVoyagerDepositHandlerRaw struct {
	Contract *IVoyagerDepositHandler // Generic contract binding to access the raw methods on
}

// IVoyagerDepositHandlerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IVoyagerDepositHandlerCallerRaw struct {
	Contract *IVoyagerDepositHandlerCaller // Generic read-only contract binding to access the raw methods on
}

// IVoyagerDepositHandlerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IVoyagerDepositHandlerTransactorRaw struct {
	Contract *IVoyagerDepositHandlerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIVoyagerDepositHandler creates a new instance of IVoyagerDepositHandler, bound to a specific deployed contract.
func NewIVoyagerDepositHandler(address common.Address, backend bind.ContractBackend) (*IVoyagerDepositHandler, error) {
	contract, err := bindIVoyagerDepositHandler(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IVoyagerDepositHandler{IVoyagerDepositHandlerCaller: IVoyagerDepositHandlerCaller{contract: contract}, IVoyagerDepositHandlerTransactor: IVoyagerDepositHandlerTransactor{contract: contract}, IVoyagerDepositHandlerFilterer: IVoyagerDepositHandlerFilterer{contract: contract}}, nil
}

// NewIVoyagerDepositHandlerCaller creates a new read-only instance of IVoyagerDepositHandler, bound to a specific deployed contract.
func NewIVoyagerDepositHandlerCaller(address common.Address, caller bind.ContractCaller) (*IVoyagerDepositHandlerCaller, error) {
	contract, err := bindIVoyagerDepositHandler(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IVoyagerDepositHandlerCaller{contract: contract}, nil
}

// NewIVoyagerDepositHandlerTransactor creates a new write-only instance of IVoyagerDepositHandler, bound to a specific deployed contract.
func NewIVoyagerDepositHandlerTransactor(address common.Address, transactor bind.ContractTransactor) (*IVoyagerDepositHandlerTransactor, error) {
	contract, err := bindIVoyagerDepositHandler(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IVoyagerDepositHandlerTransactor{contract: contract}, nil
}

// NewIVoyagerDepositHandlerFilterer creates a new log filterer instance of IVoyagerDepositHandler, bound to a specific deployed contract.
func NewIVoyagerDepositHandlerFilterer(address common.Address, filterer bind.ContractFilterer) (*IVoyagerDepositHandlerFilterer, error) {
	contract, err := bindIVoyagerDepositHandler(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IVoyagerDepositHandlerFilterer{contract: contract}, nil
}

// bindIVoyagerDepositHandler binds a generic wrapper to an already deployed contract.
func bindIVoyagerDepositHandler(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IVoyagerDepositHandlerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IVoyagerDepositHandler.Contract.IVoyagerDepositHandlerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.IVoyagerDepositHandlerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.IVoyagerDepositHandlerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IVoyagerDepositHandler.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.contract.Transact(opts, method, params...)
}

// DepositLPToken is a paid mutator transaction binding the contract method 0xb78802d9.
//
// Solidity: function depositLPToken(bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) DepositLPToken(opts *bind.TransactOpts, swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "depositLPToken", swapData, executeData)
}

// DepositLPToken is a paid mutator transaction binding the contract method 0xb78802d9.
//
// Solidity: function depositLPToken(bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) DepositLPToken(swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositLPToken(&_IVoyagerDepositHandler.TransactOpts, swapData, executeData)
}

// DepositLPToken is a paid mutator transaction binding the contract method 0xb78802d9.
//
// Solidity: function depositLPToken(bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) DepositLPToken(swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositLPToken(&_IVoyagerDepositHandler.TransactOpts, swapData, executeData)
}

// DepositLPTokenAndExecute is a paid mutator transaction binding the contract method 0x1c117a77.
//
// Solidity: function depositLPTokenAndExecute(bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) DepositLPTokenAndExecute(opts *bind.TransactOpts, swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "depositLPTokenAndExecute", swapData, executeData, arbitraryData)
}

// DepositLPTokenAndExecute is a paid mutator transaction binding the contract method 0x1c117a77.
//
// Solidity: function depositLPTokenAndExecute(bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) DepositLPTokenAndExecute(swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositLPTokenAndExecute(&_IVoyagerDepositHandler.TransactOpts, swapData, executeData, arbitraryData)
}

// DepositLPTokenAndExecute is a paid mutator transaction binding the contract method 0x1c117a77.
//
// Solidity: function depositLPTokenAndExecute(bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) DepositLPTokenAndExecute(swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositLPTokenAndExecute(&_IVoyagerDepositHandler.TransactOpts, swapData, executeData, arbitraryData)
}

// DepositNonReserveToken is a paid mutator transaction binding the contract method 0x0ae79779.
//
// Solidity: function depositNonReserveToken(bool isSourceNative, bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) DepositNonReserveToken(opts *bind.TransactOpts, isSourceNative bool, swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "depositNonReserveToken", isSourceNative, swapData, executeData)
}

// DepositNonReserveToken is a paid mutator transaction binding the contract method 0x0ae79779.
//
// Solidity: function depositNonReserveToken(bool isSourceNative, bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) DepositNonReserveToken(isSourceNative bool, swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositNonReserveToken(&_IVoyagerDepositHandler.TransactOpts, isSourceNative, swapData, executeData)
}

// DepositNonReserveToken is a paid mutator transaction binding the contract method 0x0ae79779.
//
// Solidity: function depositNonReserveToken(bool isSourceNative, bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) DepositNonReserveToken(isSourceNative bool, swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositNonReserveToken(&_IVoyagerDepositHandler.TransactOpts, isSourceNative, swapData, executeData)
}

// DepositNonReserveTokenAndExecute is a paid mutator transaction binding the contract method 0x2c191edd.
//
// Solidity: function depositNonReserveTokenAndExecute(bool isSourceNative, bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) DepositNonReserveTokenAndExecute(opts *bind.TransactOpts, isSourceNative bool, swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "depositNonReserveTokenAndExecute", isSourceNative, swapData, executeData, arbitraryData)
}

// DepositNonReserveTokenAndExecute is a paid mutator transaction binding the contract method 0x2c191edd.
//
// Solidity: function depositNonReserveTokenAndExecute(bool isSourceNative, bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) DepositNonReserveTokenAndExecute(isSourceNative bool, swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositNonReserveTokenAndExecute(&_IVoyagerDepositHandler.TransactOpts, isSourceNative, swapData, executeData, arbitraryData)
}

// DepositNonReserveTokenAndExecute is a paid mutator transaction binding the contract method 0x2c191edd.
//
// Solidity: function depositNonReserveTokenAndExecute(bool isSourceNative, bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) DepositNonReserveTokenAndExecute(isSourceNative bool, swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositNonReserveTokenAndExecute(&_IVoyagerDepositHandler.TransactOpts, isSourceNative, swapData, executeData, arbitraryData)
}

// DepositReserveToken is a paid mutator transaction binding the contract method 0x3a139384.
//
// Solidity: function depositReserveToken(bool isSourceNative, bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) DepositReserveToken(opts *bind.TransactOpts, isSourceNative bool, swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "depositReserveToken", isSourceNative, swapData, executeData)
}

// DepositReserveToken is a paid mutator transaction binding the contract method 0x3a139384.
//
// Solidity: function depositReserveToken(bool isSourceNative, bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) DepositReserveToken(isSourceNative bool, swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositReserveToken(&_IVoyagerDepositHandler.TransactOpts, isSourceNative, swapData, executeData)
}

// DepositReserveToken is a paid mutator transaction binding the contract method 0x3a139384.
//
// Solidity: function depositReserveToken(bool isSourceNative, bytes swapData, bytes executeData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) DepositReserveToken(isSourceNative bool, swapData []byte, executeData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositReserveToken(&_IVoyagerDepositHandler.TransactOpts, isSourceNative, swapData, executeData)
}

// DepositReseveTokenAndExecute is a paid mutator transaction binding the contract method 0x2dc2ab1d.
//
// Solidity: function depositReseveTokenAndExecute(bool isSourceNative, bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) DepositReseveTokenAndExecute(opts *bind.TransactOpts, isSourceNative bool, swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "depositReseveTokenAndExecute", isSourceNative, swapData, executeData, arbitraryData)
}

// DepositReseveTokenAndExecute is a paid mutator transaction binding the contract method 0x2dc2ab1d.
//
// Solidity: function depositReseveTokenAndExecute(bool isSourceNative, bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) DepositReseveTokenAndExecute(isSourceNative bool, swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositReseveTokenAndExecute(&_IVoyagerDepositHandler.TransactOpts, isSourceNative, swapData, executeData, arbitraryData)
}

// DepositReseveTokenAndExecute is a paid mutator transaction binding the contract method 0x2dc2ab1d.
//
// Solidity: function depositReseveTokenAndExecute(bool isSourceNative, bytes swapData, bytes executeData, bytes arbitraryData) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) DepositReseveTokenAndExecute(isSourceNative bool, swapData []byte, executeData []byte, arbitraryData []byte) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.DepositReseveTokenAndExecute(&_IVoyagerDepositHandler.TransactOpts, isSourceNative, swapData, executeData, arbitraryData)
}

// TransferNativeToken is a paid mutator transaction binding the contract method 0x2542f886.
//
// Solidity: function transferNativeToken(bytes32 destChainIdBytes, uint256 srcTokenAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) TransferNativeToken(opts *bind.TransactOpts, destChainIdBytes [32]byte, srcTokenAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "transferNativeToken", destChainIdBytes, srcTokenAmount, recipient, widgetId)
}

// TransferNativeToken is a paid mutator transaction binding the contract method 0x2542f886.
//
// Solidity: function transferNativeToken(bytes32 destChainIdBytes, uint256 srcTokenAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) TransferNativeToken(destChainIdBytes [32]byte, srcTokenAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.TransferNativeToken(&_IVoyagerDepositHandler.TransactOpts, destChainIdBytes, srcTokenAmount, recipient, widgetId)
}

// TransferNativeToken is a paid mutator transaction binding the contract method 0x2542f886.
//
// Solidity: function transferNativeToken(bytes32 destChainIdBytes, uint256 srcTokenAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) TransferNativeToken(destChainIdBytes [32]byte, srcTokenAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.TransferNativeToken(&_IVoyagerDepositHandler.TransactOpts, destChainIdBytes, srcTokenAmount, recipient, widgetId)
}

// TransferReserveToken is a paid mutator transaction binding the contract method 0x8d6d0b1a.
//
// Solidity: function transferReserveToken(bytes32 destChainIdBytes, address srcTokenAddress, uint256 srcTokenAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) TransferReserveToken(opts *bind.TransactOpts, destChainIdBytes [32]byte, srcTokenAddress common.Address, srcTokenAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "transferReserveToken", destChainIdBytes, srcTokenAddress, srcTokenAmount, recipient, widgetId)
}

// TransferReserveToken is a paid mutator transaction binding the contract method 0x8d6d0b1a.
//
// Solidity: function transferReserveToken(bytes32 destChainIdBytes, address srcTokenAddress, uint256 srcTokenAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) TransferReserveToken(destChainIdBytes [32]byte, srcTokenAddress common.Address, srcTokenAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.TransferReserveToken(&_IVoyagerDepositHandler.TransactOpts, destChainIdBytes, srcTokenAddress, srcTokenAmount, recipient, widgetId)
}

// TransferReserveToken is a paid mutator transaction binding the contract method 0x8d6d0b1a.
//
// Solidity: function transferReserveToken(bytes32 destChainIdBytes, address srcTokenAddress, uint256 srcTokenAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) TransferReserveToken(destChainIdBytes [32]byte, srcTokenAddress common.Address, srcTokenAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.TransferReserveToken(&_IVoyagerDepositHandler.TransactOpts, destChainIdBytes, srcTokenAddress, srcTokenAmount, recipient, widgetId)
}

// TransferRouteToken is a paid mutator transaction binding the contract method 0x9cd8f7d5.
//
// Solidity: function transferRouteToken(bytes32 destChainIdBytes, uint256 routeAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactor) TransferRouteToken(opts *bind.TransactOpts, destChainIdBytes [32]byte, routeAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.contract.Transact(opts, "transferRouteToken", destChainIdBytes, routeAmount, recipient, widgetId)
}

// TransferRouteToken is a paid mutator transaction binding the contract method 0x9cd8f7d5.
//
// Solidity: function transferRouteToken(bytes32 destChainIdBytes, uint256 routeAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerSession) TransferRouteToken(destChainIdBytes [32]byte, routeAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.TransferRouteToken(&_IVoyagerDepositHandler.TransactOpts, destChainIdBytes, routeAmount, recipient, widgetId)
}

// TransferRouteToken is a paid mutator transaction binding the contract method 0x9cd8f7d5.
//
// Solidity: function transferRouteToken(bytes32 destChainIdBytes, uint256 routeAmount, bytes recipient, uint256 widgetId) payable returns()
func (_IVoyagerDepositHandler *IVoyagerDepositHandlerTransactorSession) TransferRouteToken(destChainIdBytes [32]byte, routeAmount *big.Int, recipient []byte, widgetId *big.Int) (*types.Transaction, error) {
	return _IVoyagerDepositHandler.Contract.TransferRouteToken(&_IVoyagerDepositHandler.TransactOpts, destChainIdBytes, routeAmount, recipient, widgetId)
}
