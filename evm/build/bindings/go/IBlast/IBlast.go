// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IBlast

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

// IBlastMetaData contains all meta data concerning the IBlast contract.
var IBlastMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"claimAllGas\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipientOfGas\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimAllYield\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipientOfYield\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimGas\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipientOfGas\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"gasToClaim\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"gasSecondsToConsume\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimGasAtMinClaimRate\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipientOfGas\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"minClaimRateBips\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimMaxGas\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipientOfGas\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"claimYield\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipientOfYield\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configure\",\"inputs\":[{\"name\":\"_yield\",\"type\":\"uint8\",\"internalType\":\"enumYieldMode\"},{\"name\":\"gasMode\",\"type\":\"uint8\",\"internalType\":\"enumGasMode\"},{\"name\":\"governor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureAutomaticYield\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureAutomaticYieldOnBehalf\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureClaimableGas\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureClaimableGasOnBehalf\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureClaimableYield\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureClaimableYieldOnBehalf\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureContract\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_yield\",\"type\":\"uint8\",\"internalType\":\"enumYieldMode\"},{\"name\":\"gasMode\",\"type\":\"uint8\",\"internalType\":\"enumGasMode\"},{\"name\":\"governor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureGovernor\",\"inputs\":[{\"name\":\"_governor\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureGovernorOnBehalf\",\"inputs\":[{\"name\":\"_newGovernor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureVoidGas\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureVoidGasOnBehalf\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureVoidYield\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"configureVoidYieldOnBehalf\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"governorNotSet\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isAuthorized\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isGovernor\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"readClaimableYield\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"readGasParams\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"etherSeconds\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"etherBalance\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"lastUpdated\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumGasMode\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"readYieldConfiguration\",\"inputs\":[{\"name\":\"contractAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"}]",
}

// IBlastABI is the input ABI used to generate the binding from.
// Deprecated: Use IBlastMetaData.ABI instead.
var IBlastABI = IBlastMetaData.ABI

// IBlast is an auto generated Go binding around an Ethereum contract.
type IBlast struct {
	IBlastCaller     // Read-only binding to the contract
	IBlastTransactor // Write-only binding to the contract
	IBlastFilterer   // Log filterer for contract events
}

