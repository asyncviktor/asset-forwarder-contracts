// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package DexSpanRoot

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

// DexSpanRootMetaData contains all meta data concerning the DexSpanRoot contract.
var DexSpanRootMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"DEXES_COUNT_UPDATED\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nativeAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20Upgradeable\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"wnativeAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIWETH\"}],\"stateMutability\":\"view\"}]",
	Bin: "0x608060405234801561001057600080fd5b5060f38061001f6000396000f3fe6080604052348015600f57600080fd5b5060043610603c5760003560e01c80632e476337146041578063e2a4ac2d14608a578063f9636f301460a9575b600080fd5b60025460609073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff90911681526020015b60405180910390f35b60015460609073ffffffffffffffffffffffffffffffffffffffff1681565b60b0600181565b604051908152602001608156fea26469706673582212209bd6d1b798b5e08ce7dfe60c6b41dacbfce8b3bb1ae8348c95a32690cbc8b32164736f6c63430008140033",
}

// DexSpanRootABI is the input ABI used to generate the binding from.
// Deprecated: Use DexSpanRootMetaData.ABI instead.
var DexSpanRootABI = DexSpanRootMetaData.ABI

// DexSpanRootBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use DexSpanRootMetaData.Bin instead.
var DexSpanRootBin = DexSpanRootMetaData.Bin

