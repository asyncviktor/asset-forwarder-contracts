// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package RouteTransferWrapper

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

// RouteTransferWrapperMetaData contains all meta data concerning the RouteTransferWrapper contract.
var RouteTransferWrapperMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"routeToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_gatewayContract\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_assetvault\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"feePayerAddress\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"ROUTE_TOKEN\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"assetvault\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"deposit\",\"inputs\":[{\"name\":\"_amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destChainId\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"routeRecipient\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"requestMetadata\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"fees\",\"inputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"gatewayContract\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIGateway\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRequestMetadata\",\"inputs\":[{\"name\":\"destGasLimit\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"destGasPrice\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"ackGasLimit\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"ackGasPrice\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"relayerFees\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"ackType\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"isReadCall\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"asmAddress\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"stateMutability\":\"pure\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"requestPackets\",\"inputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setDappMetadata\",\"inputs\":[{\"name\":\"feePayer\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"update\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"_assetvault\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_string\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"chainId\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"feeAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawFee\",\"inputs\":[{\"name\":\"tokenAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"address\",\"internalType\":\"addresspayable\"},{\"name\":\"gasLimit\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false}]",
	Bin: "0x60a06040523480156200001157600080fd5b5060405162002408380380620024088339810160408190526200003491620001ee565b6001600160a01b03848116608052600180546001600160a01b031916918516918217905560405163778ae5ed60e11b815263ef15cbda906200007b908490600401620002df565b6020604051808303816000875af11580156200009b573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190620000c1919062000314565b50600280546001600160a01b0319166001600160a01b038416179055620000ea600033620000f4565b505050506200032e565b6000828152602081815260408083206001600160a01b038516845290915290205460ff1662000191576000828152602081815260408083206001600160a01b03851684529091529020805460ff19166001179055620001503390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45b5050565b80516001600160a01b0381168114620001ad57600080fd5b919050565b634e487b7160e01b600052604160045260246000fd5b60005b83811015620001e5578181015183820152602001620001cb565b50506000910152565b600080600080608085870312156200020557600080fd5b620002108562000195565b9350620002206020860162000195565b9250620002306040860162000195565b60608601519092506001600160401b03808211156200024e57600080fd5b818701915087601f8301126200026357600080fd5b815181811115620002785762000278620001b2565b604051601f8201601f19908116603f01168101908382118183101715620002a357620002a3620001b2565b816040528281528a6020848701011115620002bd57600080fd5b620002d0836020830160208801620001c8565b979a9699509497505050505050565b602081526000825180602084015262000300816040850160208701620001c8565b601f01601f19169190910160400192915050565b6000602082840312156200032757600080fd5b5051919050565b6080516120b062000358600039600081816102f2015281816106b1015261073601526120b06000f3fe60806040526004361061010e5760003560e01c806391d14854116100a5578063e005cbbf11610074578063eb0cde1d11610059578063eb0cde1d1461038c578063ef15cbda146103b9578063fa54d501146103cc57600080fd5b8063e005cbbf14610334578063e88fc81d1461036c57600080fd5b806391d148541461027a578063a217fddf146102cb578063ad24714f146102e0578063d547741f1461031457600080fd5b806336568abe116100e157806336568abe146101d55780633d0633d0146101f55780636a754410146102155780638d0cbda51461022857600080fd5b806301ffc9a714610113578063248a9ca3146101485780632ee25c15146101865780632f2ff15d146101b3575b600080fd5b34801561011f57600080fd5b5061013361012e366004611675565b6103ec565b60405190151581526020015b60405180910390f35b34801561015457600080fd5b506101786101633660046116b7565b60009081526020819052604090206001015490565b60405190815260200161013f565b34801561019257600080fd5b506101a66101a13660046117e6565b610485565b60405161013f919061191f565b3480156101bf57600080fd5b506101d36101ce366004611954565b6104c3565b005b3480156101e157600080fd5b506101d36101f0366004611954565b6104ed565b34801561020157600080fd5b506101d3610210366004611984565b6105a5565b6101d3610223366004611a13565b610697565b34801561023457600080fd5b506002546102559073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200161013f565b34801561028657600080fd5b50610133610295366004611954565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b3480156102d757600080fd5b50610178600081565b3480156102ec57600080fd5b506102557f000000000000000000000000000000000000000000000000000000000000000081565b34801561032057600080fd5b506101d361032f366004611954565b6108cb565b34801561034057600080fd5b5061017861034f366004611ad9565b805160208183018101805160048252928201919093012091525481565b34801561037857600080fd5b506101d3610387366004611b0e565b6108f0565b34801561039857600080fd5b506001546102559073ffffffffffffffffffffffffffffffffffffffff1681565b6101d36103c7366004611ad9565b610b67565b3480156103d857600080fd5b506101a66103e7366004611ad9565b610c02565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b00000000000000000000000000000000000000000000000000000000148061047f57507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b606088888888888888886040516020016104a6989796959493929190611b54565b604051602081830303815290604052905098975050505050505050565b6000828152602081905260409020600101546104de81610ca7565b6104e88383610cb4565b505050565b73ffffffffffffffffffffffffffffffffffffffff81163314610597576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b6105a18282610da4565b5050565b60006105b081610ca7565b8560ff1660000361060057600280547fffffffffffffffffffffffff00000000000000000000000000000000000000001673ffffffffffffffffffffffffffffffffffffffff871617905561068f565b8560ff1660010361068f5760408051602080820183526000808352925191929161062e918891859101611c29565b6040516020818303038152906040529050806003866040516106509190611c57565b9081526020016040518091039020908161066a9190611d0c565b508360048660405161067c9190611c57565b9081526040519081900360200190205550505b505050505050565b6106d973ffffffffffffffffffffffffffffffffffffffff7f000000000000000000000000000000000000000000000000000000000000000016333088610e5b565b60006004856040516106eb9190611c57565b908152602001604051809103902054905080861161070b5761070b611e26565b6107158187611e84565b60025490965061075f9073ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000008116911688610f3d565b60006003866040516107719190611c57565b9081526020016040518091039020805461078a90611c73565b80601f01602080910402602001604051908101604052809291908181526020018280546107b690611c73565b80156108035780601f106107d857610100808354040283529160200191610803565b820191906000526020600020905b8154815290600101906020018083116107e657829003601f168201915b50505050509050805160000361081b5761081b611e26565b600180546040517f7bed470a00000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff90911691637bed470a91349161087e918c908b908b908e908c908b90600401611e97565b60206040518083038185885af115801561089c573d6000803e3d6000fd5b50505050506040513d601f19601f820116820180604052508101906108c19190611f35565b5050505050505050565b6000828152602081905260409020600101546108e681610ca7565b6104e88383610da4565b60006108fb81610ca7565b73ffffffffffffffffffffffffffffffffffffffff851673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee14610a945760405173ffffffffffffffffffffffffffffffffffffffff858116602483015260448201849052600091908716908590606401604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529181526020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fa9059cbb00000000000000000000000000000000000000000000000000000000179052516109e09190611c57565b60006040518083038160008787f1925050503d8060008114610a1e576040519150601f19603f3d011682016040523d82523d6000602084013e610a23565b606091505b5050905080610a8e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601660248201527f4661696c656420746f2073656e6420546f6b656e732100000000000000000000604482015260640161058e565b50610b60565b60008473ffffffffffffffffffffffffffffffffffffffff168484604051600060405180830381858888f193505050503d8060008114610af0576040519150601f19603f3d011682016040523d82523d6000602084013e610af5565b606091505b505090508061068f576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601360248201527f4661696c656420746f2073656e64204574682100000000000000000000000000604482015260640161058e565b5050505050565b6001546040517fef15cbda00000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff9091169063ef15cbda903490610bbf90859060040161191f565b60206040518083038185885af1158015610bdd573d6000803e3d6000fd5b50505050506040513d601f19601f820116820180604052508101906105a19190611f35565b805160208183018101805160038252928201919093012091528054610c2690611c73565b80601f0160208091040260200160405190810160405280929190818152602001828054610c5290611c73565b8015610c9f5780601f10610c7457610100808354040283529160200191610c9f565b820191906000526020600020905b815481529060010190602001808311610c8257829003601f168201915b505050505081565b610cb18133611036565b50565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166105a15760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055610d463390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16156105a15760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b60405173ffffffffffffffffffffffffffffffffffffffff80851660248301528316604482015260648101829052610f379085907f23b872dd00000000000000000000000000000000000000000000000000000000906084015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff00000000000000000000000000000000000000000000000000000000909316929092179091526110ee565b50505050565b6040517fdd62ed3e00000000000000000000000000000000000000000000000000000000815230600482015273ffffffffffffffffffffffffffffffffffffffff83811660248301526000919085169063dd62ed3e90604401602060405180830381865afa158015610fb3573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610fd79190611f35565b9050610f37847f095ea7b300000000000000000000000000000000000000000000000000000000856110098686611f4e565b60405173ffffffffffffffffffffffffffffffffffffffff90921660248301526044820152606401610eb5565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166105a157611074816111fd565b61107f83602061121c565b604051602001611090929190611f61565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a000000000000000000000000000000000000000000000000000000000825261058e9160040161191f565b6000611150826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff166114669092919063ffffffff16565b90508051600014806111715750808060200190518101906111719190611fe2565b6104e8576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f74207375636365656400000000000000000000000000000000000000000000606482015260840161058e565b606061047f73ffffffffffffffffffffffffffffffffffffffff831660145b6060600061122b836002611fff565b611236906002611f4e565b67ffffffffffffffff81111561124e5761124e61170c565b6040519080825280601f01601f191660200182016040528015611278576020820181803683370190505b5090507f3000000000000000000000000000000000000000000000000000000000000000816000815181106112af576112af612016565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f78000000000000000000000000000000000000000000000000000000000000008160018151811061131257611312612016565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a905350600061134e846002611fff565b611359906001611f4e565b90505b60018111156113f6577f303132333435363738396162636465660000000000000000000000000000000085600f166010811061139a5761139a612016565b1a60f81b8282815181106113b0576113b0612016565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c936113ef81612045565b905061135c565b50831561145f576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e74604482015260640161058e565b9392505050565b6060611475848460008561147d565b949350505050565b60608247101561150f576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c0000000000000000000000000000000000000000000000000000606482015260840161058e565b6000808673ffffffffffffffffffffffffffffffffffffffff1685876040516115389190611c57565b60006040518083038185875af1925050503d8060008114611575576040519150601f19603f3d011682016040523d82523d6000602084013e61157a565b606091505b509150915061158b87838387611596565b979650505050505050565b6060831561162c5782516000036116255773ffffffffffffffffffffffffffffffffffffffff85163b611625576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e7472616374000000604482015260640161058e565b5081611475565b61147583838151156116415781518083602001fd5b806040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161058e919061191f565b60006020828403121561168757600080fd5b81357fffffffff000000000000000000000000000000000000000000000000000000008116811461145f57600080fd5b6000602082840312156116c957600080fd5b5035919050565b803567ffffffffffffffff811681146116e857600080fd5b919050565b803560ff811681146116e857600080fd5b8015158114610cb157600080fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b600082601f83011261174c57600080fd5b813567ffffffffffffffff808211156117675761176761170c565b604051601f83017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0908116603f011681019082821181831017156117ad576117ad61170c565b816040528381528660208588010111156117c657600080fd5b836020870160208301376000602085830101528094505050505092915050565b600080600080600080600080610100898b03121561180357600080fd5b61180c896116d0565b975061181a60208a016116d0565b965061182860408a016116d0565b955061183660608a016116d0565b945060808901356fffffffffffffffffffffffffffffffff8116811461185b57600080fd5b935061186960a08a016116ed565b925060c0890135611879816116fe565b915060e089013567ffffffffffffffff81111561189557600080fd5b6118a18b828c0161173b565b9150509295985092959890939650565b60005b838110156118cc5781810151838201526020016118b4565b50506000910152565b600081518084526118ed8160208601602086016118b1565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b60208152600061145f60208301846118d5565b73ffffffffffffffffffffffffffffffffffffffff81168114610cb157600080fd5b6000806040838503121561196757600080fd5b82359150602083013561197981611932565b809150509250929050565b600080600080600060a0868803121561199c57600080fd5b6119a5866116ed565b945060208601356119b581611932565b9350604086013567ffffffffffffffff808211156119d257600080fd5b6119de89838a0161173b565b945060608801359150808211156119f457600080fd5b50611a018882890161173b565b95989497509295608001359392505050565b600080600080600060808688031215611a2b57600080fd5b85359450602086013567ffffffffffffffff80821115611a4a57600080fd5b611a5689838a0161173b565b95506040880135915080821115611a6c57600080fd5b818801915088601f830112611a8057600080fd5b813581811115611a8f57600080fd5b896020828501011115611aa157600080fd5b602083019550809450506060880135915080821115611abf57600080fd5b50611acc8882890161173b565b9150509295509295909350565b600060208284031215611aeb57600080fd5b813567ffffffffffffffff811115611b0257600080fd5b6114758482850161173b565b60008060008060808587031215611b2457600080fd5b8435611b2f81611932565b93506020850135611b3f81611932565b93969395505050506040820135916060013590565b60007fffffffffffffffff000000000000000000000000000000000000000000000000808b60c01b168352808a60c01b166008840152808960c01b166010840152808860c01b166018840152507fffffffffffffffffffffffffffffffff000000000000000000000000000000008660801b1660208301527fff000000000000000000000000000000000000000000000000000000000000008560f81b16603083015283151560f81b60318301528251611c158160328501602087016118b1565b919091016032019998505050505050505050565b604081526000611c3c60408301856118d5565b8281036020840152611c4e81856118d5565b95945050505050565b60008251611c698184602087016118b1565b9190910192915050565b600181811c90821680611c8757607f821691505b602082108103611cc0577f4e487b7100000000000000000000000000000000000000000000000000000000600052602260045260246000fd5b50919050565b601f8211156104e857600081815260208120601f850160051c81016020861015611ced5750805b601f850160051c820191505b8181101561068f57828155600101611cf9565b815167ffffffffffffffff811115611d2657611d2661170c565b611d3a81611d348454611c73565b84611cc6565b602080601f831160018114611d8d5760008415611d575750858301515b7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600386901b1c1916600185901b17855561068f565b6000858152602081207fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08616915b82811015611dda57888601518255948401946001909101908401611dbb565b5085821015611e1657878501517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff600388901b60f8161c191681555b5050505050600190811b01905550565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052600160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b8181038181111561047f5761047f611e55565b87815286602082015260c060408201528460c0820152848660e0830137600060e0868301015260007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0601f870116820160e0838203016060840152611eff60e08201876118d5565b90508281036080840152611f1381866118d5565b905082810360a0840152611f2781856118d5565b9a9950505050505050505050565b600060208284031215611f4757600080fd5b5051919050565b8082018082111561047f5761047f611e55565b7f416363657373436f6e74726f6c3a206163636f756e7420000000000000000000815260008351611f998160178501602088016118b1565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351611fd68160288401602088016118b1565b01602801949350505050565b600060208284031215611ff457600080fd5b815161145f816116fe565b808202811582820484141761047f5761047f611e55565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b60008161205457612054611e55565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fea264697066735822122078f301b0549a2605ec906dada66de4d64c009f0f85e38c388f102fef53285c5364736f6c63430008150033",
}