// IBlastCaller is an auto generated read-only Go binding around an Ethereum contract.
type IBlastCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IBlastTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IBlastTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IBlastFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IBlastFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IBlastSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IBlastSession struct {
	Contract     *IBlast           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IBlastCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IBlastCallerSession struct {
	Contract *IBlastCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// IBlastTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IBlastTransactorSession struct {
	Contract     *IBlastTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IBlastRaw is an auto generated low-level Go binding around an Ethereum contract.
type IBlastRaw struct {
	Contract *IBlast // Generic contract binding to access the raw methods on
}

// IBlastCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IBlastCallerRaw struct {
	Contract *IBlastCaller // Generic read-only contract binding to access the raw methods on
}

// IBlastTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IBlastTransactorRaw struct {
	Contract *IBlastTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIBlast creates a new instance of IBlast, bound to a specific deployed contract.
func NewIBlast(address common.Address, backend bind.ContractBackend) (*IBlast, error) {
	contract, err := bindIBlast(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IBlast{IBlastCaller: IBlastCaller{contract: contract}, IBlastTransactor: IBlastTransactor{contract: contract}, IBlastFilterer: IBlastFilterer{contract: contract}}, nil
}

// NewIBlastCaller creates a new read-only instance of IBlast, bound to a specific deployed contract.
func NewIBlastCaller(address common.Address, caller bind.ContractCaller) (*IBlastCaller, error) {
	contract, err := bindIBlast(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IBlastCaller{contract: contract}, nil
}

// NewIBlastTransactor creates a new write-only instance of IBlast, bound to a specific deployed contract.
func NewIBlastTransactor(address common.Address, transactor bind.ContractTransactor) (*IBlastTransactor, error) {
	contract, err := bindIBlast(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IBlastTransactor{contract: contract}, nil
}

// NewIBlastFilterer creates a new log filterer instance of IBlast, bound to a specific deployed contract.
func NewIBlastFilterer(address common.Address, filterer bind.ContractFilterer) (*IBlastFilterer, error) {
	contract, err := bindIBlast(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IBlastFilterer{contract: contract}, nil
}

// bindIBlast binds a generic wrapper to an already deployed contract.
func bindIBlast(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IBlastMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IBlast *IBlastRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IBlast.Contract.IBlastCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IBlast *IBlastRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IBlast.Contract.IBlastTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IBlast *IBlastRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IBlast.Contract.IBlastTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IBlast *IBlastCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IBlast.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IBlast *IBlastTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IBlast.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IBlast *IBlastTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IBlast.Contract.contract.Transact(opts, method, params...)
}

// GovernorNotSet is a free data retrieval call binding the contract method 0x87a03c91.
//
// Solidity: function governorNotSet(address contractAddress) view returns(bool)
func (_IBlast *IBlastCaller) GovernorNotSet(opts *bind.CallOpts, contractAddress common.Address) (bool, error) {
	var out []interface{}
	err := _IBlast.contract.Call(opts, &out, "governorNotSet", contractAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GovernorNotSet is a free data retrieval call binding the contract method 0x87a03c91.
//
// Solidity: function governorNotSet(address contractAddress) view returns(bool)
func (_IBlast *IBlastSession) GovernorNotSet(contractAddress common.Address) (bool, error) {
	return _IBlast.Contract.GovernorNotSet(&_IBlast.CallOpts, contractAddress)
}

// GovernorNotSet is a free data retrieval call binding the contract method 0x87a03c91.
//
// Solidity: function governorNotSet(address contractAddress) view returns(bool)
func (_IBlast *IBlastCallerSession) GovernorNotSet(contractAddress common.Address) (bool, error) {
	return _IBlast.Contract.GovernorNotSet(&_IBlast.CallOpts, contractAddress)
}

// IsAuthorized is a free data retrieval call binding the contract method 0xfe9fbb80.
//
// Solidity: function isAuthorized(address contractAddress) view returns(bool)
func (_IBlast *IBlastCaller) IsAuthorized(opts *bind.CallOpts, contractAddress common.Address) (bool, error) {
	var out []interface{}
	err := _IBlast.contract.Call(opts, &out, "isAuthorized", contractAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAuthorized is a free data retrieval call binding the contract method 0xfe9fbb80.
//
// Solidity: function isAuthorized(address contractAddress) view returns(bool)
func (_IBlast *IBlastSession) IsAuthorized(contractAddress common.Address) (bool, error) {
	return _IBlast.Contract.IsAuthorized(&_IBlast.CallOpts, contractAddress)
}

// IsAuthorized is a free data retrieval call binding the contract method 0xfe9fbb80.
//
// Solidity: function isAuthorized(address contractAddress) view returns(bool)
func (_IBlast *IBlastCallerSession) IsAuthorized(contractAddress common.Address) (bool, error) {
	return _IBlast.Contract.IsAuthorized(&_IBlast.CallOpts, contractAddress)
}

// IsGovernor is a free data retrieval call binding the contract method 0xe43581b8.
//
// Solidity: function isGovernor(address contractAddress) view returns(bool)
func (_IBlast *IBlastCaller) IsGovernor(opts *bind.CallOpts, contractAddress common.Address) (bool, error) {
	var out []interface{}
	err := _IBlast.contract.Call(opts, &out, "isGovernor", contractAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsGovernor is a free data retrieval call binding the contract method 0xe43581b8.
//
// Solidity: function isGovernor(address contractAddress) view returns(bool)
func (_IBlast *IBlastSession) IsGovernor(contractAddress common.Address) (bool, error) {
	return _IBlast.Contract.IsGovernor(&_IBlast.CallOpts, contractAddress)
}

// IsGovernor is a free data retrieval call binding the contract method 0xe43581b8.
//
// Solidity: function isGovernor(address contractAddress) view returns(bool)
func (_IBlast *IBlastCallerSession) IsGovernor(contractAddress common.Address) (bool, error) {
	return _IBlast.Contract.IsGovernor(&_IBlast.CallOpts, contractAddress)
}

// ReadClaimableYield is a free data retrieval call binding the contract method 0xec3278e8.
//
// Solidity: function readClaimableYield(address contractAddress) view returns(uint256)
func (_IBlast *IBlastCaller) ReadClaimableYield(opts *bind.CallOpts, contractAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IBlast.contract.Call(opts, &out, "readClaimableYield", contractAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReadClaimableYield is a free data retrieval call binding the contract method 0xec3278e8.
//
// Solidity: function readClaimableYield(address contractAddress) view returns(uint256)
func (_IBlast *IBlastSession) ReadClaimableYield(contractAddress common.Address) (*big.Int, error) {
	return _IBlast.Contract.ReadClaimableYield(&_IBlast.CallOpts, contractAddress)
}

// ReadClaimableYield is a free data retrieval call binding the contract method 0xec3278e8.
//
// Solidity: function readClaimableYield(address contractAddress) view returns(uint256)
func (_IBlast *IBlastCallerSession) ReadClaimableYield(contractAddress common.Address) (*big.Int, error) {
	return _IBlast.Contract.ReadClaimableYield(&_IBlast.CallOpts, contractAddress)
}

// ReadGasParams is a free data retrieval call binding the contract method 0xdde798a4.
//
// Solidity: function readGasParams(address contractAddress) view returns(uint256 etherSeconds, uint256 etherBalance, uint256 lastUpdated, uint8)
func (_IBlast *IBlastCaller) ReadGasParams(opts *bind.CallOpts, contractAddress common.Address) (*big.Int, *big.Int, *big.Int, uint8, error) {
	var out []interface{}
	err := _IBlast.contract.Call(opts, &out, "readGasParams", contractAddress)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(uint8)).(*uint8)

	return out0, out1, out2, out3, err

}

// ReadGasParams is a free data retrieval call binding the contract method 0xdde798a4.
//
// Solidity: function readGasParams(address contractAddress) view returns(uint256 etherSeconds, uint256 etherBalance, uint256 lastUpdated, uint8)
func (_IBlast *IBlastSession) ReadGasParams(contractAddress common.Address) (*big.Int, *big.Int, *big.Int, uint8, error) {
	return _IBlast.Contract.ReadGasParams(&_IBlast.CallOpts, contractAddress)
}

// ReadGasParams is a free data retrieval call binding the contract method 0xdde798a4.
//
// Solidity: function readGasParams(address contractAddress) view returns(uint256 etherSeconds, uint256 etherBalance, uint256 lastUpdated, uint8)
func (_IBlast *IBlastCallerSession) ReadGasParams(contractAddress common.Address) (*big.Int, *big.Int, *big.Int, uint8, error) {
	return _IBlast.Contract.ReadGasParams(&_IBlast.CallOpts, contractAddress)
}

// ReadYieldConfiguration is a free data retrieval call binding the contract method 0xfd8c4b9d.
//
// Solidity: function readYieldConfiguration(address contractAddress) view returns(uint8)
func (_IBlast *IBlastCaller) ReadYieldConfiguration(opts *bind.CallOpts, contractAddress common.Address) (uint8, error) {
	var out []interface{}
	err := _IBlast.contract.Call(opts, &out, "readYieldConfiguration", contractAddress)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// ReadYieldConfiguration is a free data retrieval call binding the contract method 0xfd8c4b9d.
//
// Solidity: function readYieldConfiguration(address contractAddress) view returns(uint8)
func (_IBlast *IBlastSession) ReadYieldConfiguration(contractAddress common.Address) (uint8, error) {
	return _IBlast.Contract.ReadYieldConfiguration(&_IBlast.CallOpts, contractAddress)
}

// ReadYieldConfiguration is a free data retrieval call binding the contract method 0xfd8c4b9d.
//
// Solidity: function readYieldConfiguration(address contractAddress) view returns(uint8)
func (_IBlast *IBlastCallerSession) ReadYieldConfiguration(contractAddress common.Address) (uint8, error) {
	return _IBlast.Contract.ReadYieldConfiguration(&_IBlast.CallOpts, contractAddress)
}

// ClaimAllGas is a paid mutator transaction binding the contract method 0x954fa5ee.
//
// Solidity: function claimAllGas(address contractAddress, address recipientOfGas) returns(uint256)
func (_IBlast *IBlastTransactor) ClaimAllGas(opts *bind.TransactOpts, contractAddress common.Address, recipientOfGas common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "claimAllGas", contractAddress, recipientOfGas)
}

// ClaimAllGas is a paid mutator transaction binding the contract method 0x954fa5ee.
//
// Solidity: function claimAllGas(address contractAddress, address recipientOfGas) returns(uint256)
func (_IBlast *IBlastSession) ClaimAllGas(contractAddress common.Address, recipientOfGas common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimAllGas(&_IBlast.TransactOpts, contractAddress, recipientOfGas)
}

// ClaimAllGas is a paid mutator transaction binding the contract method 0x954fa5ee.
//
// Solidity: function claimAllGas(address contractAddress, address recipientOfGas) returns(uint256)
func (_IBlast *IBlastTransactorSession) ClaimAllGas(contractAddress common.Address, recipientOfGas common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimAllGas(&_IBlast.TransactOpts, contractAddress, recipientOfGas)
}

// ClaimAllYield is a paid mutator transaction binding the contract method 0x860043b6.
//
// Solidity: function claimAllYield(address contractAddress, address recipientOfYield) returns(uint256)
func (_IBlast *IBlastTransactor) ClaimAllYield(opts *bind.TransactOpts, contractAddress common.Address, recipientOfYield common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "claimAllYield", contractAddress, recipientOfYield)
}

// ClaimAllYield is a paid mutator transaction binding the contract method 0x860043b6.
//
// Solidity: function claimAllYield(address contractAddress, address recipientOfYield) returns(uint256)
func (_IBlast *IBlastSession) ClaimAllYield(contractAddress common.Address, recipientOfYield common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimAllYield(&_IBlast.TransactOpts, contractAddress, recipientOfYield)
}

// ClaimAllYield is a paid mutator transaction binding the contract method 0x860043b6.
//
// Solidity: function claimAllYield(address contractAddress, address recipientOfYield) returns(uint256)
func (_IBlast *IBlastTransactorSession) ClaimAllYield(contractAddress common.Address, recipientOfYield common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimAllYield(&_IBlast.TransactOpts, contractAddress, recipientOfYield)
}

// ClaimGas is a paid mutator transaction binding the contract method 0xfafce39e.
//
// Solidity: function claimGas(address contractAddress, address recipientOfGas, uint256 gasToClaim, uint256 gasSecondsToConsume) returns(uint256)
func (_IBlast *IBlastTransactor) ClaimGas(opts *bind.TransactOpts, contractAddress common.Address, recipientOfGas common.Address, gasToClaim *big.Int, gasSecondsToConsume *big.Int) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "claimGas", contractAddress, recipientOfGas, gasToClaim, gasSecondsToConsume)
}

// ClaimGas is a paid mutator transaction binding the contract method 0xfafce39e.
//
// Solidity: function claimGas(address contractAddress, address recipientOfGas, uint256 gasToClaim, uint256 gasSecondsToConsume) returns(uint256)
func (_IBlast *IBlastSession) ClaimGas(contractAddress common.Address, recipientOfGas common.Address, gasToClaim *big.Int, gasSecondsToConsume *big.Int) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimGas(&_IBlast.TransactOpts, contractAddress, recipientOfGas, gasToClaim, gasSecondsToConsume)
}

// ClaimGas is a paid mutator transaction binding the contract method 0xfafce39e.
//
// Solidity: function claimGas(address contractAddress, address recipientOfGas, uint256 gasToClaim, uint256 gasSecondsToConsume) returns(uint256)
func (_IBlast *IBlastTransactorSession) ClaimGas(contractAddress common.Address, recipientOfGas common.Address, gasToClaim *big.Int, gasSecondsToConsume *big.Int) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimGas(&_IBlast.TransactOpts, contractAddress, recipientOfGas, gasToClaim, gasSecondsToConsume)
}

// ClaimGasAtMinClaimRate is a paid mutator transaction binding the contract method 0x0951888f.
//
// Solidity: function claimGasAtMinClaimRate(address contractAddress, address recipientOfGas, uint256 minClaimRateBips) returns(uint256)
func (_IBlast *IBlastTransactor) ClaimGasAtMinClaimRate(opts *bind.TransactOpts, contractAddress common.Address, recipientOfGas common.Address, minClaimRateBips *big.Int) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "claimGasAtMinClaimRate", contractAddress, recipientOfGas, minClaimRateBips)
}

// ClaimGasAtMinClaimRate is a paid mutator transaction binding the contract method 0x0951888f.
//
// Solidity: function claimGasAtMinClaimRate(address contractAddress, address recipientOfGas, uint256 minClaimRateBips) returns(uint256)
func (_IBlast *IBlastSession) ClaimGasAtMinClaimRate(contractAddress common.Address, recipientOfGas common.Address, minClaimRateBips *big.Int) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimGasAtMinClaimRate(&_IBlast.TransactOpts, contractAddress, recipientOfGas, minClaimRateBips)
}

// ClaimGasAtMinClaimRate is a paid mutator transaction binding the contract method 0x0951888f.
//
// Solidity: function claimGasAtMinClaimRate(address contractAddress, address recipientOfGas, uint256 minClaimRateBips) returns(uint256)
func (_IBlast *IBlastTransactorSession) ClaimGasAtMinClaimRate(contractAddress common.Address, recipientOfGas common.Address, minClaimRateBips *big.Int) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimGasAtMinClaimRate(&_IBlast.TransactOpts, contractAddress, recipientOfGas, minClaimRateBips)
}

// ClaimMaxGas is a paid mutator transaction binding the contract method 0x662aa11d.
//
// Solidity: function claimMaxGas(address contractAddress, address recipientOfGas) returns(uint256)
func (_IBlast *IBlastTransactor) ClaimMaxGas(opts *bind.TransactOpts, contractAddress common.Address, recipientOfGas common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "claimMaxGas", contractAddress, recipientOfGas)
}

// ClaimMaxGas is a paid mutator transaction binding the contract method 0x662aa11d.
//
// Solidity: function claimMaxGas(address contractAddress, address recipientOfGas) returns(uint256)
func (_IBlast *IBlastSession) ClaimMaxGas(contractAddress common.Address, recipientOfGas common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimMaxGas(&_IBlast.TransactOpts, contractAddress, recipientOfGas)
}

// ClaimMaxGas is a paid mutator transaction binding the contract method 0x662aa11d.
//
// Solidity: function claimMaxGas(address contractAddress, address recipientOfGas) returns(uint256)
func (_IBlast *IBlastTransactorSession) ClaimMaxGas(contractAddress common.Address, recipientOfGas common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimMaxGas(&_IBlast.TransactOpts, contractAddress, recipientOfGas)
}

// ClaimYield is a paid mutator transaction binding the contract method 0xf9719662.
//
// Solidity: function claimYield(address contractAddress, address recipientOfYield, uint256 amount) returns(uint256)
func (_IBlast *IBlastTransactor) ClaimYield(opts *bind.TransactOpts, contractAddress common.Address, recipientOfYield common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "claimYield", contractAddress, recipientOfYield, amount)
}

// ClaimYield is a paid mutator transaction binding the contract method 0xf9719662.
//
// Solidity: function claimYield(address contractAddress, address recipientOfYield, uint256 amount) returns(uint256)
func (_IBlast *IBlastSession) ClaimYield(contractAddress common.Address, recipientOfYield common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimYield(&_IBlast.TransactOpts, contractAddress, recipientOfYield, amount)
}

// ClaimYield is a paid mutator transaction binding the contract method 0xf9719662.
//
// Solidity: function claimYield(address contractAddress, address recipientOfYield, uint256 amount) returns(uint256)
func (_IBlast *IBlastTransactorSession) ClaimYield(contractAddress common.Address, recipientOfYield common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IBlast.Contract.ClaimYield(&_IBlast.TransactOpts, contractAddress, recipientOfYield, amount)
}

// Configure is a paid mutator transaction binding the contract method 0xc8992e61.
//
// Solidity: function configure(uint8 _yield, uint8 gasMode, address governor) returns()
func (_IBlast *IBlastTransactor) Configure(opts *bind.TransactOpts, _yield uint8, gasMode uint8, governor common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configure", _yield, gasMode, governor)
}

// Configure is a paid mutator transaction binding the contract method 0xc8992e61.
//
// Solidity: function configure(uint8 _yield, uint8 gasMode, address governor) returns()
func (_IBlast *IBlastSession) Configure(_yield uint8, gasMode uint8, governor common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.Configure(&_IBlast.TransactOpts, _yield, gasMode, governor)
}

// Configure is a paid mutator transaction binding the contract method 0xc8992e61.
//
// Solidity: function configure(uint8 _yield, uint8 gasMode, address governor) returns()
func (_IBlast *IBlastTransactorSession) Configure(_yield uint8, gasMode uint8, governor common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.Configure(&_IBlast.TransactOpts, _yield, gasMode, governor)
}

// ConfigureAutomaticYield is a paid mutator transaction binding the contract method 0x7114177a.
//
// Solidity: function configureAutomaticYield() returns()
func (_IBlast *IBlastTransactor) ConfigureAutomaticYield(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureAutomaticYield")
}

// ConfigureAutomaticYield is a paid mutator transaction binding the contract method 0x7114177a.
//
// Solidity: function configureAutomaticYield() returns()
func (_IBlast *IBlastSession) ConfigureAutomaticYield() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureAutomaticYield(&_IBlast.TransactOpts)
}

