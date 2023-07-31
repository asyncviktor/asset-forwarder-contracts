// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package Voyager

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

// IVoyagerRelayData is an auto generated low-level Go binding around an user-defined struct.
type IVoyagerRelayData struct {
	Amount        *big.Int
	SrcChainId    [32]byte
	DepositId     *big.Int
	DestToken     common.Address
	Recipient     []byte
	Depositor     []byte
	RouterAddress []byte
}

// VoyagerMetaData contains all meta data concerning the Voyager contract.
var VoyagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wrappedNativeTokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_gatewayContract\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_routerMiddlewareBase\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"_chainId\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidGateway\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRefundData\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRequestSender\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MessageAlreadyExecuted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"widgetId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"FundsDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"}],\"name\":\"FundsPaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_TRANSFER_SIZE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_FEE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSER\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"RESOURCE_SETTER\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"chainId\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositNonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"executeRecord\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gatewayContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"requestSender\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"packet\",\"type\":\"bytes\"},{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"name\":\"iReceive\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"srcChainId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"depositor\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"routerAddress\",\"type\":\"bytes\"}],\"internalType\":\"structIVoyager.RelayData\",\"name\":\"relayData\",\"type\":\"tuple\"}],\"name\":\"iRelay\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"widgetId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"destAmount\",\"type\":\"uint256\"}],\"name\":\"iSend\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"rescue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"routerMiddlewareBase\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"value\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"value2\",\"type\":\"bytes\"}],\"name\":\"update\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_newChainId\",\"type\":\"string\"}],\"name\":\"updateChainId\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wrappedNativeToken\",\"outputs\":[{\"internalType\":\"contractIWETH\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60a06040523480156200001157600080fd5b5060405162002a5e38038062002a5e83398101604081905262000034916200025c565b6001805461ffff19168117905560026200004f8282620003a8565b506001600160a01b03848116608052600480546001600160a01b031916918516919091179055815160208301206003556200008c600033620000ee565b620000b87f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07833620000ee565b620000e47f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c33620000ee565b5050505062000474565b6000828152602081815260408083206001600160a01b038516845290915290205460ff166200018b576000828152602081815260408083206001600160a01b03851684529091529020805460ff191660011790556200014a3390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45b5050565b80516001600160a01b0381168114620001a757600080fd5b919050565b634e487b7160e01b600052604160045260246000fd5b60006001600160401b0380841115620001df57620001df620001ac565b604051601f8501601f19908116603f011681019082821181831017156200020a576200020a620001ac565b816040528093508581528686860111156200022457600080fd5b600092505b858310156200024957828501516020848301015260208301925062000229565b6000602087830101525050509392505050565b600080600080608085870312156200027357600080fd5b6200027e856200018f565b93506200028e602086016200018f565b60408601519093506001600160401b0380821115620002ac57600080fd5b818701915087601f830112620002c157600080fd5b620002d288835160208501620001c2565b93506060870151915080821115620002e957600080fd5b508501601f81018713620002fc57600080fd5b6200030d87825160208401620001c2565b91505092959194509250565b600181811c908216806200032e57607f821691505b6020821081036200034f57634e487b7160e01b600052602260045260246000fd5b50919050565b601f821115620003a357600081815260208120601f850160051c810160208610156200037e5750805b601f850160051c820191505b818110156200039f578281556001016200038a565b5050505b505050565b81516001600160401b03811115620003c457620003c4620001ac565b620003dc81620003d5845462000319565b8462000355565b602080601f831160018114620004145760008415620003fb5750858301515b600019600386901b1c1916600185901b1785556200039f565b600085815260208120601f198616915b82811015620004455788860151825594840194600190910190840162000424565b5085821015620004645787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b6080516125ab620004b3600039600081816101ed01528181610a1701528181610f8a015281816110220152818161150f015261156501526125ab6000f3fe6080604052600436106101a15760003560e01c80639a8a0592116100e1578063d547741f1161008a578063ddd224f111610064578063ddd224f1146104de578063de35f5cb14610501578063eb0cde1d14610517578063fd5ad37c1461054457600080fd5b8063d547741f14610456578063d9dc869414610476578063db618e2a146104aa57600080fd5b8063acad2989116100bb578063acad29891461040d578063c44e947e1461042d578063ccc605a31461044357600080fd5b80639a8a0592146103c3578063a07d4821146103d8578063a217fddf146103f857600080fd5b8063382a907f1161014e57806376c7a3c71161012857806376c7a3c714610326578063839006f21461033d5780638456cb591461035d57806391d148541461037257600080fd5b8063382a907f146102e15780633f4ba83a146102f45780635c975abb1461030957600080fd5b8063248a9ca31161017f578063248a9ca3146102615780632f2ff15d1461029f57806336568abe146102c157600080fd5b806301ffc9a7146101a657806317fcb39b146101db5780631aa6485a14610234575b600080fd5b3480156101b257600080fd5b506101c66101c1366004611a02565b610574565b60405190151581526020015b60405180910390f35b3480156101e757600080fd5b5061020f7f000000000000000000000000000000000000000000000000000000000000000081565b60405173ffffffffffffffffffffffffffffffffffffffff90911681526020016101d2565b34801561024057600080fd5b5061025461024f366004611bd8565b61060d565b6040516101d29190611cdb565b34801561026d57600080fd5b5061029161027c366004611cee565b60009081526020819052604090206001015490565b6040519081526020016101d2565b3480156102ab57600080fd5b506102bf6102ba366004611d39565b610858565b005b3480156102cd57600080fd5b506102bf6102dc366004611d39565b610882565b6102bf6102ef366004611d69565b6108df565b34801561030057600080fd5b506102bf610bfc565b34801561031557600080fd5b50600154610100900460ff166101c6565b34801561033257600080fd5b50610291620186a081565b34801561034957600080fd5b506102bf610358366004611e4d565b610c36565b34801561036957600080fd5b506102bf610d57565b34801561037e57600080fd5b506101c661038d366004611d39565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b3480156103cf57600080fd5b50610254610d91565b3480156103e457600080fd5b506102bf6103f3366004611e6a565b610e1f565b34801561040457600080fd5b50610291600081565b34801561041957600080fd5b506102bf610428366004611eb3565b610e55565b34801561043957600080fd5b5061029160035481565b6102bf610451366004611f0f565b610ef8565b34801561046257600080fd5b506102bf610471366004611d39565b611196565b34801561048257600080fd5b506102917f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b3480156104b657600080fd5b506102917f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b3480156104ea57600080fd5b506102916ec097ce7bc90715b34b9f100000000081565b34801561050d57600080fd5b5061029160055481565b34801561052357600080fd5b5060045461020f9073ffffffffffffffffffffffffffffffffffffffff1681565b34801561055057600080fd5b506101c661055f366004611cee565b60066020526000908152604090205460ff1681565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b00000000000000000000000000000000000000000000000000000000148061060757507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b60045460609073ffffffffffffffffffffffffffffffffffffffff163314610661576040517ffc9dfe8500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b8585604051610671929190611f8c565b6040518091039020600354146106b3576040517f23dfe1fb00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6000848060200190518101906106c99190611f9c565b9050806001036107d9576000806000878060200190518101906106ec9190612084565b935093509350506000610700846014015190565b83518351919250908114610740576040517f94809d2700000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60005b84518110156107bb576107a98385838151811061076257610762612177565b602002602001015187848151811061077c5761077c612177565b602002602001015173ffffffffffffffffffffffffffffffffffffffff166111bb9092919063ffffffff16565b806107b3816121d5565b915050610743565b5060405180602001604052806000815250965050505050505061084f565b8060020361084d576000806000878060200190518101906107fa919061220d565b93509350935050600061080e846014015190565b905061083173ffffffffffffffffffffffffffffffffffffffff841682846111bb565b604051806020016040528060008152509550505050505061084f565b505b95945050505050565b6000828152602081905260409020600101546108738161123c565b61087d8383611246565b505050565b73ffffffffffffffffffffffffffffffffffffffff811633146108d1576040517f6697b23200000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6108db8282611336565b5050565b6108e76113ed565b610914600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b61091c611460565b80516020808301516040808501516060860151608087015160a0880151935160009761094c97909695910161226e565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe081840301815291815281516020928301206000818152600690935291205490915060ff16156109cc576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260066020526040812080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556080830151610a13906014015190565b90507f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff16836060015173ffffffffffffffffffffffffffffffffffffffff1603610af55782513490610a7e90620186a0906122ce565b14610ab5576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b82516060840151610ae29173ffffffffffffffffffffffffffffffffffffffff90911690339030906114a2565b610af08184600001516114ee565b610b5e565b620186a03414610b31576040517f025dbdd400000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b82516060840151610b5e9173ffffffffffffffffffffffffffffffffffffffff90911690339084906114a2565b7f0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a80044648233600560008154610b90906121d5565b91829055506040805193845273ffffffffffffffffffffffffffffffffffffffff90921660208401529082015260600160405180910390a15050610bf9600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b50565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c610c268161123c565b610c2e611619565b610bf961165a565b6000610c418161123c565b610c496113ed565b610c76600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6040517f70a08231000000000000000000000000000000000000000000000000000000008152306004820152610d2890339073ffffffffffffffffffffffffffffffffffffffff8516906370a0823190602401602060405180830381865afa158015610ce6573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610d0a9190611f9c565b73ffffffffffffffffffffffffffffffffffffffff851691906111bb565b6108db600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c610d818161123c565b610d89611460565b610bf96116d7565b60028054610d9e906122e1565b80601f0160208091040260200160405190810160405280929190818152602001828054610dca906122e1565b8015610e175780601f10610dec57610100808354040283529160200191610e17565b820191906000526020600020905b815481529060010190602001808311610dfa57829003601f168201915b505050505081565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078610e498161123c565b600261087d8382612382565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078610e7f8161123c565b83600103610ecc57600480547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff8716179055610ef1565b83600203610ef1578282604051610ee4929190611f8c565b6040519081900390206003555b5050505050565b610f006113ed565b610f2d600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610f35611460565b6ec097ce7bc90715b34b9f1000000000821180610f5157508181115b15610f88576040517f0625040100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff16036110a657610fe8620186a0836122ce565b3414611020576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561108857600080fd5b505af115801561109c573d6000803e3d6000fd5b5050505050611104565b620186a034146110e2576040517f025dbdd400000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b61110473ffffffffffffffffffffffffffffffffffffffff84163330856114a2565b7f3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f9687838884600560008154611138906121d5565b91829055506040516111569594939291908a908d908d90339061249c565b60405180910390a161118d600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b50505050505050565b6000828152602081905260409020600101546111b18161123c565b61087d8383611336565b60405173ffffffffffffffffffffffffffffffffffffffff83811660248301526044820183905261087d91859182169063a9059cbb906064015b604051602081830303815290604052915060e01b6020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff8381831617835250505050611733565b610bf981336117c9565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166108db5760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556112d83390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16156108db5760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b60015460ff1661145e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c0060448201526064015b60405180910390fd5b565b600154610100900460ff161561145e576040517fd93c066500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60405173ffffffffffffffffffffffffffffffffffffffff84811660248301528381166044830152606482018390526114e89186918216906323b872dd906084016111f5565b50505050565b813b15611536576108db73ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000001683836111bb565b6040517f2e1a7d4d000000000000000000000000000000000000000000000000000000008152600481018290527f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1690632e1a7d4d90602401600060405180830381600087803b1580156115be57600080fd5b505af11580156115d2573d6000803e3d6000fd5b505060405173ffffffffffffffffffffffffffffffffffffffff8516925083156108fc02915083906000818181858888f1935050505015801561087d573d6000803e3d6000fd5b600154610100900460ff1661145e576040517f8dfc202b00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b611662611619565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff1690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b6116df611460565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a2586116ad3390565b600061175573ffffffffffffffffffffffffffffffffffffffff84168361184f565b9050805160001415801561177a5750808060200190518101906117789190612537565b155b1561087d576040517f5274afe700000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff84166004820152602401611455565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166108db576040517fe2517d3f00000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff8216600482015260248101839052604401611455565b606061186083836000611867611899565b9392505050565b6040517f1425ea4200000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6060824710156118d7576040517fcd786059000000000000000000000000000000000000000000000000000000008152306004820152602401611455565b6000808673ffffffffffffffffffffffffffffffffffffffff1685876040516119009190612559565b60006040518083038185875af1925050503d806000811461193d576040519150601f19603f3d011682016040523d82523d6000602084013e611942565b606091505b509150915061195387838387611960565b925050505b949350505050565b606083156119e15782516000036119da578473ffffffffffffffffffffffffffffffffffffffff163b6000036119da576040517f9996b31500000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff86166004820152602401611455565b5081611958565b61195883838151156119f65781518083602001fd5b6118678163ffffffff16565b600060208284031215611a1457600080fd5b81357fffffffff000000000000000000000000000000000000000000000000000000008116811461186057600080fd5b60008083601f840112611a5657600080fd5b50813567ffffffffffffffff811115611a6e57600080fd5b602083019150836020828501011115611a8657600080fd5b9250929050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b60405160e0810167ffffffffffffffff81118282101715611adf57611adf611a8d565b60405290565b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff81118282101715611b2c57611b2c611a8d565b604052919050565b600067ffffffffffffffff821115611b4e57611b4e611a8d565b50601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe01660200190565b6000611b8d611b8884611b34565b611ae5565b9050828152838383011115611ba157600080fd5b828260208301376000602084830101529392505050565b600082601f830112611bc957600080fd5b61186083833560208501611b7a565b600080600080600060608688031215611bf057600080fd5b853567ffffffffffffffff80821115611c0857600080fd5b611c1489838a01611a44565b90975095506020880135915080821115611c2d57600080fd5b611c3989838a01611bb8565b94506040880135915080821115611c4f57600080fd5b50611c5c88828901611a44565b969995985093965092949392505050565b60005b83811015611c88578181015183820152602001611c70565b50506000910152565b60008151808452611ca9816020860160208601611c6d565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b6020815260006118606020830184611c91565b600060208284031215611d0057600080fd5b5035919050565b73ffffffffffffffffffffffffffffffffffffffff81168114610bf957600080fd5b8035611d3481611d07565b919050565b60008060408385031215611d4c57600080fd5b823591506020830135611d5e81611d07565b809150509250929050565b600060208284031215611d7b57600080fd5b813567ffffffffffffffff80821115611d9357600080fd5b9083019060e08286031215611da757600080fd5b611daf611abc565b823581526020830135602082015260408301356040820152611dd360608401611d29565b6060820152608083013582811115611dea57600080fd5b611df687828601611bb8565b60808301525060a083013582811115611e0e57600080fd5b611e1a87828601611bb8565b60a08301525060c083013582811115611e3257600080fd5b611e3e87828601611bb8565b60c08301525095945050505050565b600060208284031215611e5f57600080fd5b813561186081611d07565b600060208284031215611e7c57600080fd5b813567ffffffffffffffff811115611e9357600080fd5b8201601f81018413611ea457600080fd5b61195884823560208401611b7a565b60008060008060608587031215611ec957600080fd5b8435611ed481611d07565b935060208501359250604085013567ffffffffffffffff811115611ef757600080fd5b611f0387828801611a44565b95989497509550505050565b600080600080600080600060c0888a031215611f2a57600080fd5b8735965060208801359550604088013567ffffffffffffffff811115611f4f57600080fd5b611f5b8a828b01611a44565b9096509450506060880135611f6f81611d07565b969995985093969295946080840135945060a09093013592915050565b8183823760009101908152919050565b600060208284031215611fae57600080fd5b5051919050565b600082601f830112611fc657600080fd5b8151611fd4611b8882611b34565b818152846020838601011115611fe957600080fd5b611958826020830160208701611c6d565b600067ffffffffffffffff82111561201457612014611a8d565b5060051b60200190565b600082601f83011261202f57600080fd5b8151602061203f611b8883611ffa565b82815260059290921b8401810191818101908684111561205e57600080fd5b8286015b848110156120795780518352918301918301612062565b509695505050505050565b6000806000806080858703121561209a57600080fd5b8451935060208086015167ffffffffffffffff808211156120ba57600080fd5b6120c689838a01611fb5565b955060408801519150808211156120dc57600080fd5b818801915088601f8301126120f057600080fd5b81516120fe611b8882611ffa565b81815260059190911b8301840190848101908b83111561211d57600080fd5b938501935b8285101561214457845161213581611d07565b82529385019390850190612122565b60608b0151909750945050508083111561215d57600080fd5b505061216b8782880161201e565b91505092959194509250565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203612206576122066121a6565b5060010190565b6000806000806080858703121561222357600080fd5b84519350602085015167ffffffffffffffff81111561224157600080fd5b61224d87828801611fb5565b935050604085015161225e81611d07565b6060959095015193969295505050565b86815285602082015284604082015273ffffffffffffffffffffffffffffffffffffffff8416606082015260c0608082015260006122af60c0830185611c91565b82810360a08401526122c18185611c91565b9998505050505050505050565b80820180821115610607576106076121a6565b600181811c908216806122f557607f821691505b60208210810361232e577f4e487b7100000000000000000000000000000000000000000000000000000000600052602260045260246000fd5b50919050565b601f82111561087d57600081815260208120601f850160051c8101602086101561235b5750805b601f850160051c820191505b8181101561237a57828155600101612367565b505050505050565b815167ffffffffffffffff81111561239c5761239c611a8d565b6123b0816123aa84546122e1565b84612334565b602080601f83116001811461240357600084156123cd5750858301515b7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600386901b1c1916600185901b17855561237a565b6000858152602081207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08616915b8281101561245057888601518255948401946001909101908401612431565b508582101561248c57878501517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600388901b60f8161c191681555b5050505050600190811b01905550565b60006101008b83528a602084015289604084015288606084015287608084015273ffffffffffffffffffffffffffffffffffffffff80881660a08501528160c08501528582850152610120915085878386013760008487018301529390931660e083015250601f9092017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe01690910101979650505050505050565b60006020828403121561254957600080fd5b8151801515811461186057600080fd5b6000825161256b818460208701611c6d565b919091019291505056fea2646970667358221220f1b0b7c0dcc828c27c0295950bbc79853854b3441d8a1c348d823cfa755c54ab64736f6c63430008150033",
}

