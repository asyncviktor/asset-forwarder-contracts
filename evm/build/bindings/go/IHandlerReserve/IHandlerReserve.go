// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IHandlerReserve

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

// IHandlerReserveMetaData contains all meta data concerning the IHandlerReserve contract.
var IHandlerReserveMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"_contractToLP\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"_lpToContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"contractAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"lpAddress\",\"type\":\"address\"}],\"name\":\"_setLiquidityPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"oldOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"lpAddress\",\"type\":\"address\"}],\"name\":\"_setLiquidityPoolOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burnERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"fundERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"}],\"name\":\"getStakedRecord\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"giveAllowance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"lockERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mintERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mintWrappedERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"releaseERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"safeTransferETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"stake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"stakeETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"oneSplitAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"dataTx\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"oneSplitAddress\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minReturn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"flags\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes[]\",\"name\":\"dataTx\",\"type\":\"bytes[]\"}],\"name\":\"swapMulti\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"unstaker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unstake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"unstaker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"WETH\",\"type\":\"address\"}],\"name\":\"unstakeETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"WETH\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawWETH\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IHandlerReserveABI is the input ABI used to generate the binding from.
// Deprecated: Use IHandlerReserveMetaData.ABI instead.
var IHandlerReserveABI = IHandlerReserveMetaData.ABI

// IHandlerReserve is an auto generated Go binding around an Ethereum contract.
type IHandlerReserve struct {
	IHandlerReserveCaller     // Read-only binding to the contract
	IHandlerReserveTransactor // Write-only binding to the contract
	IHandlerReserveFilterer   // Log filterer for contract events
}

