// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package TokenMigration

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

// TokenMigrationMetaData contains all meta data concerning the TokenMigration contract.
var TokenMigrationMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"oldToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"newToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_multiplier\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"NEW_TOKEN\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"OLD_TOKEN\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deposit\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"divider\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"mutiplier\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"contractIERC20\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawNativeToken\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"addresspayable\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false}]",
	Bin: "0x60c06040523480156200001157600080fd5b506040516200149938038062001499833981016040819052620000349162000124565b6001805560028190556001600160a01b03808416608052821660a0526200005d60003362000066565b50505062000165565b6000828152602081815260408083206001600160a01b038516845290915290205460ff1662000103576000828152602081815260408083206001600160a01b03851684529091529020805460ff19166001179055620000c23390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45b5050565b80516001600160a01b03811681146200011f57600080fd5b919050565b6000806000606084860312156200013a57600080fd5b620001458462000107565b9250620001556020850162000107565b9150604084015190509250925092565b60805160a05161130062000199600039600081816101620152610592015260008181610262015261055001526113006000f3fe608060405234801561001057600080fd5b50600436106100ea5760003560e01c806369328dec1161008c578063b6b55f2511610066578063b6b55f2514610237578063d547741f1461024a578063f37914771461025d578063f559963d1461028457600080fd5b806369328dec146101d857806391d14854146101eb578063a217fddf1461022f57600080fd5b8063359b6cab116100c8578063359b6cab1461015d57806336568abe146101a9578063378efa37146101bc57806346431cb3146101c557600080fd5b806301ffc9a7146100ef578063248a9ca3146101175780632f2ff15d14610148575b600080fd5b6101026100fd366004610f80565b61028d565b60405190151581526020015b60405180910390f35b61013a610125366004610fc2565b60009081526020819052604090206001015490565b60405190815260200161010e565b61015b610156366004610ffd565b610326565b005b6101847f000000000000000000000000000000000000000000000000000000000000000081565b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200161010e565b61015b6101b7366004610ffd565b610350565b61013a61271081565b61015b6101d3366004610ffd565b610408565b61015b6101e636600461102d565b6104e3565b6101026101f9366004610ffd565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b61013a600081565b61015b610245366004610fc2565b61050f565b61015b610258366004610ffd565b6105c6565b6101847f000000000000000000000000000000000000000000000000000000000000000081565b61013a60025481565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b00000000000000000000000000000000000000000000000000000000148061032057507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b600082815260208190526040902060010154610341816105eb565b61034b83836105f5565b505050565b73ffffffffffffffffffffffffffffffffffffffff811633146103fa576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b61040482826106e5565b5050565b6000610413816105eb565b60008273ffffffffffffffffffffffffffffffffffffffff168460405160006040518083038185875af1925050503d806000811461046d576040519150601f19603f3d011682016040523d82523d6000602084013e610472565b606091505b50509050806104dd576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601260248201527f5472616e73616374696f6e206661696c6564000000000000000000000000000060448201526064016103f1565b50505050565b60006104ee816105eb565b6104dd73ffffffffffffffffffffffffffffffffffffffff8516838561079c565b610517610870565b60006127106002548361052a919061109e565b61053491906110b5565b905061057873ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000163330856108e3565b6105b973ffffffffffffffffffffffffffffffffffffffff7f000000000000000000000000000000000000000000000000000000000000000016338361079c565b506105c360018055565b50565b6000828152602081905260409020600101546105e1816105eb565b61034b83836106e5565b6105c38133610941565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166104045760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556106873390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16156104045760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b60405173ffffffffffffffffffffffffffffffffffffffff831660248201526044810182905261034b9084907fa9059cbb00000000000000000000000000000000000000000000000000000000906064015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff00000000000000000000000000000000000000000000000000000000909316929092179091526109f9565b6002600154036108dc576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c0060448201526064016103f1565b6002600155565b60405173ffffffffffffffffffffffffffffffffffffffff808516602483015283166044820152606481018290526104dd9085907f23b872dd00000000000000000000000000000000000000000000000000000000906084016107ee565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166104045761097f81610b08565b61098a836020610b27565b60405160200161099b929190611114565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a00000000000000000000000000000000000000000000000000000000082526103f191600401611195565b6000610a5b826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff16610d719092919063ffffffff16565b9050805160001480610a7c575080806020019051810190610a7c91906111e6565b61034b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f7420737563636565640000000000000000000000000000000000000000000060648201526084016103f1565b606061032073ffffffffffffffffffffffffffffffffffffffff831660145b60606000610b3683600261109e565b610b41906002611208565b67ffffffffffffffff811115610b5957610b5961121b565b6040519080825280601f01601f191660200182016040528015610b83576020820181803683370190505b5090507f300000000000000000000000000000000000000000000000000000000000000081600081518110610bba57610bba61124a565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f780000000000000000000000000000000000000000000000000000000000000081600181518110610c1d57610c1d61124a565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053506000610c5984600261109e565b610c64906001611208565b90505b6001811115610d01577f303132333435363738396162636465660000000000000000000000000000000085600f1660108110610ca557610ca561124a565b1a60f81b828281518110610cbb57610cbb61124a565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c93610cfa81611279565b9050610c67565b508315610d6a576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e7460448201526064016103f1565b9392505050565b6060610d808484600085610d88565b949350505050565b606082471015610e1a576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c000000000000000000000000000000000000000000000000000060648201526084016103f1565b6000808673ffffffffffffffffffffffffffffffffffffffff168587604051610e4391906112ae565b60006040518083038185875af1925050503d8060008114610e80576040519150601f19603f3d011682016040523d82523d6000602084013e610e85565b606091505b5091509150610e9687838387610ea1565b979650505050505050565b60608315610f37578251600003610f305773ffffffffffffffffffffffffffffffffffffffff85163b610f30576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e747261637400000060448201526064016103f1565b5081610d80565b610d808383815115610f4c5781518083602001fd5b806040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016103f19190611195565b600060208284031215610f9257600080fd5b81357fffffffff0000000000000000000000000000000000000000000000000000000081168114610d6a57600080fd5b600060208284031215610fd457600080fd5b5035919050565b73ffffffffffffffffffffffffffffffffffffffff811681146105c357600080fd5b6000806040838503121561101057600080fd5b82359150602083013561102281610fdb565b809150509250929050565b60008060006060848603121561104257600080fd5b833561104d81610fdb565b925060208401359150604084013561106481610fdb565b809150509250925092565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b80820281158282048414176103205761032061106f565b6000826110eb577f4e487b7100000000000000000000000000000000000000000000000000000000600052601260045260246000fd5b500490565b60005b8381101561110b5781810151838201526020016110f3565b50506000910152565b7f416363657373436f6e74726f6c3a206163636f756e742000000000000000000081526000835161114c8160178501602088016110f0565b7f206973206d697373696e6720726f6c652000000000000000000000000000000060179184019182015283516111898160288401602088016110f0565b01602801949350505050565b60208152600082518060208401526111b48160408501602087016110f0565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169190910160400192915050565b6000602082840312156111f857600080fd5b81518015158114610d6a57600080fd5b808201808211156103205761032061106f565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b6000816112885761128861106f565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0190565b600082516112c08184602087016110f0565b919091019291505056fea264697066735822122099e16071fe7aa704fb39828fbf0bce240c2d01db31de3cb8c55fefa24c08518c64736f6c63430008140033",
}