// RouteTransferWrapperABI is the input ABI used to generate the binding from.
// Deprecated: Use RouteTransferWrapperMetaData.ABI instead.
var RouteTransferWrapperABI = RouteTransferWrapperMetaData.ABI

// RouteTransferWrapperBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use RouteTransferWrapperMetaData.Bin instead.
var RouteTransferWrapperBin = RouteTransferWrapperMetaData.Bin

// DeployRouteTransferWrapper deploys a new Ethereum contract, binding an instance of RouteTransferWrapper to it.
func DeployRouteTransferWrapper(auth *bind.TransactOpts, backend bind.ContractBackend, routeToken common.Address, _gatewayContract common.Address, _assetvault common.Address, feePayerAddress string) (common.Address, *types.Transaction, *RouteTransferWrapper, error) {
	parsed, err := RouteTransferWrapperMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(RouteTransferWrapperBin), backend, routeToken, _gatewayContract, _assetvault, feePayerAddress)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &RouteTransferWrapper{RouteTransferWrapperCaller: RouteTransferWrapperCaller{contract: contract}, RouteTransferWrapperTransactor: RouteTransferWrapperTransactor{contract: contract}, RouteTransferWrapperFilterer: RouteTransferWrapperFilterer{contract: contract}}, nil
}

// RouteTransferWrapper is an auto generated Go binding around an Ethereum contract.
type RouteTransferWrapper struct {
	RouteTransferWrapperCaller     // Read-only binding to the contract
	RouteTransferWrapperTransactor // Write-only binding to the contract
	RouteTransferWrapperFilterer   // Log filterer for contract events
}

