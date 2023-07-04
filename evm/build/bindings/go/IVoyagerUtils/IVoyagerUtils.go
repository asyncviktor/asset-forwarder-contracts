// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IVoyagerUtils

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

// IVoyagerUtilsMetaData contains all meta data concerning the IVoyagerUtils contract.
var IVoyagerUtilsMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"}],\"name\":\"isBurnable\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"contractAddress\",\"type\":\"address\"}],\"name\":\"isContractWhitelisted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"contractAddress\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"setBurnable\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"contractAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"lpAddress\",\"type\":\"address\"}],\"name\":\"setLiquidityPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"oldOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"lpAddress\",\"type\":\"address\"}],\"name\":\"setLiquidityPoolOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reserveAddress\",\"type\":\"address\"}],\"name\":\"setReserve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"contractAddress\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isResource\",\"type\":\"bool\"}],\"name\":\"setResource\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IVoyagerUtilsABI is the input ABI used to generate the binding from.
// Deprecated: Use IVoyagerUtilsMetaData.ABI instead.
var IVoyagerUtilsABI = IVoyagerUtilsMetaData.ABI

// IVoyagerUtils is an auto generated Go binding around an Ethereum contract.
type IVoyagerUtils struct {
	IVoyagerUtilsCaller     // Read-only binding to the contract
	IVoyagerUtilsTransactor // Write-only binding to the contract
	IVoyagerUtilsFilterer   // Log filterer for contract events
}