// IHandlerReserveCaller is an auto generated read-only Go binding around an Ethereum contract.
type IHandlerReserveCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IHandlerReserveTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IHandlerReserveTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IHandlerReserveFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IHandlerReserveFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IHandlerReserveSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IHandlerReserveSession struct {
	Contract     *IHandlerReserve  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IHandlerReserveCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IHandlerReserveCallerSession struct {
	Contract *IHandlerReserveCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// IHandlerReserveTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IHandlerReserveTransactorSession struct {
	Contract     *IHandlerReserveTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// IHandlerReserveRaw is an auto generated low-level Go binding around an Ethereum contract.
type IHandlerReserveRaw struct {
	Contract *IHandlerReserve // Generic contract binding to access the raw methods on
}

// IHandlerReserveCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IHandlerReserveCallerRaw struct {
	Contract *IHandlerReserveCaller // Generic read-only contract binding to access the raw methods on
}

// IHandlerReserveTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IHandlerReserveTransactorRaw struct {
	Contract *IHandlerReserveTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIHandlerReserve creates a new instance of IHandlerReserve, bound to a specific deployed contract.
func NewIHandlerReserve(address common.Address, backend bind.ContractBackend) (*IHandlerReserve, error) {
	contract, err := bindIHandlerReserve(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IHandlerReserve{IHandlerReserveCaller: IHandlerReserveCaller{contract: contract}, IHandlerReserveTransactor: IHandlerReserveTransactor{contract: contract}, IHandlerReserveFilterer: IHandlerReserveFilterer{contract: contract}}, nil
}

// NewIHandlerReserveCaller creates a new read-only instance of IHandlerReserve, bound to a specific deployed contract.
func NewIHandlerReserveCaller(address common.Address, caller bind.ContractCaller) (*IHandlerReserveCaller, error) {
	contract, err := bindIHandlerReserve(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IHandlerReserveCaller{contract: contract}, nil
}

// NewIHandlerReserveTransactor creates a new write-only instance of IHandlerReserve, bound to a specific deployed contract.
func NewIHandlerReserveTransactor(address common.Address, transactor bind.ContractTransactor) (*IHandlerReserveTransactor, error) {
	contract, err := bindIHandlerReserve(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IHandlerReserveTransactor{contract: contract}, nil
}

// NewIHandlerReserveFilterer creates a new log filterer instance of IHandlerReserve, bound to a specific deployed contract.
func NewIHandlerReserveFilterer(address common.Address, filterer bind.ContractFilterer) (*IHandlerReserveFilterer, error) {
	contract, err := bindIHandlerReserve(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IHandlerReserveFilterer{contract: contract}, nil
}

// bindIHandlerReserve binds a generic wrapper to an already deployed contract.
func bindIHandlerReserve(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IHandlerReserveMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IHandlerReserve *IHandlerReserveRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IHandlerReserve.Contract.IHandlerReserveCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IHandlerReserve *IHandlerReserveRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.IHandlerReserveTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IHandlerReserve *IHandlerReserveRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.IHandlerReserveTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IHandlerReserve *IHandlerReserveCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IHandlerReserve.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IHandlerReserve *IHandlerReserveTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IHandlerReserve *IHandlerReserveTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.contract.Transact(opts, method, params...)
}

// GetStakedRecord is a free data retrieval call binding the contract method 0xad527b21.
//
// Solidity: function getStakedRecord(address account, address tokenAddress) view returns(uint256)
func (_IHandlerReserve *IHandlerReserveCaller) GetStakedRecord(opts *bind.CallOpts, account common.Address, tokenAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IHandlerReserve.contract.Call(opts, &out, "getStakedRecord", account, tokenAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetStakedRecord is a free data retrieval call binding the contract method 0xad527b21.
//
// Solidity: function getStakedRecord(address account, address tokenAddress) view returns(uint256)
func (_IHandlerReserve *IHandlerReserveSession) GetStakedRecord(account common.Address, tokenAddress common.Address) (*big.Int, error) {
	return _IHandlerReserve.Contract.GetStakedRecord(&_IHandlerReserve.CallOpts, account, tokenAddress)
}

// GetStakedRecord is a free data retrieval call binding the contract method 0xad527b21.
//
// Solidity: function getStakedRecord(address account, address tokenAddress) view returns(uint256)
func (_IHandlerReserve *IHandlerReserveCallerSession) GetStakedRecord(account common.Address, tokenAddress common.Address) (*big.Int, error) {
	return _IHandlerReserve.Contract.GetStakedRecord(&_IHandlerReserve.CallOpts, account, tokenAddress)
}

// ContractToLP is a paid mutator transaction binding the contract method 0x5fae9245.
//
// Solidity: function _contractToLP(address token) returns(address)
func (_IHandlerReserve *IHandlerReserveTransactor) ContractToLP(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "_contractToLP", token)
}

// ContractToLP is a paid mutator transaction binding the contract method 0x5fae9245.
//
// Solidity: function _contractToLP(address token) returns(address)
func (_IHandlerReserve *IHandlerReserveSession) ContractToLP(token common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.ContractToLP(&_IHandlerReserve.TransactOpts, token)
}

// ContractToLP is a paid mutator transaction binding the contract method 0x5fae9245.
//
// Solidity: function _contractToLP(address token) returns(address)
func (_IHandlerReserve *IHandlerReserveTransactorSession) ContractToLP(token common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.ContractToLP(&_IHandlerReserve.TransactOpts, token)
}

// LpToContract is a paid mutator transaction binding the contract method 0xaa50ec12.
//
// Solidity: function _lpToContract(address token) returns(address)
func (_IHandlerReserve *IHandlerReserveTransactor) LpToContract(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "_lpToContract", token)
}

// LpToContract is a paid mutator transaction binding the contract method 0xaa50ec12.
//
// Solidity: function _lpToContract(address token) returns(address)
func (_IHandlerReserve *IHandlerReserveSession) LpToContract(token common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.LpToContract(&_IHandlerReserve.TransactOpts, token)
}

// LpToContract is a paid mutator transaction binding the contract method 0xaa50ec12.
//
// Solidity: function _lpToContract(address token) returns(address)
func (_IHandlerReserve *IHandlerReserveTransactorSession) LpToContract(token common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.LpToContract(&_IHandlerReserve.TransactOpts, token)
}

// SetLiquidityPool is a paid mutator transaction binding the contract method 0x5be4732a.
//
// Solidity: function _setLiquidityPool(address contractAddress, address lpAddress) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) SetLiquidityPool(opts *bind.TransactOpts, contractAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "_setLiquidityPool", contractAddress, lpAddress)
}

// SetLiquidityPool is a paid mutator transaction binding the contract method 0x5be4732a.
//
// Solidity: function _setLiquidityPool(address contractAddress, address lpAddress) returns()
func (_IHandlerReserve *IHandlerReserveSession) SetLiquidityPool(contractAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.SetLiquidityPool(&_IHandlerReserve.TransactOpts, contractAddress, lpAddress)
}

// SetLiquidityPool is a paid mutator transaction binding the contract method 0x5be4732a.
//
// Solidity: function _setLiquidityPool(address contractAddress, address lpAddress) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) SetLiquidityPool(contractAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.SetLiquidityPool(&_IHandlerReserve.TransactOpts, contractAddress, lpAddress)
}

// SetLiquidityPoolOwner is a paid mutator transaction binding the contract method 0x168ebe8d.
//
// Solidity: function _setLiquidityPoolOwner(address oldOwner, address newOwner, address tokenAddress, address lpAddress) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) SetLiquidityPoolOwner(opts *bind.TransactOpts, oldOwner common.Address, newOwner common.Address, tokenAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "_setLiquidityPoolOwner", oldOwner, newOwner, tokenAddress, lpAddress)
}

// SetLiquidityPoolOwner is a paid mutator transaction binding the contract method 0x168ebe8d.
//
// Solidity: function _setLiquidityPoolOwner(address oldOwner, address newOwner, address tokenAddress, address lpAddress) returns()
func (_IHandlerReserve *IHandlerReserveSession) SetLiquidityPoolOwner(oldOwner common.Address, newOwner common.Address, tokenAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.SetLiquidityPoolOwner(&_IHandlerReserve.TransactOpts, oldOwner, newOwner, tokenAddress, lpAddress)
}

// SetLiquidityPoolOwner is a paid mutator transaction binding the contract method 0x168ebe8d.
//
// Solidity: function _setLiquidityPoolOwner(address oldOwner, address newOwner, address tokenAddress, address lpAddress) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) SetLiquidityPoolOwner(oldOwner common.Address, newOwner common.Address, tokenAddress common.Address, lpAddress common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.SetLiquidityPoolOwner(&_IHandlerReserve.TransactOpts, oldOwner, newOwner, tokenAddress, lpAddress)
}

// BurnERC20 is a paid mutator transaction binding the contract method 0x1d27af68.
//
// Solidity: function burnERC20(address tokenAddress, address owner, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) BurnERC20(opts *bind.TransactOpts, tokenAddress common.Address, owner common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "burnERC20", tokenAddress, owner, amount)
}

