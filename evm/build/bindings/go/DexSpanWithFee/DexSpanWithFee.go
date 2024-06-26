// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package DexSpanWithFee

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

// DexSpanWithFeeMetaData contains all meta data concerning the DexSpanWithFee contract.
var DexSpanWithFeeMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_dexSpan\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"receive\",\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"NATIVE_ADDRESS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RESOURCE_SETTER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"dexspan\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIDexSpan\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"rescue\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"swapInSameChain\",\"inputs\":[{\"name\":\"tokens\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minReturn\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"flags\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"dataTx\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"widgetID\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"partnerAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"partnerFee\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"updateDexspan\",\"inputs\":[{\"name\":\"_dexSpan\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidValue\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NativeTransferFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ZeroAddress\",\"inputs\":[]}]",
	Bin: "0x60806040523480156200001157600080fd5b5060405162001c6138038062001c61833981016040819052620000349162000143565b60018055600280546001600160a01b0319166001600160a01b0383161790556200006060003362000093565b6200008c7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0783362000093565b5062000175565b6200009f8282620000a3565b5050565b6000828152602081815260408083206001600160a01b038516845290915290205460ff166200009f576000828152602081815260408083206001600160a01b03851684529091529020805460ff19166001179055620000ff3390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b6000602082840312156200015657600080fd5b81516001600160a01b03811681146200016e57600080fd5b9392505050565b611adc80620001856000396000f3fe6080604052600436106100d65760003560e01c80638756da221161007f578063d4052ac811610059578063d4052ac81461028f578063d547741f146102a2578063d5bcb610146102c2578063db618e2a146102ea57600080fd5b80638756da221461020957806391d1485414610229578063a217fddf1461027a57600080fd5b80632f2ff15d116100b05780632f2ff15d1461017757806336568abe146101975780636cec044b146101b757600080fd5b806301ffc9a7146100e257806320ff430b14610117578063248a9ca31461013957600080fd5b366100dd57005b600080fd5b3480156100ee57600080fd5b506101026100fd3660046112e1565b61031e565b60405190151581526020015b60405180910390f35b34801561012357600080fd5b5061013761013236600461134c565b6103b7565b005b34801561014557600080fd5b50610169610154366004611388565b60009081526020819052604090206001015490565b60405190815260200161010e565b34801561018357600080fd5b506101376101923660046113a1565b6104da565b3480156101a357600080fd5b506101376101b23660046113a1565b610504565b3480156101c357600080fd5b506002546101e49073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200161010e565b34801561021557600080fd5b506101376102243660046113cd565b6105bc565b34801561023557600080fd5b506101026102443660046113a1565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b34801561028657600080fd5b50610169600081565b61013761029d366004611659565b61062e565b3480156102ae57600080fd5b506101376102bd3660046113a1565b610823565b3480156102ce57600080fd5b506101e473eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee81565b3480156102f657600080fd5b506101697f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b0000000000000000000000000000000000000000000000000000000014806103b157507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b60006103c281610848565b7fffffffffffffffffffffffff111111111111111111111111111111111111111273ffffffffffffffffffffffffffffffffffffffff85160161041a578160000361040b574791505b6104158383610855565b6104d4565b816000036104b3576040517f70a0823100000000000000000000000000000000000000000000000000000000815230600482015273ffffffffffffffffffffffffffffffffffffffff8516906370a0823190602401602060405180830381865afa15801561048c573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906104b0919061172a565b91505b6104d473ffffffffffffffffffffffffffffffffffffffff85168484610956565b50505050565b6000828152602081905260409020600101546104f581610848565b6104ff8383610a2a565b505050565b73ffffffffffffffffffffffffffffffffffffffff811633146105ae576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b6105b88282610b1a565b5050565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb0786105e681610848565b50600280547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff92909216919091179055565b610636610bd1565b3481156107765773eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee73ffffffffffffffffffffffffffffffffffffffff168a60008151811061067b5761067b611743565b602002602001015173ffffffffffffffffffffffffffffffffffffffff16036106f357818110156106d8576040517faa7feadc00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6106e282826117a1565b90506106ee8383610855565b610776565b61073a3384848d60008151811061070c5761070c611743565b602002602001015173ffffffffffffffffffffffffffffffffffffffff16610c44909392919063ffffffff16565b60025461077690339073ffffffffffffffffffffffffffffffffffffffff16610763858d6117a1565b8d60008151811061070c5761070c611743565b60025473ffffffffffffffffffffffffffffffffffffffff1663183d9c95828c6107a0868e6117a1565b8c8c8c60018d8d6040518a63ffffffff1660e01b81526004016107ca9897969594939291906118b2565b60206040518083038185885af11580156107e8573d6000803e3d6000fd5b50505050506040513d601f19601f8201168201806040525081019061080d919061172a565b505061081860018055565b505050505050505050565b60008281526020819052604090206001015461083e81610848565b6104ff8383610b1a565b6108528133610ca2565b50565b73ffffffffffffffffffffffffffffffffffffffff82166108a2576040517fd92e233d00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6040805160008082526020820190925273ffffffffffffffffffffffffffffffffffffffff84169083906040516108d99190611975565b60006040518083038185875af1925050503d8060008114610916576040519150601f19603f3d011682016040523d82523d6000602084013e61091b565b606091505b50509050806104ff576040517ff4b3b1bc00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60405173ffffffffffffffffffffffffffffffffffffffff83166024820152604481018290526104ff9084907fa9059cbb00000000000000000000000000000000000000000000000000000000906064015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090931692909217909152610d5a565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166105b85760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055610abc3390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16156105b85760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b600260015403610c3d576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c0060448201526064016105a5565b6002600155565b60405173ffffffffffffffffffffffffffffffffffffffff808516602483015283166044820152606481018290526104d49085907f23b872dd00000000000000000000000000000000000000000000000000000000906084016109a8565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166105b857610ce081610e69565b610ceb836020610e88565b604051602001610cfc929190611991565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a00000000000000000000000000000000000000000000000000000000082526105a591600401611a12565b6000610dbc826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff166110d29092919063ffffffff16565b9050805160001480610ddd575080806020019051810190610ddd9190611a25565b6104ff576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f7420737563636565640000000000000000000000000000000000000000000060648201526084016105a5565b60606103b173ffffffffffffffffffffffffffffffffffffffff831660145b60606000610e97836002611a47565b610ea2906002611a5e565b67ffffffffffffffff811115610eba57610eba6113e8565b6040519080825280601f01601f191660200182016040528015610ee4576020820181803683370190505b5090507f300000000000000000000000000000000000000000000000000000000000000081600081518110610f1b57610f1b611743565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f780000000000000000000000000000000000000000000000000000000000000081600181518110610f7e57610f7e611743565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053506000610fba846002611a47565b610fc5906001611a5e565b90505b6001811115611062577f303132333435363738396162636465660000000000000000000000000000000085600f166010811061100657611006611743565b1a60f81b82828151811061101c5761101c611743565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c9361105b81611a71565b9050610fc8565b5083156110cb576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e7460448201526064016105a5565b9392505050565b60606110e184846000856110e9565b949350505050565b60608247101561117b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c000000000000000000000000000000000000000000000000000060648201526084016105a5565b6000808673ffffffffffffffffffffffffffffffffffffffff1685876040516111a49190611975565b60006040518083038185875af1925050503d80600081146111e1576040519150601f19603f3d011682016040523d82523d6000602084013e6111e6565b606091505b50915091506111f787838387611202565b979650505050505050565b606083156112985782516000036112915773ffffffffffffffffffffffffffffffffffffffff85163b611291576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e747261637400000060448201526064016105a5565b50816110e1565b6110e183838151156112ad5781518083602001fd5b806040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016105a59190611a12565b6000602082840312156112f357600080fd5b81357fffffffff00000000000000000000000000000000000000000000000000000000811681146110cb57600080fd5b803573ffffffffffffffffffffffffffffffffffffffff8116811461134757600080fd5b919050565b60008060006060848603121561136157600080fd5b61136a84611323565b925061137860208501611323565b9150604084013590509250925092565b60006020828403121561139a57600080fd5b5035919050565b600080604083850312156113b457600080fd5b823591506113c460208401611323565b90509250929050565b6000602082840312156113df57600080fd5b6110cb82611323565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff8111828210171561145e5761145e6113e8565b604052919050565b600067ffffffffffffffff821115611480576114806113e8565b5060051b60200190565b600082601f83011261149b57600080fd5b813560206114b06114ab83611466565b611417565b82815260059290921b840181019181810190868411156114cf57600080fd5b8286015b848110156114f1576114e481611323565b83529183019183016114d3565b509695505050505050565b600082601f83011261150d57600080fd5b8135602061151d6114ab83611466565b82815260059290921b8401810191818101908684111561153c57600080fd5b8286015b848110156114f15780358352918301918301611540565b6000601f838184011261156957600080fd5b823560206115796114ab83611466565b82815260059290921b8501810191818101908784111561159857600080fd5b8287015b8481101561164d57803567ffffffffffffffff808211156115bd5760008081fd5b818a0191508a603f8301126115d25760008081fd5b858201356040828211156115e8576115e86113e8565b611617887fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08c85011601611417565b92508183528c8183860101111561162e5760008081fd5b818185018985013750600090820187015284525091830191830161159c565b50979650505050505050565b60008060008060008060008060006101208a8c03121561167857600080fd5b893567ffffffffffffffff8082111561169057600080fd5b61169c8d838e0161148a565b9a5060208c0135995060408c0135985060608c01359150808211156116c057600080fd5b6116cc8d838e016114fc565b975060808c01359150808211156116e257600080fd5b506116ef8c828d01611557565b9550506116fe60a08b01611323565b935060c08a0135925061171360e08b01611323565b91506101008a013590509295985092959850929598565b60006020828403121561173c57600080fd5b5051919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b818103818111156103b1576103b1611772565b600081518084526020808501945080840160005b838110156117e4578151875295820195908201906001016117c8565b509495945050505050565b60005b8381101561180a5781810151838201526020016117f2565b50506000910152565b6000815180845261182b8160208601602086016117ef565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b600081518084526020808501808196508360051b8101915082860160005b858110156118a5578284038952611893848351611813565b9885019893509084019060010161187b565b5091979650505050505050565b6101008082528951908201819052600090610120830190602090818d01845b8281101561190357815173ffffffffffffffffffffffffffffffffffffffff16855293830193908301906001016118d1565b5050508a8185015250886040840152828103606084015261192481896117b4565b90508281036080840152611938818861185d565b91505061194960a083018615159052565b73ffffffffffffffffffffffffffffffffffffffff9390931660c082015260e001529695505050505050565b600082516119878184602087016117ef565b9190910192915050565b7f416363657373436f6e74726f6c3a206163636f756e74200000000000000000008152600083516119c98160178501602088016117ef565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351611a068160288401602088016117ef565b01602801949350505050565b6020815260006110cb6020830184611813565b600060208284031215611a3757600080fd5b815180151581146110cb57600080fd5b80820281158282048414176103b1576103b1611772565b808201808211156103b1576103b1611772565b600081611a8057611a80611772565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fea2646970667358221220a81cf3a970d4d2fc6f25346225092a3b9e595da809b8e5b45cbcd5680824778164736f6c63430008140033",
}