// DeployDexSpanRoot deploys a new Ethereum contract, binding an instance of DexSpanRoot to it.
func DeployDexSpanRoot(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *DexSpanRoot, error) {
	parsed, err := DexSpanRootMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(DexSpanRootBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &DexSpanRoot{DexSpanRootCaller: DexSpanRootCaller{contract: contract}, DexSpanRootTransactor: DexSpanRootTransactor{contract: contract}, DexSpanRootFilterer: DexSpanRootFilterer{contract: contract}}, nil
}

// DexSpanRoot is an auto generated Go binding around an Ethereum contract.
type DexSpanRoot struct {
	DexSpanRootCaller     // Read-only binding to the contract
	DexSpanRootTransactor // Write-only binding to the contract
	DexSpanRootFilterer   // Log filterer for contract events
}

// DexSpanRootCaller is an auto generated read-only Go binding around an Ethereum contract.
type DexSpanRootCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanRootTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DexSpanRootTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanRootFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DexSpanRootFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanRootSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DexSpanRootSession struct {
	Contract     *DexSpanRoot      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DexSpanRootCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DexSpanRootCallerSession struct {
	Contract *DexSpanRootCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// DexSpanRootTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DexSpanRootTransactorSession struct {
	Contract     *DexSpanRootTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// DexSpanRootRaw is an auto generated low-level Go binding around an Ethereum contract.
type DexSpanRootRaw struct {
	Contract *DexSpanRoot // Generic contract binding to access the raw methods on
}

// DexSpanRootCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DexSpanRootCallerRaw struct {
	Contract *DexSpanRootCaller // Generic read-only contract binding to access the raw methods on
}

// DexSpanRootTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DexSpanRootTransactorRaw struct {
	Contract *DexSpanRootTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDexSpanRoot creates a new instance of DexSpanRoot, bound to a specific deployed contract.
func NewDexSpanRoot(address common.Address, backend bind.ContractBackend) (*DexSpanRoot, error) {
	contract, err := bindDexSpanRoot(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DexSpanRoot{DexSpanRootCaller: DexSpanRootCaller{contract: contract}, DexSpanRootTransactor: DexSpanRootTransactor{contract: contract}, DexSpanRootFilterer: DexSpanRootFilterer{contract: contract}}, nil
}

// NewDexSpanRootCaller creates a new read-only instance of DexSpanRoot, bound to a specific deployed contract.
func NewDexSpanRootCaller(address common.Address, caller bind.ContractCaller) (*DexSpanRootCaller, error) {
	contract, err := bindDexSpanRoot(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DexSpanRootCaller{contract: contract}, nil
}

// NewDexSpanRootTransactor creates a new write-only instance of DexSpanRoot, bound to a specific deployed contract.
func NewDexSpanRootTransactor(address common.Address, transactor bind.ContractTransactor) (*DexSpanRootTransactor, error) {
	contract, err := bindDexSpanRoot(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DexSpanRootTransactor{contract: contract}, nil
}

// NewDexSpanRootFilterer creates a new log filterer instance of DexSpanRoot, bound to a specific deployed contract.
func NewDexSpanRootFilterer(address common.Address, filterer bind.ContractFilterer) (*DexSpanRootFilterer, error) {
	contract, err := bindDexSpanRoot(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DexSpanRootFilterer{contract: contract}, nil
}

// bindDexSpanRoot binds a generic wrapper to an already deployed contract.
func bindDexSpanRoot(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DexSpanRootMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DexSpanRoot *DexSpanRootRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DexSpanRoot.Contract.DexSpanRootCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DexSpanRoot *DexSpanRootRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DexSpanRoot.Contract.DexSpanRootTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DexSpanRoot *DexSpanRootRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DexSpanRoot.Contract.DexSpanRootTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DexSpanRoot *DexSpanRootCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DexSpanRoot.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DexSpanRoot *DexSpanRootTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DexSpanRoot.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DexSpanRoot *DexSpanRootTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DexSpanRoot.Contract.contract.Transact(opts, method, params...)
}

// DEXESCOUNTUPDATED is a free data retrieval call binding the contract method 0xf9636f30.
//
// Solidity: function DEXES_COUNT_UPDATED() view returns(uint256)
func (_DexSpanRoot *DexSpanRootCaller) DEXESCOUNTUPDATED(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DexSpanRoot.contract.Call(opts, &out, "DEXES_COUNT_UPDATED")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DEXESCOUNTUPDATED is a free data retrieval call binding the contract method 0xf9636f30.
//
// Solidity: function DEXES_COUNT_UPDATED() view returns(uint256)
func (_DexSpanRoot *DexSpanRootSession) DEXESCOUNTUPDATED() (*big.Int, error) {
	return _DexSpanRoot.Contract.DEXESCOUNTUPDATED(&_DexSpanRoot.CallOpts)
}

// DEXESCOUNTUPDATED is a free data retrieval call binding the contract method 0xf9636f30.
//
// Solidity: function DEXES_COUNT_UPDATED() view returns(uint256)
func (_DexSpanRoot *DexSpanRootCallerSession) DEXESCOUNTUPDATED() (*big.Int, error) {
	return _DexSpanRoot.Contract.DEXESCOUNTUPDATED(&_DexSpanRoot.CallOpts)
}

// NativeAddress is a free data retrieval call binding the contract method 0x2e476337.
//
// Solidity: function nativeAddress() view returns(address)
func (_DexSpanRoot *DexSpanRootCaller) NativeAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DexSpanRoot.contract.Call(opts, &out, "nativeAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NativeAddress is a free data retrieval call binding the contract method 0x2e476337.
//
// Solidity: function nativeAddress() view returns(address)
func (_DexSpanRoot *DexSpanRootSession) NativeAddress() (common.Address, error) {
	return _DexSpanRoot.Contract.NativeAddress(&_DexSpanRoot.CallOpts)
}

// NativeAddress is a free data retrieval call binding the contract method 0x2e476337.
//
// Solidity: function nativeAddress() view returns(address)
func (_DexSpanRoot *DexSpanRootCallerSession) NativeAddress() (common.Address, error) {
	return _DexSpanRoot.Contract.NativeAddress(&_DexSpanRoot.CallOpts)
}

// WnativeAddress is a free data retrieval call binding the contract method 0xe2a4ac2d.
//
// Solidity: function wnativeAddress() view returns(address)
func (_DexSpanRoot *DexSpanRootCaller) WnativeAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DexSpanRoot.contract.Call(opts, &out, "wnativeAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WnativeAddress is a free data retrieval call binding the contract method 0xe2a4ac2d.
//
// Solidity: function wnativeAddress() view returns(address)
func (_DexSpanRoot *DexSpanRootSession) WnativeAddress() (common.Address, error) {
	return _DexSpanRoot.Contract.WnativeAddress(&_DexSpanRoot.CallOpts)
}

// WnativeAddress is a free data retrieval call binding the contract method 0xe2a4ac2d.
//
// Solidity: function wnativeAddress() view returns(address)
func (_DexSpanRoot *DexSpanRootCallerSession) WnativeAddress() (common.Address, error) {
	return _DexSpanRoot.Contract.WnativeAddress(&_DexSpanRoot.CallOpts)
}