// TokenMigrationABI is the input ABI used to generate the binding from.
// Deprecated: Use TokenMigrationMetaData.ABI instead.
var TokenMigrationABI = TokenMigrationMetaData.ABI

// TokenMigrationBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use TokenMigrationMetaData.Bin instead.
var TokenMigrationBin = TokenMigrationMetaData.Bin

// DeployTokenMigration deploys a new Ethereum contract, binding an instance of TokenMigration to it.
func DeployTokenMigration(auth *bind.TransactOpts, backend bind.ContractBackend, oldToken common.Address, newToken common.Address, _multiplier *big.Int) (common.Address, *types.Transaction, *TokenMigration, error) {
	parsed, err := TokenMigrationMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(TokenMigrationBin), backend, oldToken, newToken, _multiplier)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &TokenMigration{TokenMigrationCaller: TokenMigrationCaller{contract: contract}, TokenMigrationTransactor: TokenMigrationTransactor{contract: contract}, TokenMigrationFilterer: TokenMigrationFilterer{contract: contract}}, nil
}

// TokenMigration is an auto generated Go binding around an Ethereum contract.
type TokenMigration struct {
	TokenMigrationCaller     // Read-only binding to the contract
	TokenMigrationTransactor // Write-only binding to the contract
	TokenMigrationFilterer   // Log filterer for contract events
}