// ConfigureAutomaticYield is a paid mutator transaction binding the contract method 0x7114177a.
//
// Solidity: function configureAutomaticYield() returns()
func (_IBlast *IBlastTransactorSession) ConfigureAutomaticYield() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureAutomaticYield(&_IBlast.TransactOpts)
}

// ConfigureAutomaticYieldOnBehalf is a paid mutator transaction binding the contract method 0x3ba5713e.
//
// Solidity: function configureAutomaticYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactor) ConfigureAutomaticYieldOnBehalf(opts *bind.TransactOpts, contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureAutomaticYieldOnBehalf", contractAddress)
}

// ConfigureAutomaticYieldOnBehalf is a paid mutator transaction binding the contract method 0x3ba5713e.
//
// Solidity: function configureAutomaticYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastSession) ConfigureAutomaticYieldOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureAutomaticYieldOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureAutomaticYieldOnBehalf is a paid mutator transaction binding the contract method 0x3ba5713e.
//
// Solidity: function configureAutomaticYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactorSession) ConfigureAutomaticYieldOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureAutomaticYieldOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureClaimableGas is a paid mutator transaction binding the contract method 0x4e606c47.
//
// Solidity: function configureClaimableGas() returns()
func (_IBlast *IBlastTransactor) ConfigureClaimableGas(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureClaimableGas")
}