// IVoyagerUtilsCaller is an auto generated read-only Go binding around an Ethereum contract.
type IVoyagerUtilsCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerUtilsTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IVoyagerUtilsTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerUtilsFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IVoyagerUtilsFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerUtilsSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IVoyagerUtilsSession struct {
	Contract     *IVoyagerUtils    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IVoyagerUtilsCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IVoyagerUtilsCallerSession struct {
	Contract *IVoyagerUtilsCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// IVoyagerUtilsTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IVoyagerUtilsTransactorSession struct {
	Contract     *IVoyagerUtilsTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// IVoyagerUtilsRaw is an auto generated low-level Go binding around an Ethereum contract.
type IVoyagerUtilsRaw struct {
	Contract *IVoyagerUtils // Generic contract binding to access the raw methods on
}

// IVoyagerUtilsCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IVoyagerUtilsCallerRaw struct {
	Contract *IVoyagerUtilsCaller // Generic read-only contract binding to access the raw methods on
}

// IVoyagerUtilsTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IVoyagerUtilsTransactorRaw struct {
	Contract *IVoyagerUtilsTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIVoyagerUtils creates a new instance of IVoyagerUtils, bound to a specific deployed contract.
func NewIVoyagerUtils(address common.Address, backend bind.ContractBackend) (*IVoyagerUtils, error) {
	contract, err := bindIVoyagerUtils(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IVoyagerUtils{IVoyagerUtilsCaller: IVoyagerUtilsCaller{contract: contract}, IVoyagerUtilsTransactor: IVoyagerUtilsTransactor{contract: contract}, IVoyagerUtilsFilterer: IVoyagerUtilsFilterer{contract: contract}}, nil
}

// NewIVoyagerUtilsCaller creates a new read-only instance of IVoyagerUtils, bound to a specific deployed contract.
func NewIVoyagerUtilsCaller(address common.Address, caller bind.ContractCaller) (*IVoyagerUtilsCaller, error) {
	contract, err := bindIVoyagerUtils(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IVoyagerUtilsCaller{contract: contract}, nil
}

// NewIVoyagerUtilsTransactor creates a new write-only instance of IVoyagerUtils, bound to a specific deployed contract.
func NewIVoyagerUtilsTransactor(address common.Address, transactor bind.ContractTransactor) (*IVoyagerUtilsTransactor, error) {
	contract, err := bindIVoyagerUtils(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IVoyagerUtilsTransactor{contract: contract}, nil
}

// NewIVoyagerUtilsFilterer creates a new log filterer instance of IVoyagerUtils, bound to a specific deployed contract.
func NewIVoyagerUtilsFilterer(address common.Address, filterer bind.ContractFilterer) (*IVoyagerUtilsFilterer, error) {
	contract, err := bindIVoyagerUtils(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IVoyagerUtilsFilterer{contract: contract}, nil
}

// bindIVoyagerUtils binds a generic wrapper to an already deployed contract.
func bindIVoyagerUtils(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IVoyagerUtilsMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IVoyagerUtils *IVoyagerUtilsRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IVoyagerUtils.Contract.IVoyagerUtilsCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IVoyagerUtils *IVoyagerUtilsRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.IVoyagerUtilsTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IVoyagerUtils *IVoyagerUtilsRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.IVoyagerUtilsTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IVoyagerUtils *IVoyagerUtilsCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IVoyagerUtils.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IVoyagerUtils *IVoyagerUtilsTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IVoyagerUtils *IVoyagerUtilsTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.contract.Transact(opts, method, params...)
}

// IsBurnable is a free data retrieval call binding the contract method 0x3d421ea2.
//
// Solidity: function isBurnable(address tokenAddress) view returns(bool)
func (_IVoyagerUtils *IVoyagerUtilsCaller) IsBurnable(opts *bind.CallOpts, tokenAddress common.Address) (bool, error) {
	var out []interface{}
	err := _IVoyagerUtils.contract.Call(opts, &out, "isBurnable", tokenAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsBurnable is a free data retrieval call binding the contract method 0x3d421ea2.
//
// Solidity: function isBurnable(address tokenAddress) view returns(bool)
func (_IVoyagerUtils *IVoyagerUtilsSession) IsBurnable(tokenAddress common.Address) (bool, error) {
	return _IVoyagerUtils.Contract.IsBurnable(&_IVoyagerUtils.CallOpts, tokenAddress)
}

// IsBurnable is a free data retrieval call binding the contract method 0x3d421ea2.
//
// Solidity: function isBurnable(address tokenAddress) view returns(bool)
func (_IVoyagerUtils *IVoyagerUtilsCallerSession) IsBurnable(tokenAddress common.Address) (bool, error) {
	return _IVoyagerUtils.Contract.IsBurnable(&_IVoyagerUtils.CallOpts, tokenAddress)
}

// IsContractWhitelisted is a free data retrieval call binding the contract method 0xc057058a.
//
// Solidity: function isContractWhitelisted(address contractAddress) view returns(bool)
func (_IVoyagerUtils *IVoyagerUtilsCaller) IsContractWhitelisted(opts *bind.CallOpts, contractAddress common.Address) (bool, error) {
	var out []interface{}
	err := _IVoyagerUtils.contract.Call(opts, &out, "isContractWhitelisted", contractAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsContractWhitelisted is a free data retrieval call binding the contract method 0xc057058a.
//
// Solidity: function isContractWhitelisted(address contractAddress) view returns(bool)
func (_IVoyagerUtils *IVoyagerUtilsSession) IsContractWhitelisted(contractAddress common.Address) (bool, error) {
	return _IVoyagerUtils.Contract.IsContractWhitelisted(&_IVoyagerUtils.CallOpts, contractAddress)
}

// IsContractWhitelisted is a free data retrieval call binding the contract method 0xc057058a.
//
// Solidity: function isContractWhitelisted(address contractAddress) view returns(bool)
func (_IVoyagerUtils *IVoyagerUtilsCallerSession) IsContractWhitelisted(contractAddress common.Address) (bool, error) {
	return _IVoyagerUtils.Contract.IsContractWhitelisted(&_IVoyagerUtils.CallOpts, contractAddress)
}

// SetBurnable is a paid mutator transaction binding the contract method 0x5d92c1ac.
//
// Solidity: function setBurnable(address contractAddress, bool status) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactor) SetBurnable(opts *bind.TransactOpts, contractAddress common.Address, status bool) (*types.Transaction, error) {
	return _IVoyagerUtils.contract.Transact(opts, "setBurnable", contractAddress, status)
}

// SetBurnable is a paid mutator transaction binding the contract method 0x5d92c1ac.
//
// Solidity: function setBurnable(address contractAddress, bool status) returns()
func (_IVoyagerUtils *IVoyagerUtilsSession) SetBurnable(contractAddress common.Address, status bool) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetBurnable(&_IVoyagerUtils.TransactOpts, contractAddress, status)
}

// SetBurnable is a paid mutator transaction binding the contract method 0x5d92c1ac.
//
// Solidity: function setBurnable(address contractAddress, bool status) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactorSession) SetBurnable(contractAddress common.Address, status bool) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetBurnable(&_IVoyagerUtils.TransactOpts, contractAddress, status)
}

// SetLiquidityPool is a paid mutator transaction binding the contract method 0xe0169b13.
//
// Solidity: function setLiquidityPool(address contractAddress, address lpAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactor) SetLiquidityPool(opts *bind.TransactOpts, contractAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.contract.Transact(opts, "setLiquidityPool", contractAddress, lpAddress)
}

// SetLiquidityPool is a paid mutator transaction binding the contract method 0xe0169b13.
//
// Solidity: function setLiquidityPool(address contractAddress, address lpAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsSession) SetLiquidityPool(contractAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetLiquidityPool(&_IVoyagerUtils.TransactOpts, contractAddress, lpAddress)
}

// SetLiquidityPool is a paid mutator transaction binding the contract method 0xe0169b13.
//
// Solidity: function setLiquidityPool(address contractAddress, address lpAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactorSession) SetLiquidityPool(contractAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetLiquidityPool(&_IVoyagerUtils.TransactOpts, contractAddress, lpAddress)
}

// SetLiquidityPoolOwner is a paid mutator transaction binding the contract method 0xe4cd10db.
//
// Solidity: function setLiquidityPoolOwner(address oldOwner, address newOwner, address tokenAddress, address lpAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactor) SetLiquidityPoolOwner(opts *bind.TransactOpts, oldOwner common.Address, newOwner common.Address, tokenAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.contract.Transact(opts, "setLiquidityPoolOwner", oldOwner, newOwner, tokenAddress, lpAddress)
}

// SetLiquidityPoolOwner is a paid mutator transaction binding the contract method 0xe4cd10db.
//
// Solidity: function setLiquidityPoolOwner(address oldOwner, address newOwner, address tokenAddress, address lpAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsSession) SetLiquidityPoolOwner(oldOwner common.Address, newOwner common.Address, tokenAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetLiquidityPoolOwner(&_IVoyagerUtils.TransactOpts, oldOwner, newOwner, tokenAddress, lpAddress)
}

// SetLiquidityPoolOwner is a paid mutator transaction binding the contract method 0xe4cd10db.
//
// Solidity: function setLiquidityPoolOwner(address oldOwner, address newOwner, address tokenAddress, address lpAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactorSession) SetLiquidityPoolOwner(oldOwner common.Address, newOwner common.Address, tokenAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetLiquidityPoolOwner(&_IVoyagerUtils.TransactOpts, oldOwner, newOwner, tokenAddress, lpAddress)
}