// VoyagerABI is the input ABI used to generate the binding from.
// Deprecated: Use VoyagerMetaData.ABI instead.
var VoyagerABI = VoyagerMetaData.ABI

// VoyagerBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VoyagerMetaData.Bin instead.
var VoyagerBin = VoyagerMetaData.Bin

// DeployVoyager deploys a new Ethereum contract, binding an instance of Voyager to it.
func DeployVoyager(auth *bind.TransactOpts, backend bind.ContractBackend, _wrappedNativeTokenAddress common.Address, _gatewayContract common.Address, _routerMiddlewareBase []byte, _chainId string) (common.Address, *types.Transaction, *Voyager, error) {
	parsed, err := VoyagerMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VoyagerBin), backend, _wrappedNativeTokenAddress, _gatewayContract, _routerMiddlewareBase, _chainId)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Voyager{VoyagerCaller: VoyagerCaller{contract: contract}, VoyagerTransactor: VoyagerTransactor{contract: contract}, VoyagerFilterer: VoyagerFilterer{contract: contract}}, nil
}

// Voyager is an auto generated Go binding around an Ethereum contract.
type Voyager struct {
	VoyagerCaller     // Read-only binding to the contract
	VoyagerTransactor // Write-only binding to the contract
	VoyagerFilterer   // Log filterer for contract events
}

// VoyagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type VoyagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VoyagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VoyagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VoyagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VoyagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VoyagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VoyagerSession struct {
	Contract     *Voyager          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VoyagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VoyagerCallerSession struct {
	Contract *VoyagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// VoyagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VoyagerTransactorSession struct {
	Contract     *VoyagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// VoyagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type VoyagerRaw struct {
	Contract *Voyager // Generic contract binding to access the raw methods on
}

// VoyagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VoyagerCallerRaw struct {
	Contract *VoyagerCaller // Generic read-only contract binding to access the raw methods on
}

// VoyagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VoyagerTransactorRaw struct {
	Contract *VoyagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVoyager creates a new instance of Voyager, bound to a specific deployed contract.
func NewVoyager(address common.Address, backend bind.ContractBackend) (*Voyager, error) {
	contract, err := bindVoyager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Voyager{VoyagerCaller: VoyagerCaller{contract: contract}, VoyagerTransactor: VoyagerTransactor{contract: contract}, VoyagerFilterer: VoyagerFilterer{contract: contract}}, nil
}

// NewVoyagerCaller creates a new read-only instance of Voyager, bound to a specific deployed contract.
func NewVoyagerCaller(address common.Address, caller bind.ContractCaller) (*VoyagerCaller, error) {
	contract, err := bindVoyager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VoyagerCaller{contract: contract}, nil
}

