// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package ILiquidityPool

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

// ILiquidityPoolMetaData contains all meta data concerning the ILiquidityPool contract.
var ILiquidityPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"stake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeNative\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isNative\",\"type\":\"bool\"}],\"name\":\"unstake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ILiquidityPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use ILiquidityPoolMetaData.ABI instead.
var ILiquidityPoolABI = ILiquidityPoolMetaData.ABI

// ILiquidityPool is an auto generated Go binding around an Ethereum contract.
type ILiquidityPool struct {
	ILiquidityPoolCaller     // Read-only binding to the contract
	ILiquidityPoolTransactor // Write-only binding to the contract
	ILiquidityPoolFilterer   // Log filterer for contract events
}

// ILiquidityPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type ILiquidityPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ILiquidityPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ILiquidityPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ILiquidityPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ILiquidityPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ILiquidityPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ILiquidityPoolSession struct {
	Contract     *ILiquidityPool   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ILiquidityPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ILiquidityPoolCallerSession struct {
	Contract *ILiquidityPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// ILiquidityPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ILiquidityPoolTransactorSession struct {
	Contract     *ILiquidityPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// ILiquidityPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type ILiquidityPoolRaw struct {
	Contract *ILiquidityPool // Generic contract binding to access the raw methods on
}

// ILiquidityPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ILiquidityPoolCallerRaw struct {
	Contract *ILiquidityPoolCaller // Generic read-only contract binding to access the raw methods on
}

// ILiquidityPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ILiquidityPoolTransactorRaw struct {
	Contract *ILiquidityPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewILiquidityPool creates a new instance of ILiquidityPool, bound to a specific deployed contract.
func NewILiquidityPool(address common.Address, backend bind.ContractBackend) (*ILiquidityPool, error) {
	contract, err := bindILiquidityPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ILiquidityPool{ILiquidityPoolCaller: ILiquidityPoolCaller{contract: contract}, ILiquidityPoolTransactor: ILiquidityPoolTransactor{contract: contract}, ILiquidityPoolFilterer: ILiquidityPoolFilterer{contract: contract}}, nil
}

// NewILiquidityPoolCaller creates a new read-only instance of ILiquidityPool, bound to a specific deployed contract.
func NewILiquidityPoolCaller(address common.Address, caller bind.ContractCaller) (*ILiquidityPoolCaller, error) {
	contract, err := bindILiquidityPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ILiquidityPoolCaller{contract: contract}, nil
}

// NewILiquidityPoolTransactor creates a new write-only instance of ILiquidityPool, bound to a specific deployed contract.
func NewILiquidityPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*ILiquidityPoolTransactor, error) {
	contract, err := bindILiquidityPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ILiquidityPoolTransactor{contract: contract}, nil
}

// NewILiquidityPoolFilterer creates a new log filterer instance of ILiquidityPool, bound to a specific deployed contract.
func NewILiquidityPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*ILiquidityPoolFilterer, error) {
	contract, err := bindILiquidityPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ILiquidityPoolFilterer{contract: contract}, nil
}

// bindILiquidityPool binds a generic wrapper to an already deployed contract.
func bindILiquidityPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ILiquidityPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ILiquidityPool *ILiquidityPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ILiquidityPool.Contract.ILiquidityPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ILiquidityPool *ILiquidityPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ILiquidityPool.Contract.ILiquidityPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ILiquidityPool *ILiquidityPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ILiquidityPool.Contract.ILiquidityPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ILiquidityPool *ILiquidityPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ILiquidityPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ILiquidityPool *ILiquidityPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ILiquidityPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ILiquidityPool *ILiquidityPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ILiquidityPool.Contract.contract.Transact(opts, method, params...)
}

// Stake is a paid mutator transaction binding the contract method 0xadc9772e.
//
// Solidity: function stake(address tokenAddress, uint256 amount) returns()
func (_ILiquidityPool *ILiquidityPoolTransactor) Stake(opts *bind.TransactOpts, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ILiquidityPool.contract.Transact(opts, "stake", tokenAddress, amount)
}

// Stake is a paid mutator transaction binding the contract method 0xadc9772e.
//
// Solidity: function stake(address tokenAddress, uint256 amount) returns()
func (_ILiquidityPool *ILiquidityPoolSession) Stake(tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ILiquidityPool.Contract.Stake(&_ILiquidityPool.TransactOpts, tokenAddress, amount)
}

// Stake is a paid mutator transaction binding the contract method 0xadc9772e.
//
// Solidity: function stake(address tokenAddress, uint256 amount) returns()
func (_ILiquidityPool *ILiquidityPoolTransactorSession) Stake(tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ILiquidityPool.Contract.Stake(&_ILiquidityPool.TransactOpts, tokenAddress, amount)
}

// StakeNative is a paid mutator transaction binding the contract method 0x590fcdda.
//
// Solidity: function stakeNative() payable returns()
func (_ILiquidityPool *ILiquidityPoolTransactor) StakeNative(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ILiquidityPool.contract.Transact(opts, "stakeNative")
}

// StakeNative is a paid mutator transaction binding the contract method 0x590fcdda.
//
// Solidity: function stakeNative() payable returns()
func (_ILiquidityPool *ILiquidityPoolSession) StakeNative() (*types.Transaction, error) {
	return _ILiquidityPool.Contract.StakeNative(&_ILiquidityPool.TransactOpts)
}

// StakeNative is a paid mutator transaction binding the contract method 0x590fcdda.
//
// Solidity: function stakeNative() payable returns()
func (_ILiquidityPool *ILiquidityPoolTransactorSession) StakeNative() (*types.Transaction, error) {
	return _ILiquidityPool.Contract.StakeNative(&_ILiquidityPool.TransactOpts)
}

// Unstake is a paid mutator transaction binding the contract method 0x21d0af34.
//
// Solidity: function unstake(address tokenAddress, uint256 amount, bool isNative) returns()
func (_ILiquidityPool *ILiquidityPoolTransactor) Unstake(opts *bind.TransactOpts, tokenAddress common.Address, amount *big.Int, isNative bool) (*types.Transaction, error) {
	return _ILiquidityPool.contract.Transact(opts, "unstake", tokenAddress, amount, isNative)
}

// Unstake is a paid mutator transaction binding the contract method 0x21d0af34.
//
// Solidity: function unstake(address tokenAddress, uint256 amount, bool isNative) returns()
func (_ILiquidityPool *ILiquidityPoolSession) Unstake(tokenAddress common.Address, amount *big.Int, isNative bool) (*types.Transaction, error) {
	return _ILiquidityPool.Contract.Unstake(&_ILiquidityPool.TransactOpts, tokenAddress, amount, isNative)
}

// Unstake is a paid mutator transaction binding the contract method 0x21d0af34.
//
// Solidity: function unstake(address tokenAddress, uint256 amount, bool isNative) returns()
func (_ILiquidityPool *ILiquidityPoolTransactorSession) Unstake(tokenAddress common.Address, amount *big.Int, isNative bool) (*types.Transaction, error) {
	return _ILiquidityPool.Contract.Unstake(&_ILiquidityPool.TransactOpts, tokenAddress, amount, isNative)
}