// SetReserve is a paid mutator transaction binding the contract method 0x9cecc80a.
//
// Solidity: function setReserve(address reserveAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactor) SetReserve(opts *bind.TransactOpts, reserveAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.contract.Transact(opts, "setReserve", reserveAddress)
}

// SetReserve is a paid mutator transaction binding the contract method 0x9cecc80a.
//
// Solidity: function setReserve(address reserveAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsSession) SetReserve(reserveAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetReserve(&_IVoyagerUtils.TransactOpts, reserveAddress)
}

// SetReserve is a paid mutator transaction binding the contract method 0x9cecc80a.
//
// Solidity: function setReserve(address reserveAddress) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactorSession) SetReserve(reserveAddress common.Address) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetReserve(&_IVoyagerUtils.TransactOpts, reserveAddress)
}

// SetResource is a paid mutator transaction binding the contract method 0x486a3527.
//
// Solidity: function setResource(address contractAddress, bool isResource) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactor) SetResource(opts *bind.TransactOpts, contractAddress common.Address, isResource bool) (*types.Transaction, error) {
	return _IVoyagerUtils.contract.Transact(opts, "setResource", contractAddress, isResource)
}

// SetResource is a paid mutator transaction binding the contract method 0x486a3527.
//
// Solidity: function setResource(address contractAddress, bool isResource) returns()
func (_IVoyagerUtils *IVoyagerUtilsSession) SetResource(contractAddress common.Address, isResource bool) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetResource(&_IVoyagerUtils.TransactOpts, contractAddress, isResource)
}

// SetResource is a paid mutator transaction binding the contract method 0x486a3527.
//
// Solidity: function setResource(address contractAddress, bool isResource) returns()
func (_IVoyagerUtils *IVoyagerUtilsTransactorSession) SetResource(contractAddress common.Address, isResource bool) (*types.Transaction, error) {
	return _IVoyagerUtils.Contract.SetResource(&_IVoyagerUtils.TransactOpts, contractAddress, isResource)
}
