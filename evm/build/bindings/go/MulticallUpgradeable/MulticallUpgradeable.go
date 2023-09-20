// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package MulticallUpgradeable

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

// MulticallUpgradeableMetaData contains all meta data concerning the MulticallUpgradeable contract.
var MulticallUpgradeableMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// MulticallUpgradeableABI is the input ABI used to generate the binding from.
// Deprecated: Use MulticallUpgradeableMetaData.ABI instead.
var MulticallUpgradeableABI = MulticallUpgradeableMetaData.ABI

// MulticallUpgradeable is an auto generated Go binding around an Ethereum contract.
type MulticallUpgradeable struct {
	MulticallUpgradeableCaller     // Read-only binding to the contract
	MulticallUpgradeableTransactor // Write-only binding to the contract
	MulticallUpgradeableFilterer   // Log filterer for contract events
}

// MulticallUpgradeableCaller is an auto generated read-only Go binding around an Ethereum contract.
type MulticallUpgradeableCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MulticallUpgradeableTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MulticallUpgradeableTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MulticallUpgradeableFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MulticallUpgradeableFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MulticallUpgradeableSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MulticallUpgradeableSession struct {
	Contract     *MulticallUpgradeable // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// MulticallUpgradeableCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MulticallUpgradeableCallerSession struct {
	Contract *MulticallUpgradeableCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// MulticallUpgradeableTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MulticallUpgradeableTransactorSession struct {
	Contract     *MulticallUpgradeableTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// MulticallUpgradeableRaw is an auto generated low-level Go binding around an Ethereum contract.
type MulticallUpgradeableRaw struct {
	Contract *MulticallUpgradeable // Generic contract binding to access the raw methods on
}

// MulticallUpgradeableCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MulticallUpgradeableCallerRaw struct {
	Contract *MulticallUpgradeableCaller // Generic read-only contract binding to access the raw methods on
}

// MulticallUpgradeableTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MulticallUpgradeableTransactorRaw struct {
	Contract *MulticallUpgradeableTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMulticallUpgradeable creates a new instance of MulticallUpgradeable, bound to a specific deployed contract.
func NewMulticallUpgradeable(address common.Address, backend bind.ContractBackend) (*MulticallUpgradeable, error) {
	contract, err := bindMulticallUpgradeable(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MulticallUpgradeable{MulticallUpgradeableCaller: MulticallUpgradeableCaller{contract: contract}, MulticallUpgradeableTransactor: MulticallUpgradeableTransactor{contract: contract}, MulticallUpgradeableFilterer: MulticallUpgradeableFilterer{contract: contract}}, nil
}

// NewMulticallUpgradeableCaller creates a new read-only instance of MulticallUpgradeable, bound to a specific deployed contract.
func NewMulticallUpgradeableCaller(address common.Address, caller bind.ContractCaller) (*MulticallUpgradeableCaller, error) {
	contract, err := bindMulticallUpgradeable(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MulticallUpgradeableCaller{contract: contract}, nil
}

// NewMulticallUpgradeableTransactor creates a new write-only instance of MulticallUpgradeable, bound to a specific deployed contract.
func NewMulticallUpgradeableTransactor(address common.Address, transactor bind.ContractTransactor) (*MulticallUpgradeableTransactor, error) {
	contract, err := bindMulticallUpgradeable(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MulticallUpgradeableTransactor{contract: contract}, nil
}

// NewMulticallUpgradeableFilterer creates a new log filterer instance of MulticallUpgradeable, bound to a specific deployed contract.
func NewMulticallUpgradeableFilterer(address common.Address, filterer bind.ContractFilterer) (*MulticallUpgradeableFilterer, error) {
	contract, err := bindMulticallUpgradeable(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MulticallUpgradeableFilterer{contract: contract}, nil
}

// bindMulticallUpgradeable binds a generic wrapper to an already deployed contract.
func bindMulticallUpgradeable(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MulticallUpgradeableMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MulticallUpgradeable *MulticallUpgradeableRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MulticallUpgradeable.Contract.MulticallUpgradeableCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MulticallUpgradeable *MulticallUpgradeableRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MulticallUpgradeable.Contract.MulticallUpgradeableTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MulticallUpgradeable *MulticallUpgradeableRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MulticallUpgradeable.Contract.MulticallUpgradeableTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MulticallUpgradeable *MulticallUpgradeableCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MulticallUpgradeable.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MulticallUpgradeable *MulticallUpgradeableTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MulticallUpgradeable.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MulticallUpgradeable *MulticallUpgradeableTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MulticallUpgradeable.Contract.contract.Transact(opts, method, params...)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_MulticallUpgradeable *MulticallUpgradeableTransactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _MulticallUpgradeable.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_MulticallUpgradeable *MulticallUpgradeableSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _MulticallUpgradeable.Contract.Multicall(&_MulticallUpgradeable.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_MulticallUpgradeable *MulticallUpgradeableTransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _MulticallUpgradeable.Contract.Multicall(&_MulticallUpgradeable.TransactOpts, data)
}

// MulticallUpgradeableInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the MulticallUpgradeable contract.
type MulticallUpgradeableInitializedIterator struct {
	Event *MulticallUpgradeableInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MulticallUpgradeableInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MulticallUpgradeableInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MulticallUpgradeableInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MulticallUpgradeableInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MulticallUpgradeableInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MulticallUpgradeableInitialized represents a Initialized event raised by the MulticallUpgradeable contract.
type MulticallUpgradeableInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MulticallUpgradeable *MulticallUpgradeableFilterer) FilterInitialized(opts *bind.FilterOpts) (*MulticallUpgradeableInitializedIterator, error) {

	logs, sub, err := _MulticallUpgradeable.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &MulticallUpgradeableInitializedIterator{contract: _MulticallUpgradeable.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MulticallUpgradeable *MulticallUpgradeableFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *MulticallUpgradeableInitialized) (event.Subscription, error) {

	logs, sub, err := _MulticallUpgradeable.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MulticallUpgradeableInitialized)
				if err := _MulticallUpgradeable.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MulticallUpgradeable *MulticallUpgradeableFilterer) ParseInitialized(log types.Log) (*MulticallUpgradeableInitialized, error) {
	event := new(MulticallUpgradeableInitialized)
	if err := _MulticallUpgradeable.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