// DexSpanWithFeeABI is the input ABI used to generate the binding from.
// Deprecated: Use DexSpanWithFeeMetaData.ABI instead.
var DexSpanWithFeeABI = DexSpanWithFeeMetaData.ABI

// DexSpanWithFeeBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use DexSpanWithFeeMetaData.Bin instead.
var DexSpanWithFeeBin = DexSpanWithFeeMetaData.Bin

// DeployDexSpanWithFee deploys a new Ethereum contract, binding an instance of DexSpanWithFee to it.
func DeployDexSpanWithFee(auth *bind.TransactOpts, backend bind.ContractBackend, _dexSpan common.Address) (common.Address, *types.Transaction, *DexSpanWithFee, error) {
	parsed, err := DexSpanWithFeeMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(DexSpanWithFeeBin), backend, _dexSpan)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &DexSpanWithFee{DexSpanWithFeeCaller: DexSpanWithFeeCaller{contract: contract}, DexSpanWithFeeTransactor: DexSpanWithFeeTransactor{contract: contract}, DexSpanWithFeeFilterer: DexSpanWithFeeFilterer{contract: contract}}, nil
}

// DexSpanWithFee is an auto generated Go binding around an Ethereum contract.
type DexSpanWithFee struct {
	DexSpanWithFeeCaller     // Read-only binding to the contract
	DexSpanWithFeeTransactor // Write-only binding to the contract
	DexSpanWithFeeFilterer   // Log filterer for contract events
}