// BurnERC20 is a paid mutator transaction binding the contract method 0x1d27af68.
//
// Solidity: function burnERC20(address tokenAddress, address owner, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) BurnERC20(tokenAddress common.Address, owner common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.BurnERC20(&_IHandlerReserve.TransactOpts, tokenAddress, owner, amount)
}

// BurnERC20 is a paid mutator transaction binding the contract method 0x1d27af68.
//
// Solidity: function burnERC20(address tokenAddress, address owner, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) BurnERC20(tokenAddress common.Address, owner common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.BurnERC20(&_IHandlerReserve.TransactOpts, tokenAddress, owner, amount)
}

// FundERC20 is a paid mutator transaction binding the contract method 0x95601f09.
//
// Solidity: function fundERC20(address tokenAddress, address owner, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) FundERC20(opts *bind.TransactOpts, tokenAddress common.Address, owner common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "fundERC20", tokenAddress, owner, amount)
}

// FundERC20 is a paid mutator transaction binding the contract method 0x95601f09.
//
// Solidity: function fundERC20(address tokenAddress, address owner, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) FundERC20(tokenAddress common.Address, owner common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.FundERC20(&_IHandlerReserve.TransactOpts, tokenAddress, owner, amount)
}

// FundERC20 is a paid mutator transaction binding the contract method 0x95601f09.
//
// Solidity: function fundERC20(address tokenAddress, address owner, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) FundERC20(tokenAddress common.Address, owner common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.FundERC20(&_IHandlerReserve.TransactOpts, tokenAddress, owner, amount)
}

// GiveAllowance is a paid mutator transaction binding the contract method 0xe5b25d20.
//
// Solidity: function giveAllowance(address token, address spender, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) GiveAllowance(opts *bind.TransactOpts, token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "giveAllowance", token, spender, amount)
}

