// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IGateway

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

// IGatewayMetaData contains all meta data concerning the IGateway contract.
var IGatewayMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"currentVersion\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"iSend\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"routeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"routeRecipient\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"destChainId\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"requestMetadata\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"requestPacket\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"setDappMetadata\",\"inputs\":[{\"name\":\"feePayerAddress\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"payable\"}]",
}

// IGatewayABI is the input ABI used to generate the binding from.
// Deprecated: Use IGatewayMetaData.ABI instead.
var IGatewayABI = IGatewayMetaData.ABI

// IGateway is an auto generated Go binding around an Ethereum contract.
type IGateway struct {
	IGatewayCaller     // Read-only binding to the contract
	IGatewayTransactor // Write-only binding to the contract
	IGatewayFilterer   // Log filterer for contract events
}

// IGatewayCaller is an auto generated read-only Go binding around an Ethereum contract.
type IGatewayCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IGatewayTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IGatewayTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IGatewayFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IGatewayFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IGatewaySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IGatewaySession struct {
	Contract     *IGateway         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IGatewayCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IGatewayCallerSession struct {
	Contract *IGatewayCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// IGatewayTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IGatewayTransactorSession struct {
	Contract     *IGatewayTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// IGatewayRaw is an auto generated low-level Go binding around an Ethereum contract.
type IGatewayRaw struct {
	Contract *IGateway // Generic contract binding to access the raw methods on
}

// IGatewayCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IGatewayCallerRaw struct {
	Contract *IGatewayCaller // Generic read-only contract binding to access the raw methods on
}

// IGatewayTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IGatewayTransactorRaw struct {
	Contract *IGatewayTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIGateway creates a new instance of IGateway, bound to a specific deployed contract.
func NewIGateway(address common.Address, backend bind.ContractBackend) (*IGateway, error) {
	contract, err := bindIGateway(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IGateway{IGatewayCaller: IGatewayCaller{contract: contract}, IGatewayTransactor: IGatewayTransactor{contract: contract}, IGatewayFilterer: IGatewayFilterer{contract: contract}}, nil
}

// NewIGatewayCaller creates a new read-only instance of IGateway, bound to a specific deployed contract.
func NewIGatewayCaller(address common.Address, caller bind.ContractCaller) (*IGatewayCaller, error) {
	contract, err := bindIGateway(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IGatewayCaller{contract: contract}, nil
}

// NewIGatewayTransactor creates a new write-only instance of IGateway, bound to a specific deployed contract.
func NewIGatewayTransactor(address common.Address, transactor bind.ContractTransactor) (*IGatewayTransactor, error) {
	contract, err := bindIGateway(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IGatewayTransactor{contract: contract}, nil
}

// NewIGatewayFilterer creates a new log filterer instance of IGateway, bound to a specific deployed contract.
func NewIGatewayFilterer(address common.Address, filterer bind.ContractFilterer) (*IGatewayFilterer, error) {
	contract, err := bindIGateway(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IGatewayFilterer{contract: contract}, nil
}

// bindIGateway binds a generic wrapper to an already deployed contract.
func bindIGateway(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IGatewayMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IGateway *IGatewayRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IGateway.Contract.IGatewayCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IGateway *IGatewayRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IGateway.Contract.IGatewayTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IGateway *IGatewayRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IGateway.Contract.IGatewayTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IGateway *IGatewayCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IGateway.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IGateway *IGatewayTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IGateway.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IGateway *IGatewayTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IGateway.Contract.contract.Transact(opts, method, params...)
}

// CurrentVersion is a free data retrieval call binding the contract method 0x9d888e86.
//
// Solidity: function currentVersion() view returns(uint256)
func (_IGateway *IGatewayCaller) CurrentVersion(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IGateway.contract.Call(opts, &out, "currentVersion")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CurrentVersion is a free data retrieval call binding the contract method 0x9d888e86.
//
// Solidity: function currentVersion() view returns(uint256)
func (_IGateway *IGatewaySession) CurrentVersion() (*big.Int, error) {
	return _IGateway.Contract.CurrentVersion(&_IGateway.CallOpts)
}

// CurrentVersion is a free data retrieval call binding the contract method 0x9d888e86.
//
// Solidity: function currentVersion() view returns(uint256)
func (_IGateway *IGatewayCallerSession) CurrentVersion() (*big.Int, error) {
	return _IGateway.Contract.CurrentVersion(&_IGateway.CallOpts)
}

// ISend is a paid mutator transaction binding the contract method 0x7bed470a.
//
// Solidity: function iSend(uint256 version, uint256 routeAmount, string routeRecipient, string destChainId, bytes requestMetadata, bytes requestPacket) payable returns(uint256)
func (_IGateway *IGatewayTransactor) ISend(opts *bind.TransactOpts, version *big.Int, routeAmount *big.Int, routeRecipient string, destChainId string, requestMetadata []byte, requestPacket []byte) (*types.Transaction, error) {
	return _IGateway.contract.Transact(opts, "iSend", version, routeAmount, routeRecipient, destChainId, requestMetadata, requestPacket)
}

// ISend is a paid mutator transaction binding the contract method 0x7bed470a.
//
// Solidity: function iSend(uint256 version, uint256 routeAmount, string routeRecipient, string destChainId, bytes requestMetadata, bytes requestPacket) payable returns(uint256)
func (_IGateway *IGatewaySession) ISend(version *big.Int, routeAmount *big.Int, routeRecipient string, destChainId string, requestMetadata []byte, requestPacket []byte) (*types.Transaction, error) {
	return _IGateway.Contract.ISend(&_IGateway.TransactOpts, version, routeAmount, routeRecipient, destChainId, requestMetadata, requestPacket)
}

// ISend is a paid mutator transaction binding the contract method 0x7bed470a.
//
// Solidity: function iSend(uint256 version, uint256 routeAmount, string routeRecipient, string destChainId, bytes requestMetadata, bytes requestPacket) payable returns(uint256)
func (_IGateway *IGatewayTransactorSession) ISend(version *big.Int, routeAmount *big.Int, routeRecipient string, destChainId string, requestMetadata []byte, requestPacket []byte) (*types.Transaction, error) {
	return _IGateway.Contract.ISend(&_IGateway.TransactOpts, version, routeAmount, routeRecipient, destChainId, requestMetadata, requestPacket)
}

// SetDappMetadata is a paid mutator transaction binding the contract method 0xef15cbda.
//
// Solidity: function setDappMetadata(string feePayerAddress) payable returns(uint256)
func (_IGateway *IGatewayTransactor) SetDappMetadata(opts *bind.TransactOpts, feePayerAddress string) (*types.Transaction, error) {
	return _IGateway.contract.Transact(opts, "setDappMetadata", feePayerAddress)
}

// SetDappMetadata is a paid mutator transaction binding the contract method 0xef15cbda.
//
// Solidity: function setDappMetadata(string feePayerAddress) payable returns(uint256)
func (_IGateway *IGatewaySession) SetDappMetadata(feePayerAddress string) (*types.Transaction, error) {
	return _IGateway.Contract.SetDappMetadata(&_IGateway.TransactOpts, feePayerAddress)
}

// SetDappMetadata is a paid mutator transaction binding the contract method 0xef15cbda.
//
// Solidity: function setDappMetadata(string feePayerAddress) payable returns(uint256)
func (_IGateway *IGatewayTransactorSession) SetDappMetadata(feePayerAddress string) (*types.Transaction, error) {
	return _IGateway.Contract.SetDappMetadata(&_IGateway.TransactOpts, feePayerAddress)
}