// DexSpanWithFeeCaller is an auto generated read-only Go binding around an Ethereum contract.
type DexSpanWithFeeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanWithFeeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DexSpanWithFeeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanWithFeeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DexSpanWithFeeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanWithFeeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DexSpanWithFeeSession struct {
	Contract     *DexSpanWithFee   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DexSpanWithFeeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DexSpanWithFeeCallerSession struct {
	Contract *DexSpanWithFeeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// DexSpanWithFeeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DexSpanWithFeeTransactorSession struct {
	Contract     *DexSpanWithFeeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// DexSpanWithFeeRaw is an auto generated low-level Go binding around an Ethereum contract.
type DexSpanWithFeeRaw struct {
	Contract *DexSpanWithFee // Generic contract binding to access the raw methods on
}

// DexSpanWithFeeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DexSpanWithFeeCallerRaw struct {
	Contract *DexSpanWithFeeCaller // Generic read-only contract binding to access the raw methods on
}

// DexSpanWithFeeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DexSpanWithFeeTransactorRaw struct {
	Contract *DexSpanWithFeeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDexSpanWithFee creates a new instance of DexSpanWithFee, bound to a specific deployed contract.
func NewDexSpanWithFee(address common.Address, backend bind.ContractBackend) (*DexSpanWithFee, error) {
	contract, err := bindDexSpanWithFee(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DexSpanWithFee{DexSpanWithFeeCaller: DexSpanWithFeeCaller{contract: contract}, DexSpanWithFeeTransactor: DexSpanWithFeeTransactor{contract: contract}, DexSpanWithFeeFilterer: DexSpanWithFeeFilterer{contract: contract}}, nil
}

// NewDexSpanWithFeeCaller creates a new read-only instance of DexSpanWithFee, bound to a specific deployed contract.
func NewDexSpanWithFeeCaller(address common.Address, caller bind.ContractCaller) (*DexSpanWithFeeCaller, error) {
	contract, err := bindDexSpanWithFee(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DexSpanWithFeeCaller{contract: contract}, nil
}

// NewDexSpanWithFeeTransactor creates a new write-only instance of DexSpanWithFee, bound to a specific deployed contract.
func NewDexSpanWithFeeTransactor(address common.Address, transactor bind.ContractTransactor) (*DexSpanWithFeeTransactor, error) {
	contract, err := bindDexSpanWithFee(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DexSpanWithFeeTransactor{contract: contract}, nil
}

// NewDexSpanWithFeeFilterer creates a new log filterer instance of DexSpanWithFee, bound to a specific deployed contract.
func NewDexSpanWithFeeFilterer(address common.Address, filterer bind.ContractFilterer) (*DexSpanWithFeeFilterer, error) {
	contract, err := bindDexSpanWithFee(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DexSpanWithFeeFilterer{contract: contract}, nil
}

// bindDexSpanWithFee binds a generic wrapper to an already deployed contract.
func bindDexSpanWithFee(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DexSpanWithFeeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DexSpanWithFee *DexSpanWithFeeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DexSpanWithFee.Contract.DexSpanWithFeeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DexSpanWithFee *DexSpanWithFeeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.DexSpanWithFeeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DexSpanWithFee *DexSpanWithFeeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.DexSpanWithFeeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DexSpanWithFee *DexSpanWithFeeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DexSpanWithFee.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DexSpanWithFee *DexSpanWithFeeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DexSpanWithFee *DexSpanWithFeeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DexSpanWithFee.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _DexSpanWithFee.Contract.DEFAULTADMINROLE(&_DexSpanWithFee.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _DexSpanWithFee.Contract.DEFAULTADMINROLE(&_DexSpanWithFee.CallOpts)
}

// NATIVEADDRESS is a free data retrieval call binding the contract method 0xd5bcb610.
//
// Solidity: function NATIVE_ADDRESS() view returns(address)
func (_DexSpanWithFee *DexSpanWithFeeCaller) NATIVEADDRESS(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DexSpanWithFee.contract.Call(opts, &out, "NATIVE_ADDRESS")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NATIVEADDRESS is a free data retrieval call binding the contract method 0xd5bcb610.
//
// Solidity: function NATIVE_ADDRESS() view returns(address)
func (_DexSpanWithFee *DexSpanWithFeeSession) NATIVEADDRESS() (common.Address, error) {
	return _DexSpanWithFee.Contract.NATIVEADDRESS(&_DexSpanWithFee.CallOpts)
}

// NATIVEADDRESS is a free data retrieval call binding the contract method 0xd5bcb610.
//
// Solidity: function NATIVE_ADDRESS() view returns(address)
func (_DexSpanWithFee *DexSpanWithFeeCallerSession) NATIVEADDRESS() (common.Address, error) {
	return _DexSpanWithFee.Contract.NATIVEADDRESS(&_DexSpanWithFee.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeCaller) RESOURCESETTER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DexSpanWithFee.contract.Call(opts, &out, "RESOURCE_SETTER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeSession) RESOURCESETTER() ([32]byte, error) {
	return _DexSpanWithFee.Contract.RESOURCESETTER(&_DexSpanWithFee.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeCallerSession) RESOURCESETTER() ([32]byte, error) {
	return _DexSpanWithFee.Contract.RESOURCESETTER(&_DexSpanWithFee.CallOpts)
}

// Dexspan is a free data retrieval call binding the contract method 0x6cec044b.
//
// Solidity: function dexspan() view returns(address)
func (_DexSpanWithFee *DexSpanWithFeeCaller) Dexspan(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DexSpanWithFee.contract.Call(opts, &out, "dexspan")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Dexspan is a free data retrieval call binding the contract method 0x6cec044b.
//
// Solidity: function dexspan() view returns(address)
func (_DexSpanWithFee *DexSpanWithFeeSession) Dexspan() (common.Address, error) {
	return _DexSpanWithFee.Contract.Dexspan(&_DexSpanWithFee.CallOpts)
}

// Dexspan is a free data retrieval call binding the contract method 0x6cec044b.
//
// Solidity: function dexspan() view returns(address)
func (_DexSpanWithFee *DexSpanWithFeeCallerSession) Dexspan() (common.Address, error) {
	return _DexSpanWithFee.Contract.Dexspan(&_DexSpanWithFee.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _DexSpanWithFee.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _DexSpanWithFee.Contract.GetRoleAdmin(&_DexSpanWithFee.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DexSpanWithFee *DexSpanWithFeeCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _DexSpanWithFee.Contract.GetRoleAdmin(&_DexSpanWithFee.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DexSpanWithFee *DexSpanWithFeeCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _DexSpanWithFee.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DexSpanWithFee *DexSpanWithFeeSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _DexSpanWithFee.Contract.HasRole(&_DexSpanWithFee.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DexSpanWithFee *DexSpanWithFeeCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _DexSpanWithFee.Contract.HasRole(&_DexSpanWithFee.CallOpts, role, account)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DexSpanWithFee *DexSpanWithFeeCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _DexSpanWithFee.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DexSpanWithFee *DexSpanWithFeeSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _DexSpanWithFee.Contract.SupportsInterface(&_DexSpanWithFee.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DexSpanWithFee *DexSpanWithFeeCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _DexSpanWithFee.Contract.SupportsInterface(&_DexSpanWithFee.CallOpts, interfaceId)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.GrantRole(&_DexSpanWithFee.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.GrantRole(&_DexSpanWithFee.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.RenounceRole(&_DexSpanWithFee.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.RenounceRole(&_DexSpanWithFee.TransactOpts, role, account)
}

// Rescue is a paid mutator transaction binding the contract method 0x20ff430b.
//
// Solidity: function rescue(address token, address recipient, uint256 amount) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactor) Rescue(opts *bind.TransactOpts, token common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DexSpanWithFee.contract.Transact(opts, "rescue", token, recipient, amount)
}

// Rescue is a paid mutator transaction binding the contract method 0x20ff430b.
//
// Solidity: function rescue(address token, address recipient, uint256 amount) returns()
func (_DexSpanWithFee *DexSpanWithFeeSession) Rescue(token common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.Rescue(&_DexSpanWithFee.TransactOpts, token, recipient, amount)
}

// Rescue is a paid mutator transaction binding the contract method 0x20ff430b.
//
// Solidity: function rescue(address token, address recipient, uint256 amount) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactorSession) Rescue(token common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.Rescue(&_DexSpanWithFee.TransactOpts, token, recipient, amount)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.RevokeRole(&_DexSpanWithFee.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.RevokeRole(&_DexSpanWithFee.TransactOpts, role, account)
}

// SwapInSameChain is a paid mutator transaction binding the contract method 0xd4052ac8.
//
// Solidity: function swapInSameChain(address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx, address recipient, uint256 widgetID, address partnerAddress, uint256 partnerFee) payable returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactor) SwapInSameChain(opts *bind.TransactOpts, tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte, recipient common.Address, widgetID *big.Int, partnerAddress common.Address, partnerFee *big.Int) (*types.Transaction, error) {
	return _DexSpanWithFee.contract.Transact(opts, "swapInSameChain", tokens, amount, minReturn, flags, dataTx, recipient, widgetID, partnerAddress, partnerFee)
}

// SwapInSameChain is a paid mutator transaction binding the contract method 0xd4052ac8.
//
// Solidity: function swapInSameChain(address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx, address recipient, uint256 widgetID, address partnerAddress, uint256 partnerFee) payable returns()
func (_DexSpanWithFee *DexSpanWithFeeSession) SwapInSameChain(tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte, recipient common.Address, widgetID *big.Int, partnerAddress common.Address, partnerFee *big.Int) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.SwapInSameChain(&_DexSpanWithFee.TransactOpts, tokens, amount, minReturn, flags, dataTx, recipient, widgetID, partnerAddress, partnerFee)
}

// SwapInSameChain is a paid mutator transaction binding the contract method 0xd4052ac8.
//
// Solidity: function swapInSameChain(address[] tokens, uint256 amount, uint256 minReturn, uint256[] flags, bytes[] dataTx, address recipient, uint256 widgetID, address partnerAddress, uint256 partnerFee) payable returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactorSession) SwapInSameChain(tokens []common.Address, amount *big.Int, minReturn *big.Int, flags []*big.Int, dataTx [][]byte, recipient common.Address, widgetID *big.Int, partnerAddress common.Address, partnerFee *big.Int) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.SwapInSameChain(&_DexSpanWithFee.TransactOpts, tokens, amount, minReturn, flags, dataTx, recipient, widgetID, partnerAddress, partnerFee)
}

// UpdateDexspan is a paid mutator transaction binding the contract method 0x8756da22.
//
// Solidity: function updateDexspan(address _dexSpan) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactor) UpdateDexspan(opts *bind.TransactOpts, _dexSpan common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.contract.Transact(opts, "updateDexspan", _dexSpan)
}

// UpdateDexspan is a paid mutator transaction binding the contract method 0x8756da22.
//
// Solidity: function updateDexspan(address _dexSpan) returns()
func (_DexSpanWithFee *DexSpanWithFeeSession) UpdateDexspan(_dexSpan common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.UpdateDexspan(&_DexSpanWithFee.TransactOpts, _dexSpan)
}

// UpdateDexspan is a paid mutator transaction binding the contract method 0x8756da22.
//
// Solidity: function updateDexspan(address _dexSpan) returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactorSession) UpdateDexspan(_dexSpan common.Address) (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.UpdateDexspan(&_DexSpanWithFee.TransactOpts, _dexSpan)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DexSpanWithFee.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_DexSpanWithFee *DexSpanWithFeeSession) Receive() (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.Receive(&_DexSpanWithFee.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_DexSpanWithFee *DexSpanWithFeeTransactorSession) Receive() (*types.Transaction, error) {
	return _DexSpanWithFee.Contract.Receive(&_DexSpanWithFee.TransactOpts)
}

// DexSpanWithFeeRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the DexSpanWithFee contract.
type DexSpanWithFeeRoleAdminChangedIterator struct {
	Event *DexSpanWithFeeRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *DexSpanWithFeeRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DexSpanWithFeeRoleAdminChanged)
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
		it.Event = new(DexSpanWithFeeRoleAdminChanged)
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
func (it *DexSpanWithFeeRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DexSpanWithFeeRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DexSpanWithFeeRoleAdminChanged represents a RoleAdminChanged event raised by the DexSpanWithFee contract.
type DexSpanWithFeeRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_DexSpanWithFee *DexSpanWithFeeFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*DexSpanWithFeeRoleAdminChangedIterator, error) {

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

	logs, sub, err := _DexSpanWithFee.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &DexSpanWithFeeRoleAdminChangedIterator{contract: _DexSpanWithFee.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_DexSpanWithFee *DexSpanWithFeeFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *DexSpanWithFeeRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _DexSpanWithFee.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DexSpanWithFeeRoleAdminChanged)
				if err := _DexSpanWithFee.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_DexSpanWithFee *DexSpanWithFeeFilterer) ParseRoleAdminChanged(log types.Log) (*DexSpanWithFeeRoleAdminChanged, error) {
	event := new(DexSpanWithFeeRoleAdminChanged)
	if err := _DexSpanWithFee.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DexSpanWithFeeRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the DexSpanWithFee contract.
type DexSpanWithFeeRoleGrantedIterator struct {
	Event *DexSpanWithFeeRoleGranted // Event containing the contract specifics and raw log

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
func (it *DexSpanWithFeeRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DexSpanWithFeeRoleGranted)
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
		it.Event = new(DexSpanWithFeeRoleGranted)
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
func (it *DexSpanWithFeeRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DexSpanWithFeeRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DexSpanWithFeeRoleGranted represents a RoleGranted event raised by the DexSpanWithFee contract.
type DexSpanWithFeeRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_DexSpanWithFee *DexSpanWithFeeFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*DexSpanWithFeeRoleGrantedIterator, error) {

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

	logs, sub, err := _DexSpanWithFee.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &DexSpanWithFeeRoleGrantedIterator{contract: _DexSpanWithFee.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_DexSpanWithFee *DexSpanWithFeeFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *DexSpanWithFeeRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _DexSpanWithFee.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DexSpanWithFeeRoleGranted)
				if err := _DexSpanWithFee.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_DexSpanWithFee *DexSpanWithFeeFilterer) ParseRoleGranted(log types.Log) (*DexSpanWithFeeRoleGranted, error) {
	event := new(DexSpanWithFeeRoleGranted)
	if err := _DexSpanWithFee.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DexSpanWithFeeRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the DexSpanWithFee contract.
type DexSpanWithFeeRoleRevokedIterator struct {
	Event *DexSpanWithFeeRoleRevoked // Event containing the contract specifics and raw log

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
func (it *DexSpanWithFeeRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DexSpanWithFeeRoleRevoked)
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
		it.Event = new(DexSpanWithFeeRoleRevoked)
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
func (it *DexSpanWithFeeRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DexSpanWithFeeRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DexSpanWithFeeRoleRevoked represents a RoleRevoked event raised by the DexSpanWithFee contract.
type DexSpanWithFeeRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_DexSpanWithFee *DexSpanWithFeeFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*DexSpanWithFeeRoleRevokedIterator, error) {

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

	logs, sub, err := _DexSpanWithFee.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &DexSpanWithFeeRoleRevokedIterator{contract: _DexSpanWithFee.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_DexSpanWithFee *DexSpanWithFeeFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *DexSpanWithFeeRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _DexSpanWithFee.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DexSpanWithFeeRoleRevoked)
				if err := _DexSpanWithFee.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_DexSpanWithFee *DexSpanWithFeeFilterer) ParseRoleRevoked(log types.Log) (*DexSpanWithFeeRoleRevoked, error) {
	event := new(DexSpanWithFeeRoleRevoked)
	if err := _DexSpanWithFee.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