// RouteTransferWrapperCaller is an auto generated read-only Go binding around an Ethereum contract.
type RouteTransferWrapperCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RouteTransferWrapperTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RouteTransferWrapperTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RouteTransferWrapperFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RouteTransferWrapperFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RouteTransferWrapperSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RouteTransferWrapperSession struct {
	Contract     *RouteTransferWrapper // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// RouteTransferWrapperCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RouteTransferWrapperCallerSession struct {
	Contract *RouteTransferWrapperCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// RouteTransferWrapperTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RouteTransferWrapperTransactorSession struct {
	Contract     *RouteTransferWrapperTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// RouteTransferWrapperRaw is an auto generated low-level Go binding around an Ethereum contract.
type RouteTransferWrapperRaw struct {
	Contract *RouteTransferWrapper // Generic contract binding to access the raw methods on
}

// RouteTransferWrapperCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RouteTransferWrapperCallerRaw struct {
	Contract *RouteTransferWrapperCaller // Generic read-only contract binding to access the raw methods on
}

// RouteTransferWrapperTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RouteTransferWrapperTransactorRaw struct {
	Contract *RouteTransferWrapperTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRouteTransferWrapper creates a new instance of RouteTransferWrapper, bound to a specific deployed contract.
func NewRouteTransferWrapper(address common.Address, backend bind.ContractBackend) (*RouteTransferWrapper, error) {
	contract, err := bindRouteTransferWrapper(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RouteTransferWrapper{RouteTransferWrapperCaller: RouteTransferWrapperCaller{contract: contract}, RouteTransferWrapperTransactor: RouteTransferWrapperTransactor{contract: contract}, RouteTransferWrapperFilterer: RouteTransferWrapperFilterer{contract: contract}}, nil
}

// NewRouteTransferWrapperCaller creates a new read-only instance of RouteTransferWrapper, bound to a specific deployed contract.
func NewRouteTransferWrapperCaller(address common.Address, caller bind.ContractCaller) (*RouteTransferWrapperCaller, error) {
	contract, err := bindRouteTransferWrapper(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RouteTransferWrapperCaller{contract: contract}, nil
}

// NewRouteTransferWrapperTransactor creates a new write-only instance of RouteTransferWrapper, bound to a specific deployed contract.
func NewRouteTransferWrapperTransactor(address common.Address, transactor bind.ContractTransactor) (*RouteTransferWrapperTransactor, error) {
	contract, err := bindRouteTransferWrapper(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RouteTransferWrapperTransactor{contract: contract}, nil
}

// NewRouteTransferWrapperFilterer creates a new log filterer instance of RouteTransferWrapper, bound to a specific deployed contract.
func NewRouteTransferWrapperFilterer(address common.Address, filterer bind.ContractFilterer) (*RouteTransferWrapperFilterer, error) {
	contract, err := bindRouteTransferWrapper(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RouteTransferWrapperFilterer{contract: contract}, nil
}

// bindRouteTransferWrapper binds a generic wrapper to an already deployed contract.
func bindRouteTransferWrapper(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RouteTransferWrapperMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RouteTransferWrapper *RouteTransferWrapperRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RouteTransferWrapper.Contract.RouteTransferWrapperCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RouteTransferWrapper *RouteTransferWrapperRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.RouteTransferWrapperTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RouteTransferWrapper *RouteTransferWrapperRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.RouteTransferWrapperTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RouteTransferWrapper *RouteTransferWrapperCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RouteTransferWrapper.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RouteTransferWrapper *RouteTransferWrapperTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RouteTransferWrapper *RouteTransferWrapperTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RouteTransferWrapper *RouteTransferWrapperSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _RouteTransferWrapper.Contract.DEFAULTADMINROLE(&_RouteTransferWrapper.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _RouteTransferWrapper.Contract.DEFAULTADMINROLE(&_RouteTransferWrapper.CallOpts)
}

// ROUTETOKEN is a free data retrieval call binding the contract method 0xad24714f.
//
// Solidity: function ROUTE_TOKEN() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) ROUTETOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "ROUTE_TOKEN")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ROUTETOKEN is a free data retrieval call binding the contract method 0xad24714f.
//
// Solidity: function ROUTE_TOKEN() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperSession) ROUTETOKEN() (common.Address, error) {
	return _RouteTransferWrapper.Contract.ROUTETOKEN(&_RouteTransferWrapper.CallOpts)
}

// ROUTETOKEN is a free data retrieval call binding the contract method 0xad24714f.
//
// Solidity: function ROUTE_TOKEN() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) ROUTETOKEN() (common.Address, error) {
	return _RouteTransferWrapper.Contract.ROUTETOKEN(&_RouteTransferWrapper.CallOpts)
}

// Assetvault is a free data retrieval call binding the contract method 0x8d0cbda5.
//
// Solidity: function assetvault() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) Assetvault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "assetvault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Assetvault is a free data retrieval call binding the contract method 0x8d0cbda5.
//
// Solidity: function assetvault() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperSession) Assetvault() (common.Address, error) {
	return _RouteTransferWrapper.Contract.Assetvault(&_RouteTransferWrapper.CallOpts)
}

// Assetvault is a free data retrieval call binding the contract method 0x8d0cbda5.
//
// Solidity: function assetvault() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) Assetvault() (common.Address, error) {
	return _RouteTransferWrapper.Contract.Assetvault(&_RouteTransferWrapper.CallOpts)
}

// Fees is a free data retrieval call binding the contract method 0xe005cbbf.
//
// Solidity: function fees(string ) view returns(uint256)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) Fees(opts *bind.CallOpts, arg0 string) (*big.Int, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "fees", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fees is a free data retrieval call binding the contract method 0xe005cbbf.
//
// Solidity: function fees(string ) view returns(uint256)
func (_RouteTransferWrapper *RouteTransferWrapperSession) Fees(arg0 string) (*big.Int, error) {
	return _RouteTransferWrapper.Contract.Fees(&_RouteTransferWrapper.CallOpts, arg0)
}

// Fees is a free data retrieval call binding the contract method 0xe005cbbf.
//
// Solidity: function fees(string ) view returns(uint256)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) Fees(arg0 string) (*big.Int, error) {
	return _RouteTransferWrapper.Contract.Fees(&_RouteTransferWrapper.CallOpts, arg0)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) GatewayContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "gatewayContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperSession) GatewayContract() (common.Address, error) {
	return _RouteTransferWrapper.Contract.GatewayContract(&_RouteTransferWrapper.CallOpts)
}