// ConfigureClaimableGas is a paid mutator transaction binding the contract method 0x4e606c47.
//
// Solidity: function configureClaimableGas() returns()
func (_IBlast *IBlastSession) ConfigureClaimableGas() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureClaimableGas(&_IBlast.TransactOpts)
}

// ConfigureClaimableGas is a paid mutator transaction binding the contract method 0x4e606c47.
//
// Solidity: function configureClaimableGas() returns()
func (_IBlast *IBlastTransactorSession) ConfigureClaimableGas() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureClaimableGas(&_IBlast.TransactOpts)
}

// ConfigureClaimableGasOnBehalf is a paid mutator transaction binding the contract method 0x908c8502.
//
// Solidity: function configureClaimableGasOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactor) ConfigureClaimableGasOnBehalf(opts *bind.TransactOpts, contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureClaimableGasOnBehalf", contractAddress)
}

// ConfigureClaimableGasOnBehalf is a paid mutator transaction binding the contract method 0x908c8502.
//
// Solidity: function configureClaimableGasOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastSession) ConfigureClaimableGasOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureClaimableGasOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureClaimableGasOnBehalf is a paid mutator transaction binding the contract method 0x908c8502.
//
// Solidity: function configureClaimableGasOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactorSession) ConfigureClaimableGasOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureClaimableGasOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureClaimableYield is a paid mutator transaction binding the contract method 0xf098767a.
//
// Solidity: function configureClaimableYield() returns()
func (_IBlast *IBlastTransactor) ConfigureClaimableYield(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureClaimableYield")
}