// GiveAllowance is a paid mutator transaction binding the contract method 0xe5b25d20.
//
// Solidity: function giveAllowance(address token, address spender, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) GiveAllowance(token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.GiveAllowance(&_IHandlerReserve.TransactOpts, token, spender, amount)
}

// GiveAllowance is a paid mutator transaction binding the contract method 0xe5b25d20.
//
// Solidity: function giveAllowance(address token, address spender, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) GiveAllowance(token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.GiveAllowance(&_IHandlerReserve.TransactOpts, token, spender, amount)
}

// LockERC20 is a paid mutator transaction binding the contract method 0x4c62b257.
//
// Solidity: function lockERC20(address tokenAddress, address owner, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) LockERC20(opts *bind.TransactOpts, tokenAddress common.Address, owner common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "lockERC20", tokenAddress, owner, recipient, amount)
}

// LockERC20 is a paid mutator transaction binding the contract method 0x4c62b257.
//
// Solidity: function lockERC20(address tokenAddress, address owner, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) LockERC20(tokenAddress common.Address, owner common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.LockERC20(&_IHandlerReserve.TransactOpts, tokenAddress, owner, recipient, amount)
}

// LockERC20 is a paid mutator transaction binding the contract method 0x4c62b257.
//
// Solidity: function lockERC20(address tokenAddress, address owner, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) LockERC20(tokenAddress common.Address, owner common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.LockERC20(&_IHandlerReserve.TransactOpts, tokenAddress, owner, recipient, amount)
}

// MintERC20 is a paid mutator transaction binding the contract method 0x47c07e88.
//
// Solidity: function mintERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) MintERC20(opts *bind.TransactOpts, tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "mintERC20", tokenAddress, recipient, amount)
}

// MintERC20 is a paid mutator transaction binding the contract method 0x47c07e88.
//
// Solidity: function mintERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) MintERC20(tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.MintERC20(&_IHandlerReserve.TransactOpts, tokenAddress, recipient, amount)
}

// MintERC20 is a paid mutator transaction binding the contract method 0x47c07e88.
//
// Solidity: function mintERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) MintERC20(tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.MintERC20(&_IHandlerReserve.TransactOpts, tokenAddress, recipient, amount)
}

// MintWrappedERC20 is a paid mutator transaction binding the contract method 0x5739ac7a.
//
// Solidity: function mintWrappedERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) MintWrappedERC20(opts *bind.TransactOpts, tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "mintWrappedERC20", tokenAddress, recipient, amount)
}

// MintWrappedERC20 is a paid mutator transaction binding the contract method 0x5739ac7a.
//
// Solidity: function mintWrappedERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) MintWrappedERC20(tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.MintWrappedERC20(&_IHandlerReserve.TransactOpts, tokenAddress, recipient, amount)
}

// MintWrappedERC20 is a paid mutator transaction binding the contract method 0x5739ac7a.
//
// Solidity: function mintWrappedERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) MintWrappedERC20(tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.MintWrappedERC20(&_IHandlerReserve.TransactOpts, tokenAddress, recipient, amount)
}

// ReleaseERC20 is a paid mutator transaction binding the contract method 0x6cd533d8.
//
// Solidity: function releaseERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) ReleaseERC20(opts *bind.TransactOpts, tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "releaseERC20", tokenAddress, recipient, amount)
}

// ReleaseERC20 is a paid mutator transaction binding the contract method 0x6cd533d8.
//
// Solidity: function releaseERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) ReleaseERC20(tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.ReleaseERC20(&_IHandlerReserve.TransactOpts, tokenAddress, recipient, amount)
}

// ReleaseERC20 is a paid mutator transaction binding the contract method 0x6cd533d8.
//
// Solidity: function releaseERC20(address tokenAddress, address recipient, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) ReleaseERC20(tokenAddress common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.ReleaseERC20(&_IHandlerReserve.TransactOpts, tokenAddress, recipient, amount)
}

// SafeTransferETH is a paid mutator transaction binding the contract method 0x7c4368c1.
//
// Solidity: function safeTransferETH(address to, uint256 value) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) SafeTransferETH(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "safeTransferETH", to, value)
}

// SafeTransferETH is a paid mutator transaction binding the contract method 0x7c4368c1.
//
// Solidity: function safeTransferETH(address to, uint256 value) returns()
func (_IHandlerReserve *IHandlerReserveSession) SafeTransferETH(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.SafeTransferETH(&_IHandlerReserve.TransactOpts, to, value)
}