// GatewayContract is a free data retrieval call binding the contract method 0xeb0cde1d.
//
// Solidity: function gatewayContract() view returns(address)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) GatewayContract() (common.Address, error) {
	return _RouteTransferWrapper.Contract.GatewayContract(&_RouteTransferWrapper.CallOpts)
}

// GetRequestMetadata is a free data retrieval call binding the contract method 0x2ee25c15.
//
// Solidity: function getRequestMetadata(uint64 destGasLimit, uint64 destGasPrice, uint64 ackGasLimit, uint64 ackGasPrice, uint128 relayerFees, uint8 ackType, bool isReadCall, string asmAddress) pure returns(bytes)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) GetRequestMetadata(opts *bind.CallOpts, destGasLimit uint64, destGasPrice uint64, ackGasLimit uint64, ackGasPrice uint64, relayerFees *big.Int, ackType uint8, isReadCall bool, asmAddress string) ([]byte, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "getRequestMetadata", destGasLimit, destGasPrice, ackGasLimit, ackGasPrice, relayerFees, ackType, isReadCall, asmAddress)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// GetRequestMetadata is a free data retrieval call binding the contract method 0x2ee25c15.
//
// Solidity: function getRequestMetadata(uint64 destGasLimit, uint64 destGasPrice, uint64 ackGasLimit, uint64 ackGasPrice, uint128 relayerFees, uint8 ackType, bool isReadCall, string asmAddress) pure returns(bytes)
func (_RouteTransferWrapper *RouteTransferWrapperSession) GetRequestMetadata(destGasLimit uint64, destGasPrice uint64, ackGasLimit uint64, ackGasPrice uint64, relayerFees *big.Int, ackType uint8, isReadCall bool, asmAddress string) ([]byte, error) {
	return _RouteTransferWrapper.Contract.GetRequestMetadata(&_RouteTransferWrapper.CallOpts, destGasLimit, destGasPrice, ackGasLimit, ackGasPrice, relayerFees, ackType, isReadCall, asmAddress)
}

