// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package Interactor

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

// InteractorMetaData contains all meta data concerning the Interactor contract.
var InteractorMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenSent\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"relayer\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"name\":\"handleVoyagerMessage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b5061041f806100206000396000f3fe608060405234801561001057600080fd5b506004361061002b5760003560e01c8063284853fc14610030575b600080fd5b61004361003e36600461021c565b610045565b005b6000808280602001905181019061005c91906102ef565b915091506000632d1e0c0282604051602401610078919061037c565b6040516020818303038152906040529060e01b6020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff838183161783525050505090506000808473ffffffffffffffffffffffffffffffffffffffff16836040516100e391906103cd565b6000604051808303816000865af19150503d8060008114610120576040519150601f19603f3d011682016040523d82523d6000602084013e610125565b606091505b505050505050505050505050565b73ffffffffffffffffffffffffffffffffffffffff8116811461015557600080fd5b50565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff811182821017156101ce576101ce610158565b604052919050565b600067ffffffffffffffff8211156101f0576101f0610158565b50601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe01660200190565b6000806000806080858703121561023257600080fd5b843561023d81610133565b935060208501359250604085013561025481610133565b9150606085013567ffffffffffffffff81111561027057600080fd5b8501601f8101871361028157600080fd5b803561029461028f826101d6565b610187565b8181528860208385010111156102a957600080fd5b8160208401602083013760006020838301015280935050505092959194509250565b60005b838110156102e65781810151838201526020016102ce565b50506000910152565b6000806040838503121561030257600080fd5b825161030d81610133565b602084015190925067ffffffffffffffff81111561032a57600080fd5b8301601f8101851361033b57600080fd5b805161034961028f826101d6565b81815286602083850101111561035e57600080fd5b61036f8260208301602086016102cb565b8093505050509250929050565b602081526000825180602084015261039b8160408501602087016102cb565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169190910160400192915050565b600082516103df8184602087016102cb565b919091019291505056fea26469706673582212206db59f5de4e4b99062308227ddc7a73a8ad630905a5844b7c072db019384226a64736f6c63430008140033",
}

// InteractorABI is the input ABI used to generate the binding from.
// Deprecated: Use InteractorMetaData.ABI instead.
var InteractorABI = InteractorMetaData.ABI

// InteractorBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use InteractorMetaData.Bin instead.
var InteractorBin = InteractorMetaData.Bin

// DeployInteractor deploys a new Ethereum contract, binding an instance of Interactor to it.
func DeployInteractor(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Interactor, error) {
	parsed, err := InteractorMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(InteractorBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Interactor{InteractorCaller: InteractorCaller{contract: contract}, InteractorTransactor: InteractorTransactor{contract: contract}, InteractorFilterer: InteractorFilterer{contract: contract}}, nil
}

// Interactor is an auto generated Go binding around an Ethereum contract.
type Interactor struct {
	InteractorCaller     // Read-only binding to the contract
	InteractorTransactor // Write-only binding to the contract
	InteractorFilterer   // Log filterer for contract events
}

// InteractorCaller is an auto generated read-only Go binding around an Ethereum contract.
type InteractorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// InteractorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type InteractorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// InteractorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type InteractorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// InteractorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type InteractorSession struct {
	Contract     *Interactor       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// InteractorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type InteractorCallerSession struct {
	Contract *InteractorCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// InteractorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type InteractorTransactorSession struct {
	Contract     *InteractorTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// InteractorRaw is an auto generated low-level Go binding around an Ethereum contract.
type InteractorRaw struct {
	Contract *Interactor // Generic contract binding to access the raw methods on
}

// InteractorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type InteractorCallerRaw struct {
	Contract *InteractorCaller // Generic read-only contract binding to access the raw methods on
}

// InteractorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type InteractorTransactorRaw struct {
	Contract *InteractorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewInteractor creates a new instance of Interactor, bound to a specific deployed contract.
func NewInteractor(address common.Address, backend bind.ContractBackend) (*Interactor, error) {
	contract, err := bindInteractor(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Interactor{InteractorCaller: InteractorCaller{contract: contract}, InteractorTransactor: InteractorTransactor{contract: contract}, InteractorFilterer: InteractorFilterer{contract: contract}}, nil
}

// NewInteractorCaller creates a new read-only instance of Interactor, bound to a specific deployed contract.
func NewInteractorCaller(address common.Address, caller bind.ContractCaller) (*InteractorCaller, error) {
	contract, err := bindInteractor(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &InteractorCaller{contract: contract}, nil
}

// NewInteractorTransactor creates a new write-only instance of Interactor, bound to a specific deployed contract.
func NewInteractorTransactor(address common.Address, transactor bind.ContractTransactor) (*InteractorTransactor, error) {
	contract, err := bindInteractor(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &InteractorTransactor{contract: contract}, nil
}

// NewInteractorFilterer creates a new log filterer instance of Interactor, bound to a specific deployed contract.
func NewInteractorFilterer(address common.Address, filterer bind.ContractFilterer) (*InteractorFilterer, error) {
	contract, err := bindInteractor(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &InteractorFilterer{contract: contract}, nil
}

// bindInteractor binds a generic wrapper to an already deployed contract.
func bindInteractor(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := InteractorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Interactor *InteractorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Interactor.Contract.InteractorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Interactor *InteractorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Interactor.Contract.InteractorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Interactor *InteractorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Interactor.Contract.InteractorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Interactor *InteractorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Interactor.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Interactor *InteractorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Interactor.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Interactor *InteractorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Interactor.Contract.contract.Transact(opts, method, params...)
}

// HandleVoyagerMessage is a paid mutator transaction binding the contract method 0x284853fc.
//
// Solidity: function handleVoyagerMessage(address tokenSent, uint256 amount, address relayer, bytes message) returns()
func (_Interactor *InteractorTransactor) HandleVoyagerMessage(opts *bind.TransactOpts, tokenSent common.Address, amount *big.Int, relayer common.Address, message []byte) (*types.Transaction, error) {
	return _Interactor.contract.Transact(opts, "handleVoyagerMessage", tokenSent, amount, relayer, message)
}

// HandleVoyagerMessage is a paid mutator transaction binding the contract method 0x284853fc.
//
// Solidity: function handleVoyagerMessage(address tokenSent, uint256 amount, address relayer, bytes message) returns()
func (_Interactor *InteractorSession) HandleVoyagerMessage(tokenSent common.Address, amount *big.Int, relayer common.Address, message []byte) (*types.Transaction, error) {
	return _Interactor.Contract.HandleVoyagerMessage(&_Interactor.TransactOpts, tokenSent, amount, relayer, message)
}

// HandleVoyagerMessage is a paid mutator transaction binding the contract method 0x284853fc.
//
// Solidity: function handleVoyagerMessage(address tokenSent, uint256 amount, address relayer, bytes message) returns()
func (_Interactor *InteractorTransactorSession) HandleVoyagerMessage(tokenSent common.Address, amount *big.Int, relayer common.Address, message []byte) (*types.Transaction, error) {
	return _Interactor.Contract.HandleVoyagerMessage(&_Interactor.TransactOpts, tokenSent, amount, relayer, message)
}