// NewVoyagerTransactor creates a new write-only instance of Voyager, bound to a specific deployed contract.
func NewVoyagerTransactor(address common.Address, transactor bind.ContractTransactor) (*VoyagerTransactor, error) {
	contract, err := bindVoyager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VoyagerTransactor{contract: contract}, nil
}

// NewVoyagerFilterer creates a new log filterer instance of Voyager, bound to a specific deployed contract.
func NewVoyagerFilterer(address common.Address, filterer bind.ContractFilterer) (*VoyagerFilterer, error) {
	contract, err := bindVoyager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VoyagerFilterer{contract: contract}, nil
}

// bindVoyager binds a generic wrapper to an already deployed contract.
func bindVoyager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VoyagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Voyager *VoyagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Voyager.Contract.VoyagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Voyager *VoyagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voyager.Contract.VoyagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Voyager *VoyagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Voyager.Contract.VoyagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Voyager *VoyagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Voyager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Voyager *VoyagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voyager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Voyager *VoyagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Voyager.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Voyager *VoyagerCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Voyager *VoyagerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Voyager.Contract.DEFAULTADMINROLE(&_Voyager.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Voyager *VoyagerCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Voyager.Contract.DEFAULTADMINROLE(&_Voyager.CallOpts)
}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_Voyager *VoyagerCaller) MAXTRANSFERSIZE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "MAX_TRANSFER_SIZE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_Voyager *VoyagerSession) MAXTRANSFERSIZE() (*big.Int, error) {
	return _Voyager.Contract.MAXTRANSFERSIZE(&_Voyager.CallOpts)
}