// GetRequestMetadata is a free data retrieval call binding the contract method 0x2ee25c15.
//
// Solidity: function getRequestMetadata(uint64 destGasLimit, uint64 destGasPrice, uint64 ackGasLimit, uint64 ackGasPrice, uint128 relayerFees, uint8 ackType, bool isReadCall, string asmAddress) pure returns(bytes)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) GetRequestMetadata(destGasLimit uint64, destGasPrice uint64, ackGasLimit uint64, ackGasPrice uint64, relayerFees *big.Int, ackType uint8, isReadCall bool, asmAddress string) ([]byte, error) {
	return _RouteTransferWrapper.Contract.GetRequestMetadata(&_RouteTransferWrapper.CallOpts, destGasLimit, destGasPrice, ackGasLimit, ackGasPrice, relayerFees, ackType, isReadCall, asmAddress)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RouteTransferWrapper *RouteTransferWrapperSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _RouteTransferWrapper.Contract.GetRoleAdmin(&_RouteTransferWrapper.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _RouteTransferWrapper.Contract.GetRoleAdmin(&_RouteTransferWrapper.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RouteTransferWrapper *RouteTransferWrapperSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _RouteTransferWrapper.Contract.HasRole(&_RouteTransferWrapper.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _RouteTransferWrapper.Contract.HasRole(&_RouteTransferWrapper.CallOpts, role, account)
}

// RequestPackets is a free data retrieval call binding the contract method 0xfa54d501.
//
// Solidity: function requestPackets(string ) view returns(bytes)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) RequestPackets(opts *bind.CallOpts, arg0 string) ([]byte, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "requestPackets", arg0)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// RequestPackets is a free data retrieval call binding the contract method 0xfa54d501.
//
// Solidity: function requestPackets(string ) view returns(bytes)
func (_RouteTransferWrapper *RouteTransferWrapperSession) RequestPackets(arg0 string) ([]byte, error) {
	return _RouteTransferWrapper.Contract.RequestPackets(&_RouteTransferWrapper.CallOpts, arg0)
}

// RequestPackets is a free data retrieval call binding the contract method 0xfa54d501.
//
// Solidity: function requestPackets(string ) view returns(bytes)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) RequestPackets(arg0 string) ([]byte, error) {
	return _RouteTransferWrapper.Contract.RequestPackets(&_RouteTransferWrapper.CallOpts, arg0)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RouteTransferWrapper *RouteTransferWrapperCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _RouteTransferWrapper.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RouteTransferWrapper *RouteTransferWrapperSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _RouteTransferWrapper.Contract.SupportsInterface(&_RouteTransferWrapper.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_RouteTransferWrapper *RouteTransferWrapperCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _RouteTransferWrapper.Contract.SupportsInterface(&_RouteTransferWrapper.CallOpts, interfaceId)
}

// Deposit is a paid mutator transaction binding the contract method 0x6a754410.
//
// Solidity: function deposit(uint256 _amount, string destChainId, string routeRecipient, bytes requestMetadata) payable returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactor) Deposit(opts *bind.TransactOpts, _amount *big.Int, destChainId string, routeRecipient string, requestMetadata []byte) (*types.Transaction, error) {
	return _RouteTransferWrapper.contract.Transact(opts, "deposit", _amount, destChainId, routeRecipient, requestMetadata)
}

// Deposit is a paid mutator transaction binding the contract method 0x6a754410.
//
// Solidity: function deposit(uint256 _amount, string destChainId, string routeRecipient, bytes requestMetadata) payable returns()
func (_RouteTransferWrapper *RouteTransferWrapperSession) Deposit(_amount *big.Int, destChainId string, routeRecipient string, requestMetadata []byte) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.Deposit(&_RouteTransferWrapper.TransactOpts, _amount, destChainId, routeRecipient, requestMetadata)
}

