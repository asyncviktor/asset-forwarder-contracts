// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package IVoyager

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

// IVoyagerMetaData contains all meta data concerning the IVoyager contract.
var IVoyagerMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"eventNonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"initiatewithdrawal\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"DepositInfoUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"FundsDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"message\",\"type\":\"bytes\"}],\"name\":\"FundsDepositedWithMessage\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"}],\"name\":\"FundsPaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"forwarderRouterAddress\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"execFlag\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"execData\",\"type\":\"bytes\"}],\"name\":\"FundsPaidWithMessage\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"usdcNonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"USDCDeposited\",\"type\":\"event\"}]",
}

// IVoyagerABI is the input ABI used to generate the binding from.
// Deprecated: Use IVoyagerMetaData.ABI instead.
var IVoyagerABI = IVoyagerMetaData.ABI

// IVoyager is an auto generated Go binding around an Ethereum contract.
type IVoyager struct {
	IVoyagerCaller     // Read-only binding to the contract
	IVoyagerTransactor // Write-only binding to the contract
	IVoyagerFilterer   // Log filterer for contract events
}

// IVoyagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type IVoyagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IVoyagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IVoyagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IVoyagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IVoyagerSession struct {
	Contract     *IVoyager         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IVoyagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IVoyagerCallerSession struct {
	Contract *IVoyagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// IVoyagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IVoyagerTransactorSession struct {
	Contract     *IVoyagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// IVoyagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type IVoyagerRaw struct {
	Contract *IVoyager // Generic contract binding to access the raw methods on
}

// IVoyagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IVoyagerCallerRaw struct {
	Contract *IVoyagerCaller // Generic read-only contract binding to access the raw methods on
}

// IVoyagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IVoyagerTransactorRaw struct {
	Contract *IVoyagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIVoyager creates a new instance of IVoyager, bound to a specific deployed contract.
func NewIVoyager(address common.Address, backend bind.ContractBackend) (*IVoyager, error) {
	contract, err := bindIVoyager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IVoyager{IVoyagerCaller: IVoyagerCaller{contract: contract}, IVoyagerTransactor: IVoyagerTransactor{contract: contract}, IVoyagerFilterer: IVoyagerFilterer{contract: contract}}, nil
}

// NewIVoyagerCaller creates a new read-only instance of IVoyager, bound to a specific deployed contract.
func NewIVoyagerCaller(address common.Address, caller bind.ContractCaller) (*IVoyagerCaller, error) {
	contract, err := bindIVoyager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IVoyagerCaller{contract: contract}, nil
}

// NewIVoyagerTransactor creates a new write-only instance of IVoyager, bound to a specific deployed contract.
func NewIVoyagerTransactor(address common.Address, transactor bind.ContractTransactor) (*IVoyagerTransactor, error) {
	contract, err := bindIVoyager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IVoyagerTransactor{contract: contract}, nil
}

// NewIVoyagerFilterer creates a new log filterer instance of IVoyager, bound to a specific deployed contract.
func NewIVoyagerFilterer(address common.Address, filterer bind.ContractFilterer) (*IVoyagerFilterer, error) {
	contract, err := bindIVoyager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IVoyagerFilterer{contract: contract}, nil
}

// bindIVoyager binds a generic wrapper to an already deployed contract.
func bindIVoyager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IVoyagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IVoyager *IVoyagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IVoyager.Contract.IVoyagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IVoyager *IVoyagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IVoyager.Contract.IVoyagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IVoyager *IVoyagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IVoyager.Contract.IVoyagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IVoyager *IVoyagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IVoyager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IVoyager *IVoyagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IVoyager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IVoyager *IVoyagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IVoyager.Contract.contract.Transact(opts, method, params...)
}