// TokenMigrationCaller is an auto generated read-only Go binding around an Ethereum contract.
type TokenMigrationCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TokenMigrationTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TokenMigrationTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TokenMigrationFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TokenMigrationFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TokenMigrationSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TokenMigrationSession struct {
	Contract     *TokenMigration   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TokenMigrationCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TokenMigrationCallerSession struct {
	Contract *TokenMigrationCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// TokenMigrationTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TokenMigrationTransactorSession struct {
	Contract     *TokenMigrationTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// TokenMigrationRaw is an auto generated low-level Go binding around an Ethereum contract.
type TokenMigrationRaw struct {
	Contract *TokenMigration // Generic contract binding to access the raw methods on
}

// TokenMigrationCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TokenMigrationCallerRaw struct {
	Contract *TokenMigrationCaller // Generic read-only contract binding to access the raw methods on
}

// TokenMigrationTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TokenMigrationTransactorRaw struct {
	Contract *TokenMigrationTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTokenMigration creates a new instance of TokenMigration, bound to a specific deployed contract.
func NewTokenMigration(address common.Address, backend bind.ContractBackend) (*TokenMigration, error) {
	contract, err := bindTokenMigration(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TokenMigration{TokenMigrationCaller: TokenMigrationCaller{contract: contract}, TokenMigrationTransactor: TokenMigrationTransactor{contract: contract}, TokenMigrationFilterer: TokenMigrationFilterer{contract: contract}}, nil
}

// NewTokenMigrationCaller creates a new read-only instance of TokenMigration, bound to a specific deployed contract.
func NewTokenMigrationCaller(address common.Address, caller bind.ContractCaller) (*TokenMigrationCaller, error) {
	contract, err := bindTokenMigration(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TokenMigrationCaller{contract: contract}, nil
}

// NewTokenMigrationTransactor creates a new write-only instance of TokenMigration, bound to a specific deployed contract.
func NewTokenMigrationTransactor(address common.Address, transactor bind.ContractTransactor) (*TokenMigrationTransactor, error) {
	contract, err := bindTokenMigration(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TokenMigrationTransactor{contract: contract}, nil
}

// NewTokenMigrationFilterer creates a new log filterer instance of TokenMigration, bound to a specific deployed contract.
func NewTokenMigrationFilterer(address common.Address, filterer bind.ContractFilterer) (*TokenMigrationFilterer, error) {
	contract, err := bindTokenMigration(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TokenMigrationFilterer{contract: contract}, nil
}

// bindTokenMigration binds a generic wrapper to an already deployed contract.
func bindTokenMigration(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TokenMigrationMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TokenMigration *TokenMigrationRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TokenMigration.Contract.TokenMigrationCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TokenMigration *TokenMigrationRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TokenMigration.Contract.TokenMigrationTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TokenMigration *TokenMigrationRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TokenMigration.Contract.TokenMigrationTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TokenMigration *TokenMigrationCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TokenMigration.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TokenMigration *TokenMigrationTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TokenMigration.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TokenMigration *TokenMigrationTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TokenMigration.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_TokenMigration *TokenMigrationCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _TokenMigration.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_TokenMigration *TokenMigrationSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _TokenMigration.Contract.DEFAULTADMINROLE(&_TokenMigration.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_TokenMigration *TokenMigrationCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _TokenMigration.Contract.DEFAULTADMINROLE(&_TokenMigration.CallOpts)
}

// NEWTOKEN is a free data retrieval call binding the contract method 0x359b6cab.
//
// Solidity: function NEW_TOKEN() view returns(address)
func (_TokenMigration *TokenMigrationCaller) NEWTOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TokenMigration.contract.Call(opts, &out, "NEW_TOKEN")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NEWTOKEN is a free data retrieval call binding the contract method 0x359b6cab.
//
// Solidity: function NEW_TOKEN() view returns(address)
func (_TokenMigration *TokenMigrationSession) NEWTOKEN() (common.Address, error) {
	return _TokenMigration.Contract.NEWTOKEN(&_TokenMigration.CallOpts)
}

// NEWTOKEN is a free data retrieval call binding the contract method 0x359b6cab.
//
// Solidity: function NEW_TOKEN() view returns(address)
func (_TokenMigration *TokenMigrationCallerSession) NEWTOKEN() (common.Address, error) {
	return _TokenMigration.Contract.NEWTOKEN(&_TokenMigration.CallOpts)
}

// OLDTOKEN is a free data retrieval call binding the contract method 0xf3791477.
//
// Solidity: function OLD_TOKEN() view returns(address)
func (_TokenMigration *TokenMigrationCaller) OLDTOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TokenMigration.contract.Call(opts, &out, "OLD_TOKEN")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OLDTOKEN is a free data retrieval call binding the contract method 0xf3791477.
//
// Solidity: function OLD_TOKEN() view returns(address)
func (_TokenMigration *TokenMigrationSession) OLDTOKEN() (common.Address, error) {
	return _TokenMigration.Contract.OLDTOKEN(&_TokenMigration.CallOpts)
}

// OLDTOKEN is a free data retrieval call binding the contract method 0xf3791477.
//
// Solidity: function OLD_TOKEN() view returns(address)
func (_TokenMigration *TokenMigrationCallerSession) OLDTOKEN() (common.Address, error) {
	return _TokenMigration.Contract.OLDTOKEN(&_TokenMigration.CallOpts)
}

// Divider is a free data retrieval call binding the contract method 0x378efa37.
//
// Solidity: function divider() view returns(uint256)
func (_TokenMigration *TokenMigrationCaller) Divider(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TokenMigration.contract.Call(opts, &out, "divider")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Divider is a free data retrieval call binding the contract method 0x378efa37.
//
// Solidity: function divider() view returns(uint256)
func (_TokenMigration *TokenMigrationSession) Divider() (*big.Int, error) {
	return _TokenMigration.Contract.Divider(&_TokenMigration.CallOpts)
}

// Divider is a free data retrieval call binding the contract method 0x378efa37.
//
// Solidity: function divider() view returns(uint256)
func (_TokenMigration *TokenMigrationCallerSession) Divider() (*big.Int, error) {
	return _TokenMigration.Contract.Divider(&_TokenMigration.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_TokenMigration *TokenMigrationCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _TokenMigration.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_TokenMigration *TokenMigrationSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _TokenMigration.Contract.GetRoleAdmin(&_TokenMigration.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_TokenMigration *TokenMigrationCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _TokenMigration.Contract.GetRoleAdmin(&_TokenMigration.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_TokenMigration *TokenMigrationCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _TokenMigration.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_TokenMigration *TokenMigrationSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _TokenMigration.Contract.HasRole(&_TokenMigration.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_TokenMigration *TokenMigrationCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _TokenMigration.Contract.HasRole(&_TokenMigration.CallOpts, role, account)
}

// Mutiplier is a free data retrieval call binding the contract method 0xf559963d.
//
// Solidity: function mutiplier() view returns(uint256)
func (_TokenMigration *TokenMigrationCaller) Mutiplier(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TokenMigration.contract.Call(opts, &out, "mutiplier")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Mutiplier is a free data retrieval call binding the contract method 0xf559963d.
//
// Solidity: function mutiplier() view returns(uint256)
func (_TokenMigration *TokenMigrationSession) Mutiplier() (*big.Int, error) {
	return _TokenMigration.Contract.Mutiplier(&_TokenMigration.CallOpts)
}

// Mutiplier is a free data retrieval call binding the contract method 0xf559963d.
//
// Solidity: function mutiplier() view returns(uint256)
func (_TokenMigration *TokenMigrationCallerSession) Mutiplier() (*big.Int, error) {
	return _TokenMigration.Contract.Mutiplier(&_TokenMigration.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_TokenMigration *TokenMigrationCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _TokenMigration.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_TokenMigration *TokenMigrationSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _TokenMigration.Contract.SupportsInterface(&_TokenMigration.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_TokenMigration *TokenMigrationCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _TokenMigration.Contract.SupportsInterface(&_TokenMigration.CallOpts, interfaceId)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_TokenMigration *TokenMigrationTransactor) Deposit(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _TokenMigration.contract.Transact(opts, "deposit", amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_TokenMigration *TokenMigrationSession) Deposit(amount *big.Int) (*types.Transaction, error) {
	return _TokenMigration.Contract.Deposit(&_TokenMigration.TransactOpts, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_TokenMigration *TokenMigrationTransactorSession) Deposit(amount *big.Int) (*types.Transaction, error) {
	return _TokenMigration.Contract.Deposit(&_TokenMigration.TransactOpts, amount)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.GrantRole(&_TokenMigration.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.GrantRole(&_TokenMigration.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.RenounceRole(&_TokenMigration.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.RenounceRole(&_TokenMigration.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.RevokeRole(&_TokenMigration.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_TokenMigration *TokenMigrationTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.RevokeRole(&_TokenMigration.TransactOpts, role, account)
}

// Withdraw is a paid mutator transaction binding the contract method 0x69328dec.
//
// Solidity: function withdraw(address token, uint256 amount, address recipient) returns()
func (_TokenMigration *TokenMigrationTransactor) Withdraw(opts *bind.TransactOpts, token common.Address, amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _TokenMigration.contract.Transact(opts, "withdraw", token, amount, recipient)
}

// Withdraw is a paid mutator transaction binding the contract method 0x69328dec.
//
// Solidity: function withdraw(address token, uint256 amount, address recipient) returns()
func (_TokenMigration *TokenMigrationSession) Withdraw(token common.Address, amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.Withdraw(&_TokenMigration.TransactOpts, token, amount, recipient)
}

// Withdraw is a paid mutator transaction binding the contract method 0x69328dec.
//
// Solidity: function withdraw(address token, uint256 amount, address recipient) returns()
func (_TokenMigration *TokenMigrationTransactorSession) Withdraw(token common.Address, amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.Withdraw(&_TokenMigration.TransactOpts, token, amount, recipient)
}

// WithdrawNativeToken is a paid mutator transaction binding the contract method 0x46431cb3.
//
// Solidity: function withdrawNativeToken(uint256 amount, address recipient) returns()
func (_TokenMigration *TokenMigrationTransactor) WithdrawNativeToken(opts *bind.TransactOpts, amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _TokenMigration.contract.Transact(opts, "withdrawNativeToken", amount, recipient)
}

// WithdrawNativeToken is a paid mutator transaction binding the contract method 0x46431cb3.
//
// Solidity: function withdrawNativeToken(uint256 amount, address recipient) returns()
func (_TokenMigration *TokenMigrationSession) WithdrawNativeToken(amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.WithdrawNativeToken(&_TokenMigration.TransactOpts, amount, recipient)
}

// WithdrawNativeToken is a paid mutator transaction binding the contract method 0x46431cb3.
//
// Solidity: function withdrawNativeToken(uint256 amount, address recipient) returns()
func (_TokenMigration *TokenMigrationTransactorSession) WithdrawNativeToken(amount *big.Int, recipient common.Address) (*types.Transaction, error) {
	return _TokenMigration.Contract.WithdrawNativeToken(&_TokenMigration.TransactOpts, amount, recipient)
}

// TokenMigrationRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the TokenMigration contract.
type TokenMigrationRoleAdminChangedIterator struct {
	Event *TokenMigrationRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *TokenMigrationRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TokenMigrationRoleAdminChanged)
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
		it.Event = new(TokenMigrationRoleAdminChanged)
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
func (it *TokenMigrationRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TokenMigrationRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TokenMigrationRoleAdminChanged represents a RoleAdminChanged event raised by the TokenMigration contract.
type TokenMigrationRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_TokenMigration *TokenMigrationFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*TokenMigrationRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _TokenMigration.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &TokenMigrationRoleAdminChangedIterator{contract: _TokenMigration.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_TokenMigration *TokenMigrationFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *TokenMigrationRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _TokenMigration.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TokenMigrationRoleAdminChanged)
				if err := _TokenMigration.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_TokenMigration *TokenMigrationFilterer) ParseRoleAdminChanged(log types.Log) (*TokenMigrationRoleAdminChanged, error) {
	event := new(TokenMigrationRoleAdminChanged)
	if err := _TokenMigration.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TokenMigrationRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the TokenMigration contract.
type TokenMigrationRoleGrantedIterator struct {
	Event *TokenMigrationRoleGranted // Event containing the contract specifics and raw log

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
func (it *TokenMigrationRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TokenMigrationRoleGranted)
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
		it.Event = new(TokenMigrationRoleGranted)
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
func (it *TokenMigrationRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TokenMigrationRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TokenMigrationRoleGranted represents a RoleGranted event raised by the TokenMigration contract.
type TokenMigrationRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_TokenMigration *TokenMigrationFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*TokenMigrationRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TokenMigration.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &TokenMigrationRoleGrantedIterator{contract: _TokenMigration.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_TokenMigration *TokenMigrationFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *TokenMigrationRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TokenMigration.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TokenMigrationRoleGranted)
				if err := _TokenMigration.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_TokenMigration *TokenMigrationFilterer) ParseRoleGranted(log types.Log) (*TokenMigrationRoleGranted, error) {
	event := new(TokenMigrationRoleGranted)
	if err := _TokenMigration.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TokenMigrationRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the TokenMigration contract.
type TokenMigrationRoleRevokedIterator struct {
	Event *TokenMigrationRoleRevoked // Event containing the contract specifics and raw log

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
func (it *TokenMigrationRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TokenMigrationRoleRevoked)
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
		it.Event = new(TokenMigrationRoleRevoked)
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
func (it *TokenMigrationRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TokenMigrationRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TokenMigrationRoleRevoked represents a RoleRevoked event raised by the TokenMigration contract.
type TokenMigrationRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_TokenMigration *TokenMigrationFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*TokenMigrationRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TokenMigration.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &TokenMigrationRoleRevokedIterator{contract: _TokenMigration.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_TokenMigration *TokenMigrationFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *TokenMigrationRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TokenMigration.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TokenMigrationRoleRevoked)
				if err := _TokenMigration.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_TokenMigration *TokenMigrationFilterer) ParseRoleRevoked(log types.Log) (*TokenMigrationRoleRevoked, error) {
	event := new(TokenMigrationRoleRevoked)
	if err := _TokenMigration.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