// SafeTransferETH is a paid mutator transaction binding the contract method 0x7c4368c1.
//
// Solidity: function safeTransferETH(address to, uint256 value) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) SafeTransferETH(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.SafeTransferETH(&_IHandlerReserve.TransactOpts, to, value)
}

// Stake is a paid mutator transaction binding the contract method 0xbf6eac2f.
//
// Solidity: function stake(address depositor, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) Stake(opts *bind.TransactOpts, depositor common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "stake", depositor, tokenAddress, amount)
}

// Stake is a paid mutator transaction binding the contract method 0xbf6eac2f.
//
// Solidity: function stake(address depositor, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) Stake(depositor common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.Stake(&_IHandlerReserve.TransactOpts, depositor, tokenAddress, amount)
}

// Stake is a paid mutator transaction binding the contract method 0xbf6eac2f.
//
// Solidity: function stake(address depositor, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) Stake(depositor common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.Stake(&_IHandlerReserve.TransactOpts, depositor, tokenAddress, amount)
}

// StakeETH is a paid mutator transaction binding the contract method 0xf4e480e1.
//
// Solidity: function stakeETH(address depositor, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) StakeETH(opts *bind.TransactOpts, depositor common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "stakeETH", depositor, tokenAddress, amount)
}

// StakeETH is a paid mutator transaction binding the contract method 0xf4e480e1.
//
// Solidity: function stakeETH(address depositor, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) StakeETH(depositor common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.StakeETH(&_IHandlerReserve.TransactOpts, depositor, tokenAddress, amount)
}

// StakeETH is a paid mutator transaction binding the contract method 0xf4e480e1.
//
// Solidity: function stakeETH(address depositor, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) StakeETH(depositor common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.StakeETH(&_IHandlerReserve.TransactOpts, depositor, tokenAddress, amount)
}

// Swap is a paid mutator transaction binding the contract method 0xda041a85.
//
// Solidity: function swap(address oneSplitAddress, address fromToken, address destToken, uint256 amount, uint256 minReturn, uint256 flags, bytes dataTx) returns(uint256 returnAmount)
func (_IHandlerReserve *IHandlerReserveTransactor) Swap(opts *bind.TransactOpts, oneSplitAddress common.Address, fromToken common.Address, destToken common.Address, amount *big.Int, minReturn *big.Int, flags *big.Int, dataTx []byte) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "swap", oneSplitAddress, fromToken, destToken, amount, minReturn, flags, dataTx)
}

// Swap is a paid mutator transaction binding the contract method 0xda041a85.
//
// Solidity: function swap(address oneSplitAddress, address fromToken, address destToken, uint256 amount, uint256 minReturn, uint256 flags, bytes dataTx) returns(uint256 returnAmount)
func (_IHandlerReserve *IHandlerReserveSession) Swap(oneSplitAddress common.Address, fromToken common.Address, destToken common.Address, amount *big.Int, minReturn *big.Int, flags *big.Int, dataTx []byte) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.Swap(&_IHandlerReserve.TransactOpts, oneSplitAddress, fromToken, destToken, amount, minReturn, flags, dataTx)
}

// Swap is a paid mutator transaction binding the contract method 0xda041a85.
//
// Solidity: function swap(address oneSplitAddress, address fromToken, address destToken, uint256 amount, uint256 minReturn, uint256 flags, bytes dataTx) returns(uint256 returnAmount)
func (_IHandlerReserve *IHandlerReserveTransactorSession) Swap(oneSplitAddress common.Address, fromToken common.Address, destToken common.Address, amount *big.Int, minReturn *big.Int, flags *big.Int, dataTx []byte) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.Swap(&_IHandlerReserve.TransactOpts, oneSplitAddress, fromToken, destToken, amount, minReturn, flags, dataTx)
}

// SwapMulti is a paid mutator transaction binding the contract method 0x2214e13b.
//
// Solidity: function swapMulti(address oneSplitAddress, address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx) returns(uint256 returnAmount)
func (_IHandlerReserve *IHandlerReserveTransactor) SwapMulti(opts *bind.TransactOpts, oneSplitAddress common.Address, tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "swapMulti", oneSplitAddress, tokens, amount, minReturn, flags, dataTx)
}