// IVoyagerDepositInfoUpdateIterator is returned from FilterDepositInfoUpdate and is used to iterate over the raw logs and unpacked data for DepositInfoUpdate events raised by the IVoyager contract.
type IVoyagerDepositInfoUpdateIterator struct {
	Event *IVoyagerDepositInfoUpdate // Event containing the contract specifics and raw log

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
func (it *IVoyagerDepositInfoUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IVoyagerDepositInfoUpdate)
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
		it.Event = new(IVoyagerDepositInfoUpdate)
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
func (it *IVoyagerDepositInfoUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IVoyagerDepositInfoUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IVoyagerDepositInfoUpdate represents a DepositInfoUpdate event raised by the IVoyager contract.
type IVoyagerDepositInfoUpdate struct {
	SrcToken           common.Address
	FeeAmount          *big.Int
	DepositId          *big.Int
	EventNonce         *big.Int
	Initiatewithdrawal bool
	Depositor          common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterDepositInfoUpdate is a free log retrieval operation binding the contract event 0x86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal, address depositor)
func (_IVoyager *IVoyagerFilterer) FilterDepositInfoUpdate(opts *bind.FilterOpts) (*IVoyagerDepositInfoUpdateIterator, error) {

	logs, sub, err := _IVoyager.contract.FilterLogs(opts, "DepositInfoUpdate")
	if err != nil {
		return nil, err
	}
	return &IVoyagerDepositInfoUpdateIterator{contract: _IVoyager.contract, event: "DepositInfoUpdate", logs: logs, sub: sub}, nil
}

// WatchDepositInfoUpdate is a free log subscription operation binding the contract event 0x86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal, address depositor)
func (_IVoyager *IVoyagerFilterer) WatchDepositInfoUpdate(opts *bind.WatchOpts, sink chan<- *IVoyagerDepositInfoUpdate) (event.Subscription, error) {

	logs, sub, err := _IVoyager.contract.WatchLogs(opts, "DepositInfoUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IVoyagerDepositInfoUpdate)
				if err := _IVoyager.contract.UnpackLog(event, "DepositInfoUpdate", log); err != nil {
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

// ParseDepositInfoUpdate is a log parse operation binding the contract event 0x86896302632bf6dc8a3ac0ae7ddf17d5a5d5c1ca1aad37b4b920a587c51135b1.
//
// Solidity: event DepositInfoUpdate(address srcToken, uint256 feeAmount, uint256 depositId, uint256 eventNonce, bool initiatewithdrawal, address depositor)
func (_IVoyager *IVoyagerFilterer) ParseDepositInfoUpdate(log types.Log) (*IVoyagerDepositInfoUpdate, error) {
	event := new(IVoyagerDepositInfoUpdate)
	if err := _IVoyager.contract.UnpackLog(event, "DepositInfoUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IVoyagerFundsDepositedIterator is returned from FilterFundsDeposited and is used to iterate over the raw logs and unpacked data for FundsDeposited events raised by the IVoyager contract.
type IVoyagerFundsDepositedIterator struct {
	Event *IVoyagerFundsDeposited // Event containing the contract specifics and raw log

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
func (it *IVoyagerFundsDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IVoyagerFundsDeposited)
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
		it.Event = new(IVoyagerFundsDeposited)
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
func (it *IVoyagerFundsDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IVoyagerFundsDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IVoyagerFundsDeposited represents a FundsDeposited event raised by the IVoyager contract.
type IVoyagerFundsDeposited struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DestAmount       *big.Int
	DepositId        *big.Int
	SrcToken         common.Address
	Recipient        []byte
	Depositor        common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFundsDeposited is a free log retrieval operation binding the contract event 0x3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_IVoyager *IVoyagerFilterer) FilterFundsDeposited(opts *bind.FilterOpts) (*IVoyagerFundsDepositedIterator, error) {

	logs, sub, err := _IVoyager.contract.FilterLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return &IVoyagerFundsDepositedIterator{contract: _IVoyager.contract, event: "FundsDeposited", logs: logs, sub: sub}, nil
}

// WatchFundsDeposited is a free log subscription operation binding the contract event 0x3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_IVoyager *IVoyagerFilterer) WatchFundsDeposited(opts *bind.WatchOpts, sink chan<- *IVoyagerFundsDeposited) (event.Subscription, error) {

	logs, sub, err := _IVoyager.contract.WatchLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IVoyagerFundsDeposited)
				if err := _IVoyager.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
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

// ParseFundsDeposited is a log parse operation binding the contract event 0x3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96.
//
// Solidity: event FundsDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_IVoyager *IVoyagerFilterer) ParseFundsDeposited(log types.Log) (*IVoyagerFundsDeposited, error) {
	event := new(IVoyagerFundsDeposited)
	if err := _IVoyager.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IVoyagerFundsDepositedWithMessageIterator is returned from FilterFundsDepositedWithMessage and is used to iterate over the raw logs and unpacked data for FundsDepositedWithMessage events raised by the IVoyager contract.
type IVoyagerFundsDepositedWithMessageIterator struct {
	Event *IVoyagerFundsDepositedWithMessage // Event containing the contract specifics and raw log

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
func (it *IVoyagerFundsDepositedWithMessageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IVoyagerFundsDepositedWithMessage)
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
		it.Event = new(IVoyagerFundsDepositedWithMessage)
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
func (it *IVoyagerFundsDepositedWithMessageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IVoyagerFundsDepositedWithMessageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IVoyagerFundsDepositedWithMessage represents a FundsDepositedWithMessage event raised by the IVoyager contract.
type IVoyagerFundsDepositedWithMessage struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DestAmount       *big.Int
	DepositId        *big.Int
	SrcToken         common.Address
	Recipient        []byte
	Depositor        common.Address
	Message          []byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterFundsDepositedWithMessage is a free log retrieval operation binding the contract event 0x044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes message)
func (_IVoyager *IVoyagerFilterer) FilterFundsDepositedWithMessage(opts *bind.FilterOpts) (*IVoyagerFundsDepositedWithMessageIterator, error) {

	logs, sub, err := _IVoyager.contract.FilterLogs(opts, "FundsDepositedWithMessage")
	if err != nil {
		return nil, err
	}
	return &IVoyagerFundsDepositedWithMessageIterator{contract: _IVoyager.contract, event: "FundsDepositedWithMessage", logs: logs, sub: sub}, nil
}

// WatchFundsDepositedWithMessage is a free log subscription operation binding the contract event 0x044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes message)
func (_IVoyager *IVoyagerFilterer) WatchFundsDepositedWithMessage(opts *bind.WatchOpts, sink chan<- *IVoyagerFundsDepositedWithMessage) (event.Subscription, error) {

	logs, sub, err := _IVoyager.contract.WatchLogs(opts, "FundsDepositedWithMessage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IVoyagerFundsDepositedWithMessage)
				if err := _IVoyager.contract.UnpackLog(event, "FundsDepositedWithMessage", log); err != nil {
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

// ParseFundsDepositedWithMessage is a log parse operation binding the contract event 0x044a971ec693686f563a7f4fa6bd41865b8527ed74fd636349b607ed7a605b31.
//
// Solidity: event FundsDepositedWithMessage(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor, bytes message)
func (_IVoyager *IVoyagerFilterer) ParseFundsDepositedWithMessage(log types.Log) (*IVoyagerFundsDepositedWithMessage, error) {
	event := new(IVoyagerFundsDepositedWithMessage)
	if err := _IVoyager.contract.UnpackLog(event, "FundsDepositedWithMessage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IVoyagerFundsPaidIterator is returned from FilterFundsPaid and is used to iterate over the raw logs and unpacked data for FundsPaid events raised by the IVoyager contract.
type IVoyagerFundsPaidIterator struct {
	Event *IVoyagerFundsPaid // Event containing the contract specifics and raw log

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
func (it *IVoyagerFundsPaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IVoyagerFundsPaid)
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
		it.Event = new(IVoyagerFundsPaid)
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
func (it *IVoyagerFundsPaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IVoyagerFundsPaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IVoyagerFundsPaid represents a FundsPaid event raised by the IVoyager contract.
type IVoyagerFundsPaid struct {
	MessageHash            [32]byte
	Forwarder              common.Address
	Nonce                  *big.Int
	ForwarderRouterAddress string
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterFundsPaid is a free log retrieval operation binding the contract event 0x99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e4.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress)
func (_IVoyager *IVoyagerFilterer) FilterFundsPaid(opts *bind.FilterOpts) (*IVoyagerFundsPaidIterator, error) {

	logs, sub, err := _IVoyager.contract.FilterLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return &IVoyagerFundsPaidIterator{contract: _IVoyager.contract, event: "FundsPaid", logs: logs, sub: sub}, nil
}

// WatchFundsPaid is a free log subscription operation binding the contract event 0x99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e4.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress)
func (_IVoyager *IVoyagerFilterer) WatchFundsPaid(opts *bind.WatchOpts, sink chan<- *IVoyagerFundsPaid) (event.Subscription, error) {

	logs, sub, err := _IVoyager.contract.WatchLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IVoyagerFundsPaid)
				if err := _IVoyager.contract.UnpackLog(event, "FundsPaid", log); err != nil {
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

// ParseFundsPaid is a log parse operation binding the contract event 0x99daebaa341055a2321e49ba385041ce4f15e6d0e7771d514b2273adb5b777e4.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress)
func (_IVoyager *IVoyagerFilterer) ParseFundsPaid(log types.Log) (*IVoyagerFundsPaid, error) {
	event := new(IVoyagerFundsPaid)
	if err := _IVoyager.contract.UnpackLog(event, "FundsPaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IVoyagerFundsPaidWithMessageIterator is returned from FilterFundsPaidWithMessage and is used to iterate over the raw logs and unpacked data for FundsPaidWithMessage events raised by the IVoyager contract.
type IVoyagerFundsPaidWithMessageIterator struct {
	Event *IVoyagerFundsPaidWithMessage // Event containing the contract specifics and raw log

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
func (it *IVoyagerFundsPaidWithMessageIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IVoyagerFundsPaidWithMessage)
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
		it.Event = new(IVoyagerFundsPaidWithMessage)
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
func (it *IVoyagerFundsPaidWithMessageIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IVoyagerFundsPaidWithMessageIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IVoyagerFundsPaidWithMessage represents a FundsPaidWithMessage event raised by the IVoyager contract.
type IVoyagerFundsPaidWithMessage struct {
	MessageHash            [32]byte
	Forwarder              common.Address
	Nonce                  *big.Int
	ForwarderRouterAddress string
	ExecFlag               bool
	ExecData               []byte
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterFundsPaidWithMessage is a free log retrieval operation binding the contract event 0xf251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress, bool execFlag, bytes execData)
func (_IVoyager *IVoyagerFilterer) FilterFundsPaidWithMessage(opts *bind.FilterOpts) (*IVoyagerFundsPaidWithMessageIterator, error) {

	logs, sub, err := _IVoyager.contract.FilterLogs(opts, "FundsPaidWithMessage")
	if err != nil {
		return nil, err
	}
	return &IVoyagerFundsPaidWithMessageIterator{contract: _IVoyager.contract, event: "FundsPaidWithMessage", logs: logs, sub: sub}, nil
}

// WatchFundsPaidWithMessage is a free log subscription operation binding the contract event 0xf251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress, bool execFlag, bytes execData)
func (_IVoyager *IVoyagerFilterer) WatchFundsPaidWithMessage(opts *bind.WatchOpts, sink chan<- *IVoyagerFundsPaidWithMessage) (event.Subscription, error) {

	logs, sub, err := _IVoyager.contract.WatchLogs(opts, "FundsPaidWithMessage")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IVoyagerFundsPaidWithMessage)
				if err := _IVoyager.contract.UnpackLog(event, "FundsPaidWithMessage", log); err != nil {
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

// ParseFundsPaidWithMessage is a log parse operation binding the contract event 0xf251d041fb033af93773bf480cde3d31ae9b328f7f9708892359f2c3da90a63a.
//
// Solidity: event FundsPaidWithMessage(bytes32 messageHash, address forwarder, uint256 nonce, string forwarderRouterAddress, bool execFlag, bytes execData)
func (_IVoyager *IVoyagerFilterer) ParseFundsPaidWithMessage(log types.Log) (*IVoyagerFundsPaidWithMessage, error) {
	event := new(IVoyagerFundsPaidWithMessage)
	if err := _IVoyager.contract.UnpackLog(event, "FundsPaidWithMessage", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IVoyagerUSDCDepositedIterator is returned from FilterUSDCDeposited and is used to iterate over the raw logs and unpacked data for USDCDeposited events raised by the IVoyager contract.
type IVoyagerUSDCDepositedIterator struct {
	Event *IVoyagerUSDCDeposited // Event containing the contract specifics and raw log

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
func (it *IVoyagerUSDCDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IVoyagerUSDCDeposited)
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
		it.Event = new(IVoyagerUSDCDeposited)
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
func (it *IVoyagerUSDCDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IVoyagerUSDCDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IVoyagerUSDCDeposited represents a USDCDeposited event raised by the IVoyager contract.
type IVoyagerUSDCDeposited struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	DepositId        *big.Int
	UsdcNonce        *big.Int
	SrcToken         common.Address
	Recipient        []byte
	Depositor        common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterUSDCDeposited is a free log retrieval operation binding the contract event 0xe87533be71e5bd88ef3a966dd80df4ea8ab25afc62c631369d6c3e46b45dd6c5.
//
// Solidity: event USDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes recipient, address depositor)
func (_IVoyager *IVoyagerFilterer) FilterUSDCDeposited(opts *bind.FilterOpts) (*IVoyagerUSDCDepositedIterator, error) {

	logs, sub, err := _IVoyager.contract.FilterLogs(opts, "USDCDeposited")
	if err != nil {
		return nil, err
	}
	return &IVoyagerUSDCDepositedIterator{contract: _IVoyager.contract, event: "USDCDeposited", logs: logs, sub: sub}, nil
}

// WatchUSDCDeposited is a free log subscription operation binding the contract event 0xe87533be71e5bd88ef3a966dd80df4ea8ab25afc62c631369d6c3e46b45dd6c5.
//
// Solidity: event USDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes recipient, address depositor)
func (_IVoyager *IVoyagerFilterer) WatchUSDCDeposited(opts *bind.WatchOpts, sink chan<- *IVoyagerUSDCDeposited) (event.Subscription, error) {

	logs, sub, err := _IVoyager.contract.WatchLogs(opts, "USDCDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IVoyagerUSDCDeposited)
				if err := _IVoyager.contract.UnpackLog(event, "USDCDeposited", log); err != nil {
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

// ParseUSDCDeposited is a log parse operation binding the contract event 0xe87533be71e5bd88ef3a966dd80df4ea8ab25afc62c631369d6c3e46b45dd6c5.
//
// Solidity: event USDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 depositId, uint256 usdcNonce, address srcToken, bytes recipient, address depositor)
func (_IVoyager *IVoyagerFilterer) ParseUSDCDeposited(log types.Log) (*IVoyagerUSDCDeposited, error) {
	event := new(IVoyagerUSDCDeposited)
	if err := _IVoyager.contract.UnpackLog(event, "USDCDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