// Deposit is a paid mutator transaction binding the contract method 0x6a754410.
//
// Solidity: function deposit(uint256 _amount, string destChainId, string routeRecipient, bytes requestMetadata) payable returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactorSession) Deposit(_amount *big.Int, destChainId string, routeRecipient string, requestMetadata []byte) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.Deposit(&_RouteTransferWrapper.TransactOpts, _amount, destChainId, routeRecipient, requestMetadata)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.GrantRole(&_RouteTransferWrapper.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.GrantRole(&_RouteTransferWrapper.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.RenounceRole(&_RouteTransferWrapper.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.RenounceRole(&_RouteTransferWrapper.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.RevokeRole(&_RouteTransferWrapper.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.RevokeRole(&_RouteTransferWrapper.TransactOpts, role, account)
}

// SetDappMetadata is a paid mutator transaction binding the contract method 0xef15cbda.
//
// Solidity: function setDappMetadata(string feePayer) payable returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactor) SetDappMetadata(opts *bind.TransactOpts, feePayer string) (*types.Transaction, error) {
	return _RouteTransferWrapper.contract.Transact(opts, "setDappMetadata", feePayer)
}

// SetDappMetadata is a paid mutator transaction binding the contract method 0xef15cbda.
//
// Solidity: function setDappMetadata(string feePayer) payable returns()
func (_RouteTransferWrapper *RouteTransferWrapperSession) SetDappMetadata(feePayer string) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.SetDappMetadata(&_RouteTransferWrapper.TransactOpts, feePayer)
}