// MAXTRANSFERSIZE is a free data retrieval call binding the contract method 0xddd224f1.
//
// Solidity: function MAX_TRANSFER_SIZE() view returns(uint256)
func (_Voyager *VoyagerCallerSession) MAXTRANSFERSIZE() (*big.Int, error) {
	return _Voyager.Contract.MAXTRANSFERSIZE(&_Voyager.CallOpts)
}

// MINFEE is a free data retrieval call binding the contract method 0x76c7a3c7.
//
// Solidity: function MIN_FEE() view returns(uint256)
func (_Voyager *VoyagerCaller) MINFEE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "MIN_FEE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINFEE is a free data retrieval call binding the contract method 0x76c7a3c7.
//
// Solidity: function MIN_FEE() view returns(uint256)
func (_Voyager *VoyagerSession) MINFEE() (*big.Int, error) {
	return _Voyager.Contract.MINFEE(&_Voyager.CallOpts)
}

// MINFEE is a free data retrieval call binding the contract method 0x76c7a3c7.
//
// Solidity: function MIN_FEE() view returns(uint256)
func (_Voyager *VoyagerCallerSession) MINFEE() (*big.Int, error) {
	return _Voyager.Contract.MINFEE(&_Voyager.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_Voyager *VoyagerCaller) PAUSER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "PAUSER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_Voyager *VoyagerSession) PAUSER() ([32]byte, error) {
	return _Voyager.Contract.PAUSER(&_Voyager.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_Voyager *VoyagerCallerSession) PAUSER() ([32]byte, error) {
	return _Voyager.Contract.PAUSER(&_Voyager.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_Voyager *VoyagerCaller) RESOURCESETTER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "RESOURCE_SETTER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_Voyager *VoyagerSession) RESOURCESETTER() ([32]byte, error) {
	return _Voyager.Contract.RESOURCESETTER(&_Voyager.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_Voyager *VoyagerCallerSession) RESOURCESETTER() ([32]byte, error) {
	return _Voyager.Contract.RESOURCESETTER(&_Voyager.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_Voyager *VoyagerCaller) ChainId(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "chainId")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_Voyager *VoyagerSession) ChainId() (string, error) {
	return _Voyager.Contract.ChainId(&_Voyager.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(string)
func (_Voyager *VoyagerCallerSession) ChainId() (string, error) {
	return _Voyager.Contract.ChainId(&_Voyager.CallOpts)
}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_Voyager *VoyagerCaller) DepositNonce(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "depositNonce")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_Voyager *VoyagerSession) DepositNonce() (*big.Int, error) {
	return _Voyager.Contract.DepositNonce(&_Voyager.CallOpts)
}

// DepositNonce is a free data retrieval call binding the contract method 0xde35f5cb.
//
// Solidity: function depositNonce() view returns(uint256)
func (_Voyager *VoyagerCallerSession) DepositNonce() (*big.Int, error) {
	return _Voyager.Contract.DepositNonce(&_Voyager.CallOpts)
}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_Voyager *VoyagerCaller) ExecuteRecord(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "executeRecord", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_Voyager *VoyagerSession) ExecuteRecord(arg0 [32]byte) (bool, error) {
	return _Voyager.Contract.ExecuteRecord(&_Voyager.CallOpts, arg0)
}

// ExecuteRecord is a free data retrieval call binding the contract method 0xfd5ad37c.
//
// Solidity: function executeRecord(bytes32 ) view returns(bool)
func (_Voyager *VoyagerCallerSession) ExecuteRecord(arg0 [32]byte) (bool, error) {
	return _Voyager.Contract.ExecuteRecord(&_Voyager.CallOpts, arg0)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_Voyager *VoyagerCaller) GatewayContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "gatewayContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_Voyager *VoyagerSession) GatewayContract() (common.Address, error) {
	return _Voyager.Contract.GatewayContract(&_Voyager.CallOpts)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_Voyager *VoyagerCallerSession) GatewayContract() (common.Address, error) {
	return _Voyager.Contract.GatewayContract(&_Voyager.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Voyager *VoyagerCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Voyager *VoyagerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Voyager.Contract.GetRoleAdmin(&_Voyager.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Voyager *VoyagerCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Voyager.Contract.GetRoleAdmin(&_Voyager.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Voyager *VoyagerCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Voyager *VoyagerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Voyager.Contract.HasRole(&_Voyager.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Voyager *VoyagerCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Voyager.Contract.HasRole(&_Voyager.CallOpts, role, account)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Voyager *VoyagerCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Voyager *VoyagerSession) Paused() (bool, error) {
	return _Voyager.Contract.Paused(&_Voyager.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Voyager *VoyagerCallerSession) Paused() (bool, error) {
	return _Voyager.Contract.Paused(&_Voyager.CallOpts)
}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_Voyager *VoyagerCaller) RouterMiddlewareBase(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "routerMiddlewareBase")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_Voyager *VoyagerSession) RouterMiddlewareBase() ([32]byte, error) {
	return _Voyager.Contract.RouterMiddlewareBase(&_Voyager.CallOpts)
}

// RouterMiddlewareBase is a free data retrieval call binding the contract method 0xc44e947e.
//
// Solidity: function routerMiddlewareBase() view returns(bytes32)
func (_Voyager *VoyagerCallerSession) RouterMiddlewareBase() ([32]byte, error) {
	return _Voyager.Contract.RouterMiddlewareBase(&_Voyager.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Voyager *VoyagerCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Voyager *VoyagerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Voyager.Contract.SupportsInterface(&_Voyager.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Voyager *VoyagerCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Voyager.Contract.SupportsInterface(&_Voyager.CallOpts, interfaceId)
}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_Voyager *VoyagerCaller) WrappedNativeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Voyager.contract.Call(opts, &out, "wrappedNativeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_Voyager *VoyagerSession) WrappedNativeToken() (common.Address, error) {
	return _Voyager.Contract.WrappedNativeToken(&_Voyager.CallOpts)
}

// WrappedNativeToken is a free data retrieval call binding the contract method 0x17fcb39b.
//
// Solidity: function wrappedNativeToken() view returns(address)
func (_Voyager *VoyagerCallerSession) WrappedNativeToken() (common.Address, error) {
	return _Voyager.Contract.WrappedNativeToken(&_Voyager.CallOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.GrantRole(&_Voyager.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.GrantRole(&_Voyager.TransactOpts, role, account)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_Voyager *VoyagerTransactor) IReceive(opts *bind.TransactOpts, requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iReceive", requestSender, packet, arg2)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_Voyager *VoyagerSession) IReceive(requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _Voyager.Contract.IReceive(&_Voyager.TransactOpts, requestSender, packet, arg2)
}

// IReceive is a paid mutator transaction binding the contract method 0x1aa6485a.
//
// Solidity: function iReceive(string requestSender, bytes packet, string ) returns(bytes)
func (_Voyager *VoyagerTransactorSession) IReceive(requestSender string, packet []byte, arg2 string) (*types.Transaction, error) {
	return _Voyager.Contract.IReceive(&_Voyager.TransactOpts, requestSender, packet, arg2)
}

// IRelay is a paid mutator transaction binding the contract method 0x382a907f.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,bytes,bytes,bytes) relayData) payable returns()
func (_Voyager *VoyagerTransactor) IRelay(opts *bind.TransactOpts, relayData IVoyagerRelayData) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iRelay", relayData)
}

// IRelay is a paid mutator transaction binding the contract method 0x382a907f.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,bytes,bytes,bytes) relayData) payable returns()
func (_Voyager *VoyagerSession) IRelay(relayData IVoyagerRelayData) (*types.Transaction, error) {
	return _Voyager.Contract.IRelay(&_Voyager.TransactOpts, relayData)
}

// IRelay is a paid mutator transaction binding the contract method 0x382a907f.
//
// Solidity: function iRelay((uint256,bytes32,uint256,address,bytes,bytes,bytes) relayData) payable returns()
func (_Voyager *VoyagerTransactorSession) IRelay(relayData IVoyagerRelayData) (*types.Transaction, error) {
	return _Voyager.Contract.IRelay(&_Voyager.TransactOpts, relayData)
}

// ISend is a paid mutator transaction binding the contract method 0xccc605a3.
//
// Solidity: function iSend(uint256 widgetId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_Voyager *VoyagerTransactor) ISend(opts *bind.TransactOpts, widgetId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iSend", widgetId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// ISend is a paid mutator transaction binding the contract method 0xccc605a3.
//
// Solidity: function iSend(uint256 widgetId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_Voyager *VoyagerSession) ISend(widgetId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _Voyager.Contract.ISend(&_Voyager.TransactOpts, widgetId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// ISend is a paid mutator transaction binding the contract method 0xccc605a3.
//
// Solidity: function iSend(uint256 widgetId, bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, uint256 destAmount) payable returns()
func (_Voyager *VoyagerTransactorSession) ISend(widgetId *big.Int, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, destAmount *big.Int) (*types.Transaction, error) {
	return _Voyager.Contract.ISend(&_Voyager.TransactOpts, widgetId, destChainIdBytes, recipient, srcToken, amount, destAmount)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Voyager *VoyagerTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Voyager *VoyagerSession) Pause() (*types.Transaction, error) {
	return _Voyager.Contract.Pause(&_Voyager.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Voyager *VoyagerTransactorSession) Pause() (*types.Transaction, error) {
	return _Voyager.Contract.Pause(&_Voyager.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Voyager *VoyagerTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Voyager *VoyagerSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RenounceRole(&_Voyager.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Voyager *VoyagerTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RenounceRole(&_Voyager.TransactOpts, role, callerConfirmation)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_Voyager *VoyagerTransactor) Rescue(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "rescue", token)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_Voyager *VoyagerSession) Rescue(token common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.Rescue(&_Voyager.TransactOpts, token)
}

// Rescue is a paid mutator transaction binding the contract method 0x839006f2.
//
// Solidity: function rescue(address token) returns()
func (_Voyager *VoyagerTransactorSession) Rescue(token common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.Rescue(&_Voyager.TransactOpts, token)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RevokeRole(&_Voyager.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RevokeRole(&_Voyager.TransactOpts, role, account)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Voyager *VoyagerTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Voyager *VoyagerSession) Unpause() (*types.Transaction, error) {
	return _Voyager.Contract.Unpause(&_Voyager.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Voyager *VoyagerTransactorSession) Unpause() (*types.Transaction, error) {
	return _Voyager.Contract.Unpause(&_Voyager.TransactOpts)
}

// Update is a paid mutator transaction binding the contract method 0xacad2989.
//
// Solidity: function update(address value, uint256 index, bytes value2) returns()
func (_Voyager *VoyagerTransactor) Update(opts *bind.TransactOpts, value common.Address, index *big.Int, value2 []byte) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "update", value, index, value2)
}

// Update is a paid mutator transaction binding the contract method 0xacad2989.
//
// Solidity: function update(address value, uint256 index, bytes value2) returns()
func (_Voyager *VoyagerSession) Update(value common.Address, index *big.Int, value2 []byte) (*types.Transaction, error) {
	return _Voyager.Contract.Update(&_Voyager.TransactOpts, value, index, value2)
}

// Update is a paid mutator transaction binding the contract method 0xacad2989.
//
// Solidity: function update(address value, uint256 index, bytes value2) returns()
func (_Voyager *VoyagerTransactorSession) Update(value common.Address, index *big.Int, value2 []byte) (*types.Transaction, error) {
	return _Voyager.Contract.Update(&_Voyager.TransactOpts, value, index, value2)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_Voyager *VoyagerTransactor) UpdateChainId(opts *bind.TransactOpts, _newChainId string) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "updateChainId", _newChainId)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_Voyager *VoyagerSession) UpdateChainId(_newChainId string) (*types.Transaction, error) {
	return _Voyager.Contract.UpdateChainId(&_Voyager.TransactOpts, _newChainId)
}

// UpdateChainId is a paid mutator transaction binding the contract method 0xa07d4821.
//
// Solidity: function updateChainId(string _newChainId) returns()
func (_Voyager *VoyagerTransactorSession) UpdateChainId(_newChainId string) (*types.Transaction, error) {
	return _Voyager.Contract.UpdateChainId(&_Voyager.TransactOpts, _newChainId)
}

// VoyagerFundsDepositedIterator is returned from FilterFundsDeposited and is used to iterate over the raw logs and unpacked data for FundsDeposited events raised by the Voyager contract.
type VoyagerFundsDepositedIterator struct {
	Event *VoyagerFundsDeposited // Event containing the contract specifics and raw log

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
func (it *VoyagerFundsDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerFundsDeposited)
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
		it.Event = new(VoyagerFundsDeposited)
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
func (it *VoyagerFundsDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerFundsDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerFundsDeposited represents a FundsDeposited event raised by the Voyager contract.
type VoyagerFundsDeposited struct {
	WidgetId         *big.Int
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
// Solidity: event FundsDeposited(uint256 widgetId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_Voyager *VoyagerFilterer) FilterFundsDeposited(opts *bind.FilterOpts) (*VoyagerFundsDepositedIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return &VoyagerFundsDepositedIterator{contract: _Voyager.contract, event: "FundsDeposited", logs: logs, sub: sub}, nil
}

// WatchFundsDeposited is a free log subscription operation binding the contract event 0x3aad1fea973b39d0346df8c12f61536edbef0f7ba1b45af9c3cafe474d524f96.
//
// Solidity: event FundsDeposited(uint256 widgetId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_Voyager *VoyagerFilterer) WatchFundsDeposited(opts *bind.WatchOpts, sink chan<- *VoyagerFundsDeposited) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerFundsDeposited)
				if err := _Voyager.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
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
// Solidity: event FundsDeposited(uint256 widgetId, uint256 amount, bytes32 destChainIdBytes, uint256 destAmount, uint256 depositId, address srcToken, bytes recipient, address depositor)
func (_Voyager *VoyagerFilterer) ParseFundsDeposited(log types.Log) (*VoyagerFundsDeposited, error) {
	event := new(VoyagerFundsDeposited)
	if err := _Voyager.contract.UnpackLog(event, "FundsDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerFundsPaidIterator is returned from FilterFundsPaid and is used to iterate over the raw logs and unpacked data for FundsPaid events raised by the Voyager contract.
type VoyagerFundsPaidIterator struct {
	Event *VoyagerFundsPaid // Event containing the contract specifics and raw log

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
func (it *VoyagerFundsPaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerFundsPaid)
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
		it.Event = new(VoyagerFundsPaid)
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
func (it *VoyagerFundsPaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerFundsPaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerFundsPaid represents a FundsPaid event raised by the Voyager contract.
type VoyagerFundsPaid struct {
	MessageHash [32]byte
	Forwarder   common.Address
	Nonce       *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFundsPaid is a free log retrieval operation binding the contract event 0x0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce)
func (_Voyager *VoyagerFilterer) FilterFundsPaid(opts *bind.FilterOpts) (*VoyagerFundsPaidIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return &VoyagerFundsPaidIterator{contract: _Voyager.contract, event: "FundsPaid", logs: logs, sub: sub}, nil
}

// WatchFundsPaid is a free log subscription operation binding the contract event 0x0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce)
func (_Voyager *VoyagerFilterer) WatchFundsPaid(opts *bind.WatchOpts, sink chan<- *VoyagerFundsPaid) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerFundsPaid)
				if err := _Voyager.contract.UnpackLog(event, "FundsPaid", log); err != nil {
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

// ParseFundsPaid is a log parse operation binding the contract event 0x0f3ca0b27903ec13ef88a7ea8be837cc19b0d7f71a735f2083215739a8004464.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 nonce)
func (_Voyager *VoyagerFilterer) ParseFundsPaid(log types.Log) (*VoyagerFundsPaid, error) {
	event := new(VoyagerFundsPaid)
	if err := _Voyager.contract.UnpackLog(event, "FundsPaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Voyager contract.
type VoyagerPausedIterator struct {
	Event *VoyagerPaused // Event containing the contract specifics and raw log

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
func (it *VoyagerPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerPaused)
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
		it.Event = new(VoyagerPaused)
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
func (it *VoyagerPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerPaused represents a Paused event raised by the Voyager contract.
type VoyagerPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Voyager *VoyagerFilterer) FilterPaused(opts *bind.FilterOpts) (*VoyagerPausedIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &VoyagerPausedIterator{contract: _Voyager.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Voyager *VoyagerFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *VoyagerPaused) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerPaused)
				if err := _Voyager.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Voyager *VoyagerFilterer) ParsePaused(log types.Log) (*VoyagerPaused, error) {
	event := new(VoyagerPaused)
	if err := _Voyager.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Voyager contract.
type VoyagerRoleAdminChangedIterator struct {
	Event *VoyagerRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *VoyagerRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerRoleAdminChanged)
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
		it.Event = new(VoyagerRoleAdminChanged)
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
func (it *VoyagerRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerRoleAdminChanged represents a RoleAdminChanged event raised by the Voyager contract.
type VoyagerRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Voyager *VoyagerFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*VoyagerRoleAdminChangedIterator, error) {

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

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &VoyagerRoleAdminChangedIterator{contract: _Voyager.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Voyager *VoyagerFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *VoyagerRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerRoleAdminChanged)
				if err := _Voyager.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseRoleAdminChanged(log types.Log) (*VoyagerRoleAdminChanged, error) {
	event := new(VoyagerRoleAdminChanged)
	if err := _Voyager.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Voyager contract.
type VoyagerRoleGrantedIterator struct {
	Event *VoyagerRoleGranted // Event containing the contract specifics and raw log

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
func (it *VoyagerRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerRoleGranted)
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
		it.Event = new(VoyagerRoleGranted)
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
func (it *VoyagerRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerRoleGranted represents a RoleGranted event raised by the Voyager contract.
type VoyagerRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Voyager *VoyagerFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*VoyagerRoleGrantedIterator, error) {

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

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &VoyagerRoleGrantedIterator{contract: _Voyager.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Voyager *VoyagerFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *VoyagerRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerRoleGranted)
				if err := _Voyager.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseRoleGranted(log types.Log) (*VoyagerRoleGranted, error) {
	event := new(VoyagerRoleGranted)
	if err := _Voyager.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Voyager contract.
type VoyagerRoleRevokedIterator struct {
	Event *VoyagerRoleRevoked // Event containing the contract specifics and raw log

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
func (it *VoyagerRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerRoleRevoked)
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
		it.Event = new(VoyagerRoleRevoked)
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
func (it *VoyagerRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerRoleRevoked represents a RoleRevoked event raised by the Voyager contract.
type VoyagerRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Voyager *VoyagerFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*VoyagerRoleRevokedIterator, error) {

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

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &VoyagerRoleRevokedIterator{contract: _Voyager.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Voyager *VoyagerFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *VoyagerRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerRoleRevoked)
				if err := _Voyager.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_Voyager *VoyagerFilterer) ParseRoleRevoked(log types.Log) (*VoyagerRoleRevoked, error) {
	event := new(VoyagerRoleRevoked)
	if err := _Voyager.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VoyagerUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Voyager contract.
type VoyagerUnpausedIterator struct {
	Event *VoyagerUnpaused // Event containing the contract specifics and raw log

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
func (it *VoyagerUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VoyagerUnpaused)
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
		it.Event = new(VoyagerUnpaused)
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
func (it *VoyagerUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VoyagerUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VoyagerUnpaused represents a Unpaused event raised by the Voyager contract.
type VoyagerUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Voyager *VoyagerFilterer) FilterUnpaused(opts *bind.FilterOpts) (*VoyagerUnpausedIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &VoyagerUnpausedIterator{contract: _Voyager.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Voyager *VoyagerFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *VoyagerUnpaused) (event.Subscription, error) {

	logs, sub, err := _Voyager.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VoyagerUnpaused)
				if err := _Voyager.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Voyager *VoyagerFilterer) ParseUnpaused(log types.Log) (*VoyagerUnpaused, error) {
	event := new(VoyagerUnpaused)
	if err := _Voyager.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