// SwapMulti is a paid mutator transaction binding the contract method 0x2214e13b.
//
// Solidity: function swapMulti(address oneSplitAddress, address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx) returns(uint256 returnAmount)
func (_IHandlerReserve *IHandlerReserveSession) SwapMulti(oneSplitAddress common.Address, tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.SwapMulti(&_IHandlerReserve.TransactOpts, oneSplitAddress, tokens, amount, minReturn, flags, dataTx)
}

// SwapMulti is a paid mutator transaction binding the contract method 0x2214e13b.
//
// Solidity: function swapMulti(address oneSplitAddress, address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx) returns(uint256 returnAmount)
func (_IHandlerReserve *IHandlerReserveTransactorSession) SwapMulti(oneSplitAddress common.Address, tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.SwapMulti(&_IHandlerReserve.TransactOpts, oneSplitAddress, tokens, amount, minReturn, flags, dataTx)
}

// Unstake is a paid mutator transaction binding the contract method 0x60829f8a.
//
// Solidity: function unstake(address unstaker, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) Unstake(opts *bind.TransactOpts, unstaker common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "unstake", unstaker, tokenAddress, amount)
}

// Unstake is a paid mutator transaction binding the contract method 0x60829f8a.
//
// Solidity: function unstake(address unstaker, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) Unstake(unstaker common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.Unstake(&_IHandlerReserve.TransactOpts, unstaker, tokenAddress, amount)
}

// Unstake is a paid mutator transaction binding the contract method 0x60829f8a.
//
// Solidity: function unstake(address unstaker, address tokenAddress, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) Unstake(unstaker common.Address, tokenAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.Unstake(&_IHandlerReserve.TransactOpts, unstaker, tokenAddress, amount)
}

// UnstakeETH is a paid mutator transaction binding the contract method 0xdc965582.
//
// Solidity: function unstakeETH(address unstaker, address tokenAddress, uint256 amount, address WETH) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) UnstakeETH(opts *bind.TransactOpts, unstaker common.Address, tokenAddress common.Address, amount *big.Int, WETH common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "unstakeETH", unstaker, tokenAddress, amount, WETH)
}

// UnstakeETH is a paid mutator transaction binding the contract method 0xdc965582.
//
// Solidity: function unstakeETH(address unstaker, address tokenAddress, uint256 amount, address WETH) returns()
func (_IHandlerReserve *IHandlerReserveSession) UnstakeETH(unstaker common.Address, tokenAddress common.Address, amount *big.Int, WETH common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.UnstakeETH(&_IHandlerReserve.TransactOpts, unstaker, tokenAddress, amount, WETH)
}

// UnstakeETH is a paid mutator transaction binding the contract method 0xdc965582.
//
// Solidity: function unstakeETH(address unstaker, address tokenAddress, uint256 amount, address WETH) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) UnstakeETH(unstaker common.Address, tokenAddress common.Address, amount *big.Int, WETH common.Address) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.UnstakeETH(&_IHandlerReserve.TransactOpts, unstaker, tokenAddress, amount, WETH)
}

// WithdrawWETH is a paid mutator transaction binding the contract method 0x93113b5c.
//
// Solidity: function withdrawWETH(address WETH, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactor) WithdrawWETH(opts *bind.TransactOpts, WETH common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.contract.Transact(opts, "withdrawWETH", WETH, amount)
}

// WithdrawWETH is a paid mutator transaction binding the contract method 0x93113b5c.
//
// Solidity: function withdrawWETH(address WETH, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveSession) WithdrawWETH(WETH common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.WithdrawWETH(&_IHandlerReserve.TransactOpts, WETH, amount)
}

// WithdrawWETH is a paid mutator transaction binding the contract method 0x93113b5c.
//
// Solidity: function withdrawWETH(address WETH, uint256 amount) returns()
func (_IHandlerReserve *IHandlerReserveTransactorSession) WithdrawWETH(WETH common.Address, amount *big.Int) (*types.Transaction, error) {
	return _IHandlerReserve.Contract.WithdrawWETH(&_IHandlerReserve.TransactOpts, WETH, amount)
}