// ConfigureClaimableYield is a paid mutator transaction binding the contract method 0xf098767a.
//
// Solidity: function configureClaimableYield() returns()
func (_IBlast *IBlastSession) ConfigureClaimableYield() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureClaimableYield(&_IBlast.TransactOpts)
}

// ConfigureClaimableYield is a paid mutator transaction binding the contract method 0xf098767a.
//
// Solidity: function configureClaimableYield() returns()
func (_IBlast *IBlastTransactorSession) ConfigureClaimableYield() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureClaimableYield(&_IBlast.TransactOpts)
}

// ConfigureClaimableYieldOnBehalf is a paid mutator transaction binding the contract method 0x37ebe3a8.
//
// Solidity: function configureClaimableYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactor) ConfigureClaimableYieldOnBehalf(opts *bind.TransactOpts, contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureClaimableYieldOnBehalf", contractAddress)
}

// ConfigureClaimableYieldOnBehalf is a paid mutator transaction binding the contract method 0x37ebe3a8.
//
// Solidity: function configureClaimableYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastSession) ConfigureClaimableYieldOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureClaimableYieldOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureClaimableYieldOnBehalf is a paid mutator transaction binding the contract method 0x37ebe3a8.
//
// Solidity: function configureClaimableYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactorSession) ConfigureClaimableYieldOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureClaimableYieldOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureContract is a paid mutator transaction binding the contract method 0x4c802f38.
//
// Solidity: function configureContract(address contractAddress, uint8 _yield, uint8 gasMode, address governor) returns()
func (_IBlast *IBlastTransactor) ConfigureContract(opts *bind.TransactOpts, contractAddress common.Address, _yield uint8, gasMode uint8, governor common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureContract", contractAddress, _yield, gasMode, governor)
}

