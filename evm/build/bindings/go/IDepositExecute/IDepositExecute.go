// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IDepositExecute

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

// IDepositExecuteMetaData contains all meta data concerning the IDepositExecute contract.
var IDepositExecuteMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"originChainId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"int64\",\"name\":\"relayerFeePct\",\"type\":\"int64\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"FundsDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"routerAddress\",\"type\":\"bytes\"}],\"name\":\"FundsPaid\",\"type\":\"event\"}]",
}

// IDepositExecuteABI is the input ABI used to generate the binding from.
// Deprecated: Use IDepositExecuteMetaData.ABI instead.
var IDepositExecuteABI = IDepositExecuteMetaData.ABI

// IDepositExecute is an auto generated Go binding around an Ethereum contract.
type IDepositExecute struct {
	IDepositExecuteCaller     // Read-only binding to the contract
	IDepositExecuteTransactor // Write-only binding to the contract
	IDepositExecuteFilterer   // Log filterer for contract events
}

// IDepositExecuteCaller is an auto generated read-only Go binding around an Ethereum contract.
type IDepositExecuteCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IDepositExecuteTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IDepositExecuteTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IDepositExecuteFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IDepositExecuteFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IDepositExecuteSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IDepositExecuteSession struct {
	Contract     *IDepositExecute  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IDepositExecuteCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IDepositExecuteCallerSession struct {
	Contract *IDepositExecuteCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// IDepositExecuteTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IDepositExecuteTransactorSession struct {
	Contract     *IDepositExecuteTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// IDepositExecuteRaw is an auto generated low-level Go binding around an Ethereum contract.
type IDepositExecuteRaw struct {
	Contract *IDepositExecute // Generic contract binding to access the raw methods on
}

// IDepositExecuteCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IDepositExecuteCallerRaw struct {
	Contract *IDepositExecuteCaller // Generic read-only contract binding to access the raw methods on
}

// IDepositExecuteTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IDepositExecuteTransactorRaw struct {
	Contract *IDepositExecuteTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIDepositExecute creates a new instance of IDepositExecute, bound to a specific deployed contract.
func NewIDepositExecute(address common.Address, backend bind.ContractBackend) (*IDepositExecute, error) {
	contract, err := bindIDepositExecute(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IDepositExecute{IDepositExecuteCaller: IDepositExecuteCaller{contract: contract}, IDepositExecuteTransactor: IDepositExecuteTransactor{contract: contract}, IDepositExecuteFilterer: IDepositExecuteFilterer{contract: contract}}, nil
}

// NewIDepositExecuteCaller creates a new read-only instance of IDepositExecute, bound to a specific deployed contract.
func NewIDepositExecuteCaller(address common.Address, caller bind.ContractCaller) (*IDepositExecuteCaller, error) {
	contract, err := bindIDepositExecute(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IDepositExecuteCaller{contract: contract}, nil
}

// NewIDepositExecuteTransactor creates a new write-only instance of IDepositExecute, bound to a specific deployed contract.
func NewIDepositExecuteTransactor(address common.Address, transactor bind.ContractTransactor) (*IDepositExecuteTransactor, error) {
	contract, err := bindIDepositExecute(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IDepositExecuteTransactor{contract: contract}, nil
}

// NewIDepositExecuteFilterer creates a new log filterer instance of IDepositExecute, bound to a specific deployed contract.
func NewIDepositExecuteFilterer(address common.Address, filterer bind.ContractFilterer) (*IDepositExecuteFilterer, error) {
	contract, err := bindIDepositExecute(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IDepositExecuteFilterer{contract: contract}, nil
}

// bindIDepositExecute binds a generic wrapper to an already deployed contract.
func bindIDepositExecute(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IDepositExecuteMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IDepositExecute *IDepositExecuteRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IDepositExecute.Contract.IDepositExecuteCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IDepositExecute *IDepositExecuteRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IDepositExecute.Contract.IDepositExecuteTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IDepositExecute *IDepositExecuteRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IDepositExecute.Contract.IDepositExecuteTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IDepositExecute *IDepositExecuteCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IDepositExecute.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IDepositExecute *IDepositExecuteTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IDepositExecute.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IDepositExecute *IDepositExecuteTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IDepositExecute.Contract.contract.Transact(opts, method, params...)
}

// IDepositExecuteFundsDepositedIterator is returned from FilterFundsDeposited and is used to iterate over the raw logs and unpacked data for FundsDeposited events raised by the IDepositExecute contract.
type IDepositExecuteFundsDepositedIterator struct {
	Event *IDepositExecuteFundsDeposited // Event containing the contract specifics and raw log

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
func (it *IDepositExecuteFundsDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IDepositExecuteFundsDeposited)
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
		it.Event = new(IDepositExecuteFundsDeposited)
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
func (it *IDepositExecuteFundsDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IDepositExecuteFundsDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IDepositExecuteFundsDeposited represents a FundsDeposited event raised by the IDepositExecute contract.
type IDepositExecuteFundsDeposited struct {
	Amount           *big.Int
	OriginChainId    *big.Int
	DestChainIdBytes [32]byte
	RelayerFeePct    int64
	DepositId        *big.Int
	SrcToken         common.Address
	Recipient        []byte
	Depositor        common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFundsDeposited is a free log retrieval operation binding the contract event 0x99f98099e0db79801cb9821f6ccfd8ea7abdd2ee8ae98f397a66bb0b48192d3c.
//
// Solidity: event FundsDeposited(uint256 amount, uint256 originChainId, bytes32 destChainIdBytes, int64 relayerFeePct, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_IDepositExecute *IDepositExecuteFilterer) FilterFundsDeposited(opts *bind.FilterOpts) (*IDepositExecuteFundsDepositedIterator, error) {

	logs, sub, err := _IDepositExecute.contract.FilterLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return &IDepositExecuteFundsDepositedIterator{contract: _IDepositExecute.contract, event: "FundsDeposited", logs: logs, sub: sub}, nil
}

// WatchFundsDeposited is a free log subscription operation binding the contract event 0x99f98099e0db79801cb9821f6ccfd8ea7abdd2ee8ae98f397a66bb0b48192d3c.
//
// Solidity: event FundsDeposited(uint256 amount, uint256 originChainId, bytes32 destChainIdBytes, int64 relayerFeePct, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_IDepositExecute *IDepositExecuteFilterer) WatchFundsDeposited(opts *bind.WatchOpts, sink chan<- *IDepositExecuteFundsDeposited) (event.Subscription, error) {

	logs, sub, err := _IDepositExecute.contract.WatchLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IDepositExecuteFundsDeposited)
				if err := _IDepositExecute.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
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

// ParseFundsDeposited is a log parse operation binding the contract event 0x99f98099e0db79801cb9821f6ccfd8ea7abdd2ee8ae98f397a66bb0b48192d3c.
//
// Solidity: event FundsDeposited(uint256 amount, uint256 originChainId, bytes32 destChainIdBytes, int64 relayerFeePct, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_IDepositExecute *IDepositExecuteFilterer) ParseFundsDeposited(log types.Log) (*IDepositExecuteFundsDeposited, error) {
	event := new(IDepositExecuteFundsDeposited)
	if err := _IDepositExecute.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IDepositExecuteFundsPaidIterator is returned from FilterFundsPaid and is used to iterate over the raw logs and unpacked data for FundsPaid events raised by the IDepositExecute contract.
type IDepositExecuteFundsPaidIterator struct {
	Event *IDepositExecuteFundsPaid // Event containing the contract specifics and raw log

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
func (it *IDepositExecuteFundsPaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IDepositExecuteFundsPaid)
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
		it.Event = new(IDepositExecuteFundsPaid)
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
func (it *IDepositExecuteFundsPaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IDepositExecuteFundsPaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IDepositExecuteFundsPaid represents a FundsPaid event raised by the IDepositExecute contract.
type IDepositExecuteFundsPaid struct {
	MessageHash   [32]byte
	Forwarder     common.Address
	ChainId       *big.Int
	Nonce         *big.Int
	RouterAddress []byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFundsPaid is a free log retrieval operation binding the contract event 0x91a2a988bb33c9f166372a73e2280950340fb0f04c64f58b7addfcfd660f99e1.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 chainId, uint256 nonce, bytes routerAddress)
func (_IDepositExecute *IDepositExecuteFilterer) FilterFundsPaid(opts *bind.FilterOpts) (*IDepositExecuteFundsPaidIterator, error) {

	logs, sub, err := _IDepositExecute.contract.FilterLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return &IDepositExecuteFundsPaidIterator{contract: _IDepositExecute.contract, event: "FundsPaid", logs: logs, sub: sub}, nil
}

// WatchFundsPaid is a free log subscription operation binding the contract event 0x91a2a988bb33c9f166372a73e2280950340fb0f04c64f58b7addfcfd660f99e1.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 chainId, uint256 nonce, bytes routerAddress)
func (_IDepositExecute *IDepositExecuteFilterer) WatchFundsPaid(opts *bind.WatchOpts, sink chan<- *IDepositExecuteFundsPaid) (event.Subscription, error) {

	logs, sub, err := _IDepositExecute.contract.WatchLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IDepositExecuteFundsPaid)
				if err := _IDepositExecute.contract.UnpackLog(event, "FundsPaid", log); err != nil {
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

// ParseFundsPaid is a log parse operation binding the contract event 0x91a2a988bb33c9f166372a73e2280950340fb0f04c64f58b7addfcfd660f99e1.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 chainId, uint256 nonce, bytes routerAddress)
func (_IDepositExecute *IDepositExecuteFilterer) ParseFundsPaid(log types.Log) (*IDepositExecuteFundsPaid, error) {
	event := new(IDepositExecuteFundsPaid)
	if err := _IDepositExecute.contract.UnpackLog(event, "FundsPaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
