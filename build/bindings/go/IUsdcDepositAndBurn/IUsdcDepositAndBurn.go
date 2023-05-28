// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IUsdcDepositAndBurn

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

// IUsdcDepositAndBurnDestDetails is an auto generated low-level Go binding around an user-defined struct.
type IUsdcDepositAndBurnDestDetails struct {
	ChainId               string
	UsdcDomainId          uint32
	ReserveHandlerAddress common.Address
	DestCallerAddress     common.Address
}

// IUsdcDepositAndBurnMetaData contains all meta data concerning the IUsdcDepositAndBurn contract.
var IUsdcDepositAndBurnMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositAndBurnUsdc\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"chainId\",\"type\":\"string\"},{\"internalType\":\"uint32\",\"name\":\"usdcDomainId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"reserveHandlerAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"destCallerAddress\",\"type\":\"address\"}],\"internalType\":\"structIUsdcDepositAndBurn.DestDetails[]\",\"name\":\"destDetails\",\"type\":\"tuple[]\"}],\"name\":\"setDestDetails\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IUsdcDepositAndBurnABI is the input ABI used to generate the binding from.
// Deprecated: Use IUsdcDepositAndBurnMetaData.ABI instead.
var IUsdcDepositAndBurnABI = IUsdcDepositAndBurnMetaData.ABI

// IUsdcDepositAndBurn is an auto generated Go binding around an Ethereum contract.
type IUsdcDepositAndBurn struct {
	IUsdcDepositAndBurnCaller     // Read-only binding to the contract
	IUsdcDepositAndBurnTransactor // Write-only binding to the contract
	IUsdcDepositAndBurnFilterer   // Log filterer for contract events
}

// IUsdcDepositAndBurnCaller is an auto generated read-only Go binding around an Ethereum contract.
type IUsdcDepositAndBurnCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IUsdcDepositAndBurnTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IUsdcDepositAndBurnTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IUsdcDepositAndBurnFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IUsdcDepositAndBurnFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IUsdcDepositAndBurnSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IUsdcDepositAndBurnSession struct {
	Contract     *IUsdcDepositAndBurn // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// IUsdcDepositAndBurnCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IUsdcDepositAndBurnCallerSession struct {
	Contract *IUsdcDepositAndBurnCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// IUsdcDepositAndBurnTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IUsdcDepositAndBurnTransactorSession struct {
	Contract     *IUsdcDepositAndBurnTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// IUsdcDepositAndBurnRaw is an auto generated low-level Go binding around an Ethereum contract.
type IUsdcDepositAndBurnRaw struct {
	Contract *IUsdcDepositAndBurn // Generic contract binding to access the raw methods on
}

// IUsdcDepositAndBurnCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IUsdcDepositAndBurnCallerRaw struct {
	Contract *IUsdcDepositAndBurnCaller // Generic read-only contract binding to access the raw methods on
}

// IUsdcDepositAndBurnTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IUsdcDepositAndBurnTransactorRaw struct {
	Contract *IUsdcDepositAndBurnTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIUsdcDepositAndBurn creates a new instance of IUsdcDepositAndBurn, bound to a specific deployed contract.