// ConfigureContract is a paid mutator transaction binding the contract method 0x4c802f38.
//
// Solidity: function configureContract(address contractAddress, uint8 _yield, uint8 gasMode, address governor) returns()
func (_IBlast *IBlastSession) ConfigureContract(contractAddress common.Address, _yield uint8, gasMode uint8, governor common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureContract(&_IBlast.TransactOpts, contractAddress, _yield, gasMode, governor)
}

// ConfigureContract is a paid mutator transaction binding the contract method 0x4c802f38.
//
// Solidity: function configureContract(address contractAddress, uint8 _yield, uint8 gasMode, address governor) returns()
func (_IBlast *IBlastTransactorSession) ConfigureContract(contractAddress common.Address, _yield uint8, gasMode uint8, governor common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureContract(&_IBlast.TransactOpts, contractAddress, _yield, gasMode, governor)
}

// ConfigureGovernor is a paid mutator transaction binding the contract method 0xeb864698.
//
// Solidity: function configureGovernor(address _governor) returns()
func (_IBlast *IBlastTransactor) ConfigureGovernor(opts *bind.TransactOpts, _governor common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureGovernor", _governor)
}

// ConfigureGovernor is a paid mutator transaction binding the contract method 0xeb864698.
//
// Solidity: function configureGovernor(address _governor) returns()
func (_IBlast *IBlastSession) ConfigureGovernor(_governor common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureGovernor(&_IBlast.TransactOpts, _governor)
}