// SetDappMetadata is a paid mutator transaction binding the contract method 0xef15cbda.
//
// Solidity: function setDappMetadata(string feePayer) payable returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactorSession) SetDappMetadata(feePayer string) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.SetDappMetadata(&_RouteTransferWrapper.TransactOpts, feePayer)
}

// Update is a paid mutator transaction binding the contract method 0x3d0633d0.
//
// Solidity: function update(uint8 index, address _assetvault, string _string, string chainId, uint256 feeAmount) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactor) Update(opts *bind.TransactOpts, index uint8, _assetvault common.Address, _string string, chainId string, feeAmount *big.Int) (*types.Transaction, error) {
	return _RouteTransferWrapper.contract.Transact(opts, "update", index, _assetvault, _string, chainId, feeAmount)
}

// Update is a paid mutator transaction binding the contract method 0x3d0633d0.
//
// Solidity: function update(uint8 index, address _assetvault, string _string, string chainId, uint256 feeAmount) returns()
func (_RouteTransferWrapper *RouteTransferWrapperSession) Update(index uint8, _assetvault common.Address, _string string, chainId string, feeAmount *big.Int) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.Update(&_RouteTransferWrapper.TransactOpts, index, _assetvault, _string, chainId, feeAmount)
}

// Update is a paid mutator transaction binding the contract method 0x3d0633d0.
//
// Solidity: function update(uint8 index, address _assetvault, string _string, string chainId, uint256 feeAmount) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactorSession) Update(index uint8, _assetvault common.Address, _string string, chainId string, feeAmount *big.Int) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.Update(&_RouteTransferWrapper.TransactOpts, index, _assetvault, _string, chainId, feeAmount)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xe88fc81d.
//
// Solidity: function withdrawFee(address tokenAddress, address recipient, uint256 gasLimit, uint256 amount) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactor) WithdrawFee(opts *bind.TransactOpts, tokenAddress common.Address, recipient common.Address, gasLimit *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _RouteTransferWrapper.contract.Transact(opts, "withdrawFee", tokenAddress, recipient, gasLimit, amount)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xe88fc81d.
//
// Solidity: function withdrawFee(address tokenAddress, address recipient, uint256 gasLimit, uint256 amount) returns()
func (_RouteTransferWrapper *RouteTransferWrapperSession) WithdrawFee(tokenAddress common.Address, recipient common.Address, gasLimit *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.WithdrawFee(&_RouteTransferWrapper.TransactOpts, tokenAddress, recipient, gasLimit, amount)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xe88fc81d.
//
// Solidity: function withdrawFee(address tokenAddress, address recipient, uint256 gasLimit, uint256 amount) returns()
func (_RouteTransferWrapper *RouteTransferWrapperTransactorSession) WithdrawFee(tokenAddress common.Address, recipient common.Address, gasLimit *big.Int, amount *big.Int) (*types.Transaction, error) {
	return _RouteTransferWrapper.Contract.WithdrawFee(&_RouteTransferWrapper.TransactOpts, tokenAddress, recipient, gasLimit, amount)
}

// RouteTransferWrapperRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the RouteTransferWrapper contract.
type RouteTransferWrapperRoleAdminChangedIterator struct {
	Event *RouteTransferWrapperRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *RouteTransferWrapperRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RouteTransferWrapperRoleAdminChanged)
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
		it.Event = new(RouteTransferWrapperRoleAdminChanged)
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
func (it *RouteTransferWrapperRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RouteTransferWrapperRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RouteTransferWrapperRoleAdminChanged represents a RoleAdminChanged event raised by the RouteTransferWrapper contract.
type RouteTransferWrapperRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*RouteTransferWrapperRoleAdminChangedIterator, error) {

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

	logs, sub, err := _RouteTransferWrapper.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &RouteTransferWrapperRoleAdminChangedIterator{contract: _RouteTransferWrapper.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *RouteTransferWrapperRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _RouteTransferWrapper.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RouteTransferWrapperRoleAdminChanged)
				if err := _RouteTransferWrapper.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) ParseRoleAdminChanged(log types.Log) (*RouteTransferWrapperRoleAdminChanged, error) {
	event := new(RouteTransferWrapperRoleAdminChanged)
	if err := _RouteTransferWrapper.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RouteTransferWrapperRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the RouteTransferWrapper contract.
type RouteTransferWrapperRoleGrantedIterator struct {
	Event *RouteTransferWrapperRoleGranted // Event containing the contract specifics and raw log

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
func (it *RouteTransferWrapperRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RouteTransferWrapperRoleGranted)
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
		it.Event = new(RouteTransferWrapperRoleGranted)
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
func (it *RouteTransferWrapperRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RouteTransferWrapperRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RouteTransferWrapperRoleGranted represents a RoleGranted event raised by the RouteTransferWrapper contract.
type RouteTransferWrapperRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*RouteTransferWrapperRoleGrantedIterator, error) {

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

	logs, sub, err := _RouteTransferWrapper.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &RouteTransferWrapperRoleGrantedIterator{contract: _RouteTransferWrapper.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *RouteTransferWrapperRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _RouteTransferWrapper.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RouteTransferWrapperRoleGranted)
				if err := _RouteTransferWrapper.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) ParseRoleGranted(log types.Log) (*RouteTransferWrapperRoleGranted, error) {
	event := new(RouteTransferWrapperRoleGranted)
	if err := _RouteTransferWrapper.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RouteTransferWrapperRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the RouteTransferWrapper contract.
type RouteTransferWrapperRoleRevokedIterator struct {
	Event *RouteTransferWrapperRoleRevoked // Event containing the contract specifics and raw log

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
func (it *RouteTransferWrapperRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RouteTransferWrapperRoleRevoked)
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
		it.Event = new(RouteTransferWrapperRoleRevoked)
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
func (it *RouteTransferWrapperRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RouteTransferWrapperRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RouteTransferWrapperRoleRevoked represents a RoleRevoked event raised by the RouteTransferWrapper contract.
type RouteTransferWrapperRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*RouteTransferWrapperRoleRevokedIterator, error) {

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

	logs, sub, err := _RouteTransferWrapper.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &RouteTransferWrapperRoleRevokedIterator{contract: _RouteTransferWrapper.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *RouteTransferWrapperRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _RouteTransferWrapper.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RouteTransferWrapperRoleRevoked)
				if err := _RouteTransferWrapper.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_RouteTransferWrapper *RouteTransferWrapperFilterer) ParseRoleRevoked(log types.Log) (*RouteTransferWrapperRoleRevoked, error) {
	event := new(RouteTransferWrapperRoleRevoked)
	if err := _RouteTransferWrapper.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