func NewIUsdcDepositAndBurn(address common.Address, backend bind.ContractBackend) (*IUsdcDepositAndBurn, error) {
	contract, err := bindIUsdcDepositAndBurn(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IUsdcDepositAndBurn{IUsdcDepositAndBurnCaller: IUsdcDepositAndBurnCaller{contract: contract}, IUsdcDepositAndBurnTransactor: IUsdcDepositAndBurnTransactor{contract: contract}, IUsdcDepositAndBurnFilterer: IUsdcDepositAndBurnFilterer{contract: contract}}, nil
}

// NewIUsdcDepositAndBurnCaller creates a new read-only instance of IUsdcDepositAndBurn, bound to a specific deployed contract.
func NewIUsdcDepositAndBurnCaller(address common.Address, caller bind.ContractCaller) (*IUsdcDepositAndBurnCaller, error) {
	contract, err := bindIUsdcDepositAndBurn(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IUsdcDepositAndBurnCaller{contract: contract}, nil
}

// NewIUsdcDepositAndBurnTransactor creates a new write-only instance of IUsdcDepositAndBurn, bound to a specific deployed contract.
func NewIUsdcDepositAndBurnTransactor(address common.Address, transactor bind.ContractTransactor) (*IUsdcDepositAndBurnTransactor, error) {
	contract, err := bindIUsdcDepositAndBurn(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IUsdcDepositAndBurnTransactor{contract: contract}, nil
}

// NewIUsdcDepositAndBurnFilterer creates a new log filterer instance of IUsdcDepositAndBurn, bound to a specific deployed contract.
func NewIUsdcDepositAndBurnFilterer(address common.Address, filterer bind.ContractFilterer) (*IUsdcDepositAndBurnFilterer, error) {
	contract, err := bindIUsdcDepositAndBurn(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IUsdcDepositAndBurnFilterer{contract: contract}, nil
}

// bindIUsdcDepositAndBurn binds a generic wrapper to an already deployed contract.
func bindIUsdcDepositAndBurn(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IUsdcDepositAndBurnMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IUsdcDepositAndBurn.Contract.IUsdcDepositAndBurnCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.Contract.IUsdcDepositAndBurnTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.Contract.IUsdcDepositAndBurnTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IUsdcDepositAndBurn.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.Contract.contract.Transact(opts, method, params...)
}

// DepositAndBurnUsdc is a paid mutator transaction binding the contract method 0x57cb1208.
//
// Solidity: function depositAndBurnUsdc(bytes32 destChainIdBytes, uint256 amount) returns()
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnTransactor) DepositAndBurnUsdc(opts *bind.TransactOpts, destChainIdBytes [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.contract.Transact(opts, "depositAndBurnUsdc", destChainIdBytes, amount)
}

// DepositAndBurnUsdc is a paid mutator transaction binding the contract method 0x57cb1208.
//
// Solidity: function depositAndBurnUsdc(bytes32 destChainIdBytes, uint256 amount) returns()
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnSession) DepositAndBurnUsdc(destChainIdBytes [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.Contract.DepositAndBurnUsdc(&_IUsdcDepositAndBurn.TransactOpts, destChainIdBytes, amount)
}

// DepositAndBurnUsdc is a paid mutator transaction binding the contract method 0x57cb1208.
//
// Solidity: function depositAndBurnUsdc(bytes32 destChainIdBytes, uint256 amount) returns()
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnTransactorSession) DepositAndBurnUsdc(destChainIdBytes [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.Contract.DepositAndBurnUsdc(&_IUsdcDepositAndBurn.TransactOpts, destChainIdBytes, amount)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0xc29f6f8b.
//
// Solidity: function setDestDetails((string,uint32,address,address)[] destDetails) returns()
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnTransactor) SetDestDetails(opts *bind.TransactOpts, destDetails []IUsdcDepositAndBurnDestDetails) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.contract.Transact(opts, "setDestDetails", destDetails)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0xc29f6f8b.
//
// Solidity: function setDestDetails((string,uint32,address,address)[] destDetails) returns()
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnSession) SetDestDetails(destDetails []IUsdcDepositAndBurnDestDetails) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.Contract.SetDestDetails(&_IUsdcDepositAndBurn.TransactOpts, destDetails)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0xc29f6f8b.
//
// Solidity: function setDestDetails((string,uint32,address,address)[] destDetails) returns()
func (_IUsdcDepositAndBurn *IUsdcDepositAndBurnTransactorSession) SetDestDetails(destDetails []IUsdcDepositAndBurnDestDetails) (*types.Transaction, error) {
	return _IUsdcDepositAndBurn.Contract.SetDestDetails(&_IUsdcDepositAndBurn.TransactOpts, destDetails)
}