// ConfigureGovernor is a paid mutator transaction binding the contract method 0xeb864698.
//
// Solidity: function configureGovernor(address _governor) returns()
func (_IBlast *IBlastTransactorSession) ConfigureGovernor(_governor common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureGovernor(&_IBlast.TransactOpts, _governor)
}

// ConfigureGovernorOnBehalf is a paid mutator transaction binding the contract method 0x0ca12c4b.
//
// Solidity: function configureGovernorOnBehalf(address _newGovernor, address contractAddress) returns()
func (_IBlast *IBlastTransactor) ConfigureGovernorOnBehalf(opts *bind.TransactOpts, _newGovernor common.Address, contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureGovernorOnBehalf", _newGovernor, contractAddress)
}

// ConfigureGovernorOnBehalf is a paid mutator transaction binding the contract method 0x0ca12c4b.
//
// Solidity: function configureGovernorOnBehalf(address _newGovernor, address contractAddress) returns()
func (_IBlast *IBlastSession) ConfigureGovernorOnBehalf(_newGovernor common.Address, contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureGovernorOnBehalf(&_IBlast.TransactOpts, _newGovernor, contractAddress)
}

// ConfigureGovernorOnBehalf is a paid mutator transaction binding the contract method 0x0ca12c4b.
//
// Solidity: function configureGovernorOnBehalf(address _newGovernor, address contractAddress) returns()
func (_IBlast *IBlastTransactorSession) ConfigureGovernorOnBehalf(_newGovernor common.Address, contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureGovernorOnBehalf(&_IBlast.TransactOpts, _newGovernor, contractAddress)
}

// ConfigureVoidGas is a paid mutator transaction binding the contract method 0x2210dfb1.
//
// Solidity: function configureVoidGas() returns()
func (_IBlast *IBlastTransactor) ConfigureVoidGas(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureVoidGas")
}

// ConfigureVoidGas is a paid mutator transaction binding the contract method 0x2210dfb1.
//
// Solidity: function configureVoidGas() returns()
func (_IBlast *IBlastSession) ConfigureVoidGas() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureVoidGas(&_IBlast.TransactOpts)
}

// ConfigureVoidGas is a paid mutator transaction binding the contract method 0x2210dfb1.
//
// Solidity: function configureVoidGas() returns()
func (_IBlast *IBlastTransactorSession) ConfigureVoidGas() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureVoidGas(&_IBlast.TransactOpts)
}

// ConfigureVoidGasOnBehalf is a paid mutator transaction binding the contract method 0xeb59acdc.
//
// Solidity: function configureVoidGasOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactor) ConfigureVoidGasOnBehalf(opts *bind.TransactOpts, contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureVoidGasOnBehalf", contractAddress)
}

// ConfigureVoidGasOnBehalf is a paid mutator transaction binding the contract method 0xeb59acdc.
//
// Solidity: function configureVoidGasOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastSession) ConfigureVoidGasOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureVoidGasOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureVoidGasOnBehalf is a paid mutator transaction binding the contract method 0xeb59acdc.
//
// Solidity: function configureVoidGasOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactorSession) ConfigureVoidGasOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureVoidGasOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureVoidYield is a paid mutator transaction binding the contract method 0xaa857d98.
//
// Solidity: function configureVoidYield() returns()
func (_IBlast *IBlastTransactor) ConfigureVoidYield(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureVoidYield")
}

// ConfigureVoidYield is a paid mutator transaction binding the contract method 0xaa857d98.
//
// Solidity: function configureVoidYield() returns()
func (_IBlast *IBlastSession) ConfigureVoidYield() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureVoidYield(&_IBlast.TransactOpts)
}

// ConfigureVoidYield is a paid mutator transaction binding the contract method 0xaa857d98.
//
// Solidity: function configureVoidYield() returns()
func (_IBlast *IBlastTransactorSession) ConfigureVoidYield() (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureVoidYield(&_IBlast.TransactOpts)
}

// ConfigureVoidYieldOnBehalf is a paid mutator transaction binding the contract method 0xb71d6dd4.
//
// Solidity: function configureVoidYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactor) ConfigureVoidYieldOnBehalf(opts *bind.TransactOpts, contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.contract.Transact(opts, "configureVoidYieldOnBehalf", contractAddress)
}

// ConfigureVoidYieldOnBehalf is a paid mutator transaction binding the contract method 0xb71d6dd4.
//
// Solidity: function configureVoidYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastSession) ConfigureVoidYieldOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureVoidYieldOnBehalf(&_IBlast.TransactOpts, contractAddress)
}

// ConfigureVoidYieldOnBehalf is a paid mutator transaction binding the contract method 0xb71d6dd4.
//
// Solidity: function configureVoidYieldOnBehalf(address contractAddress) returns()
func (_IBlast *IBlastTransactorSession) ConfigureVoidYieldOnBehalf(contractAddress common.Address) (*types.Transaction, error) {
	return _IBlast.Contract.ConfigureVoidYieldOnBehalf(&_IBlast.TransactOpts, contractAddress)
}
