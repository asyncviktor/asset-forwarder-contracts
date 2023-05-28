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
	RelayerFeePct *big.Int
	DepositId     *big.Int
	DestToken     common.Address
	Recipient     []byte
	Depositor     []byte
	RouterAddress []byte
}

// VoyagerMetaData contains all meta data concerning the Voyager contract.
var VoyagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_wrappedNativeTokenAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"MessageAlreadyExecuted\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"originChainId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"int64\",\"name\":\"relayerFeePct\",\"type\":\"int64\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"}],\"name\":\"FundsDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"messageHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"routerAddress\",\"type\":\"bytes\"}],\"name\":\"FundsPaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_TRANSFER_SIZE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSER\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"RESOURCE_SETTER\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositNonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"executeRecord\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"srcChainId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"relayerFeePct\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"depositId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"depositor\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"routerAddress\",\"type\":\"bytes\"}],\"internalType\":\"structIVoyager.RelayData\",\"name\":\"relayData\",\"type\":\"tuple\"}],\"name\":\"iRelay\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"destChainIdBytes\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"recipient\",\"type\":\"bytes\"},{\"internalType\":\"address\",\"name\":\"srcToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"int64\",\"name\":\"relayerFeePct\",\"type\":\"int64\"}],\"name\":\"iSend\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"rescue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wrappedNativeToken\",\"outputs\":[{\"internalType\":\"contractIWETH\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60a06040523480156200001157600080fd5b50604051620022f1380380620022f183398101604081905262000034916200016a565b6001805461ffff1916811790556001600160a01b0381166080526200005b600033620000ba565b620000877f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07833620000ba565b620000b37f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c33620000ba565b506200019c565b620000c68282620000ca565b5050565b6000828152602081815260408083206001600160a01b038516845290915290205460ff16620000c6576000828152602081815260408083206001600160a01b03851684529091529020805460ff19166001179055620001263390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b6000602082840312156200017d57600080fd5b81516001600160a01b03811681146200019557600080fd5b9392505050565b608051612116620001db600039600081816101900152818161060d015281816106d601528181610af30152818161128d01526112e301526121166000f3fe6080604052600436106101445760003560e01c80638456cb59116100c0578063db618e2a11610074578063de35f5cb11610059578063de35f5cb146103e2578063fabaec37146103f8578063fd5ad37c1461040b57600080fd5b8063db618e2a1461038b578063ddd224f1146103bf57600080fd5b8063a217fddf116100a5578063a217fddf14610322578063d547741f14610337578063d9dc86941461035757600080fd5b80638456cb59146102bc57806391d14854146102d157600080fd5b80632f2ff15d116101175780633f4ba83a116100fc5780633f4ba83a1461026a5780635c975abb1461027f578063839006f21461029c57600080fd5b80632f2ff15d1461022a57806336568abe1461024a57600080fd5b806301ffc9a71461014957806317fcb39b1461017e578063248a9ca3146101d757806326d1172a14610215575b600080fd5b34801561015557600080fd5b506101696101643660046119d3565b61043b565b60405190151581526020015b60405180910390f35b34801561018a57600080fd5b506101b27f000000000000000000000000000000000000000000000000000000000000000081565b60405173ffffffffffffffffffffffffffffffffffffffff9091168152602001610175565b3480156101e357600080fd5b506102076101f2366004611a15565b60009081526020819052604090206001015490565b604051908152602001610175565b610228610223366004611a57565b6104d4565b005b34801561023657600080fd5b50610228610245366004611b07565b610812565b34801561025657600080fd5b50610228610265366004611b07565b61083c565b34801561027657600080fd5b506102286108ef565b34801561028b57600080fd5b50600154610100900460ff16610169565b3480156102a857600080fd5b506102286102b7366004611b33565b61092c565b3480156102c857600080fd5b50610228610a42565b3480156102dd57600080fd5b506101696102ec366004611b07565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b34801561032e57600080fd5b50610207600081565b34801561034357600080fd5b50610228610352366004611b07565b610a7c565b34801561036357600080fd5b506102077f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b34801561039757600080fd5b506102077f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b3480156103cb57600080fd5b506102076ec097ce7bc90715b34b9f100000000081565b3480156103ee57600080fd5b5061020760025481565b610228610406366004611c52565b610aa1565b34801561041757600080fd5b50610169610426366004611a15565b60036020526000908152604090205460ff1681565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b0000000000000000000000000000000000000000000000000000000014806104ce57507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b6104dc610d2c565b610509600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610511610d9a565b6706f05b59d3b200006105268260070b610e0c565b10610592576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601360248201527f496e76616c69642072656c61796572206665650000000000000000000000000060448201526064015b60405180910390fd5b6ec097ce7bc90715b34b9f100000000082111561060b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f416d6f756e7420746f6f206c61726765000000000000000000000000000000006044820152606401610589565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff168373ffffffffffffffffffffffffffffffffffffffff161480156106665750600034115b1561075a578134146106d4576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601b60248201527f6d73672e76616c7565206d757374206d6174636820616d6f756e7400000000006044820152606401610589565b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1663d0e30db0346040518263ffffffff1660e01b81526004016000604051808303818588803b15801561073c57600080fd5b505af1158015610750573d6000803e3d6000fd5b505050505061077c565b61077c73ffffffffffffffffffffffffffffffffffffffff8416333085610e23565b600280546000918261078d83611d70565b9091555090507f99f98099e0db79801cb9821f6ccfd8ea7abdd2ee8ae98f397a66bb0b48192d3c8346898585898c8c336040516107d299989796959493929190611da8565b60405180910390a15061080a600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b505050505050565b60008281526020819052604090206001015461082d81610f05565b6108378383610f0f565b505050565b73ffffffffffffffffffffffffffffffffffffffff811633146108e1576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c6600000000000000000000000000000000006064820152608401610589565b6108eb8282610fff565b5050565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c61091981610f05565b6109216110b6565b610929611127565b50565b610934610d2c565b610961600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b6040517f70a08231000000000000000000000000000000000000000000000000000000008152306004820152610a1390339073ffffffffffffffffffffffffffffffffffffffff8416906370a0823190602401602060405180830381865afa1580156109d1573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906109f59190611e46565b73ffffffffffffffffffffffffffffffffffffffff841691906111a4565b610929600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c610a6c81610f05565b610a74610d9a565b6109296111fa565b600082815260208190526040902060010154610a9781610f05565b6108378383610fff565b610aa9610d2c565b610ad6600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610ade610d9a565b6000610aef8260a001516014015190565b90507f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff16826080015173ffffffffffffffffffffffffffffffffffffffff1603610b885781516080830151610b759173ffffffffffffffffffffffffffffffffffffffff9091169033903090610e23565b610b83818360000151611256565b610bb5565b81516080830151610bb59173ffffffffffffffffffffffffffffffffffffffff9091169033908490610e23565b5080516020808301516040808501516060860151608087015160a088015160c08901519451600098610bed9890979691869101611ecd565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe081840301815291815281516020928301206000818152600390935291205490915060ff1615610c6d576040517f7448c64c00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260036020526040812080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055600280549082610cb383611d70565b9091555090507f91a2a988bb33c9f166372a73e2280950340fb0f04c64f58b7addfcfd660f99e182334660e0870151604051610cf3949392918791611f3f565b60405180910390a15050610929600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b60015460ff16610d98576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c006044820152606401610589565b565b600154610100900460ff1615610d98576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a20706175736564000000000000000000000000000000006044820152606401610589565b600080821215610e1f57816000036104ce565b5090565b60405173ffffffffffffffffffffffffffffffffffffffff80851660248301528316604482015260648101829052610eff9085907f23b872dd00000000000000000000000000000000000000000000000000000000906084015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090931692909217909152611397565b50505050565b61092981336114a3565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166108eb5760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00166001179055610fa13390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16156108eb5760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b600154610100900460ff16610d98576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601460248201527f5061757361626c653a206e6f74207061757365640000000000000000000000006044820152606401610589565b61112f6110b6565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff1690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b60405173ffffffffffffffffffffffffffffffffffffffff83166024820152604481018290526108379084907fa9059cbb0000000000000000000000000000000000000000000000000000000090606401610e7d565b611202610d9a565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a25861117a3390565b73ffffffffffffffffffffffffffffffffffffffff82163b156112b4576108eb73ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000001683836111a4565b6040517f2e1a7d4d000000000000000000000000000000000000000000000000000000008152600481018290527f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff1690632e1a7d4d90602401600060405180830381600087803b15801561133c57600080fd5b505af1158015611350573d6000803e3d6000fd5b505060405173ffffffffffffffffffffffffffffffffffffffff8516925083156108fc02915083906000818181858888f19350505050158015610837573d6000803e3d6000fd5b60006113f9826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff1661155b9092919063ffffffff16565b80519091501561083757808060200190518101906114179190611f80565b610837576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f742073756363656564000000000000000000000000000000000000000000006064820152608401610589565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166108eb576114e181611572565b6114ec836020611591565b6040516020016114fd929190611fa2565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a000000000000000000000000000000000000000000000000000000000825261058991600401612023565b606061156a84846000856117db565b949350505050565b60606104ce73ffffffffffffffffffffffffffffffffffffffff831660145b606060006115a0836002612036565b6115ab90600261204d565b67ffffffffffffffff8111156115c3576115c3611b4e565b6040519080825280601f01601f1916602001820160405280156115ed576020820181803683370190505b5090507f30000000000000000000000000000000000000000000000000000000000000008160008151811061162457611624612060565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f78000000000000000000000000000000000000000000000000000000000000008160018151811061168757611687612060565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060006116c3846002612036565b6116ce90600161204d565b90505b600181111561176b577f303132333435363738396162636465660000000000000000000000000000000085600f166010811061170f5761170f612060565b1a60f81b82828151811061172557611725612060565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c936117648161208f565b90506116d1565b5083156117d4576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e746044820152606401610589565b9392505050565b60608247101561186d576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c00000000000000000000000000000000000000000000000000006064820152608401610589565b6000808673ffffffffffffffffffffffffffffffffffffffff16858760405161189691906120c4565b60006040518083038185875af1925050503d80600081146118d3576040519150601f19603f3d011682016040523d82523d6000602084013e6118d8565b606091505b50915091506118e9878383876118f4565b979650505050505050565b6060831561198a5782516000036119835773ffffffffffffffffffffffffffffffffffffffff85163b611983576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e74726163740000006044820152606401610589565b508161156a565b61156a838381511561199f5781518083602001fd5b806040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016105899190612023565b6000602082840312156119e557600080fd5b81357fffffffff00000000000000000000000000000000000000000000000000000000811681146117d457600080fd5b600060208284031215611a2757600080fd5b5035919050565b803573ffffffffffffffffffffffffffffffffffffffff81168114611a5257600080fd5b919050565b60008060008060008060a08789031215611a7057600080fd5b86359550602087013567ffffffffffffffff80821115611a8f57600080fd5b818901915089601f830112611aa357600080fd5b813581811115611ab257600080fd5b8a6020828501011115611ac457600080fd5b602083019750809650505050611adc60408801611a2e565b92506060870135915060808701358060070b8114611af957600080fd5b809150509295509295509295565b60008060408385031215611b1a57600080fd5b82359150611b2a60208401611a2e565b90509250929050565b600060208284031215611b4557600080fd5b6117d482611a2e565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b604051610100810167ffffffffffffffff81118282101715611ba157611ba1611b4e565b60405290565b600082601f830112611bb857600080fd5b813567ffffffffffffffff80821115611bd357611bd3611b4e565b604051601f83017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0908116603f01168101908282118183101715611c1957611c19611b4e565b81604052838152866020858801011115611c3257600080fd5b836020870160208301376000602085830101528094505050505092915050565b600060208284031215611c6457600080fd5b813567ffffffffffffffff80821115611c7c57600080fd5b908301906101008286031215611c9157600080fd5b611c99611b7d565b82358152602083013560208201526040830135604082015260608301356060820152611cc760808401611a2e565b608082015260a083013582811115611cde57600080fd5b611cea87828601611ba7565b60a08301525060c083013582811115611d0257600080fd5b611d0e87828601611ba7565b60c08301525060e083013582811115611d2657600080fd5b611d3287828601611ba7565b60e08301525095945050505050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203611da157611da1611d41565b5060010190565b60006101008b83528a60208401528960408401528860070b606084015287608084015273ffffffffffffffffffffffffffffffffffffffff80881660a08501528160c08501528582850152610120915085878386013760008487018301529390931660e083015250601f9092017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe01690910101979650505050505050565b600060208284031215611e5857600080fd5b5051919050565b60005b83811015611e7a578181015183820152602001611e62565b50506000910152565b60008151808452611e9b816020860160208601611e5f565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b60006101008a835289602084015288604084015287606084015273ffffffffffffffffffffffffffffffffffffffff871660808401528060a0840152611f1581840187611e83565b905082810360c0840152611f298186611e83565b9150508260e08301529998505050505050505050565b85815273ffffffffffffffffffffffffffffffffffffffff8516602082015283604082015282606082015260a0608082015260006118e960a0830184611e83565b600060208284031215611f9257600080fd5b815180151581146117d457600080fd5b7f416363657373436f6e74726f6c3a206163636f756e7420000000000000000000815260008351611fda816017850160208801611e5f565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351612017816028840160208801611e5f565b01602801949350505050565b6020815260006117d46020830184611e83565b80820281158282048414176104ce576104ce611d41565b808201808211156104ce576104ce611d41565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b60008161209e5761209e611d41565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0190565b600082516120d6818460208701611e5f565b919091019291505056fea26469706673582212209401bd01602fdde74997a31ef98646dd6a673af0970687fd673690d3e27931c864736f6c63430008140033",
}

// VoyagerABI is the input ABI used to generate the binding from.
// Deprecated: Use VoyagerMetaData.ABI instead.
var VoyagerABI = VoyagerMetaData.ABI

// VoyagerBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VoyagerMetaData.Bin instead.
var VoyagerBin = VoyagerMetaData.Bin

// DeployVoyager deploys a new Ethereum contract, binding an instance of Voyager to it.
func DeployVoyager(auth *bind.TransactOpts, backend bind.ContractBackend, _wrappedNativeTokenAddress common.Address) (common.Address, *types.Transaction, *Voyager, error) {
	parsed, err := VoyagerMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VoyagerBin), backend, _wrappedNativeTokenAddress)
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

// IRelay is a paid mutator transaction binding the contract method 0xfabaec37.
//
// Solidity: function iRelay((uint256,bytes32,uint256,uint256,address,bytes,bytes,bytes) relayData) payable returns()
func (_Voyager *VoyagerTransactor) IRelay(opts *bind.TransactOpts, relayData IVoyagerRelayData) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iRelay", relayData)
}

// IRelay is a paid mutator transaction binding the contract method 0xfabaec37.
//
// Solidity: function iRelay((uint256,bytes32,uint256,uint256,address,bytes,bytes,bytes) relayData) payable returns()
func (_Voyager *VoyagerSession) IRelay(relayData IVoyagerRelayData) (*types.Transaction, error) {
	return _Voyager.Contract.IRelay(&_Voyager.TransactOpts, relayData)
}

// IRelay is a paid mutator transaction binding the contract method 0xfabaec37.
//
// Solidity: function iRelay((uint256,bytes32,uint256,uint256,address,bytes,bytes,bytes) relayData) payable returns()
func (_Voyager *VoyagerTransactorSession) IRelay(relayData IVoyagerRelayData) (*types.Transaction, error) {
	return _Voyager.Contract.IRelay(&_Voyager.TransactOpts, relayData)
}

// ISend is a paid mutator transaction binding the contract method 0x26d1172a.
//
// Solidity: function iSend(bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, int64 relayerFeePct) payable returns()
func (_Voyager *VoyagerTransactor) ISend(opts *bind.TransactOpts, destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, relayerFeePct int64) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "iSend", destChainIdBytes, recipient, srcToken, amount, relayerFeePct)
}

// ISend is a paid mutator transaction binding the contract method 0x26d1172a.
//
// Solidity: function iSend(bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, int64 relayerFeePct) payable returns()
func (_Voyager *VoyagerSession) ISend(destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, relayerFeePct int64) (*types.Transaction, error) {
	return _Voyager.Contract.ISend(&_Voyager.TransactOpts, destChainIdBytes, recipient, srcToken, amount, relayerFeePct)
}

// ISend is a paid mutator transaction binding the contract method 0x26d1172a.
//
// Solidity: function iSend(bytes32 destChainIdBytes, bytes recipient, address srcToken, uint256 amount, int64 relayerFeePct) payable returns()
func (_Voyager *VoyagerTransactorSession) ISend(destChainIdBytes [32]byte, recipient []byte, srcToken common.Address, amount *big.Int, relayerFeePct int64) (*types.Transaction, error) {
	return _Voyager.Contract.ISend(&_Voyager.TransactOpts, destChainIdBytes, recipient, srcToken, amount, relayerFeePct)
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
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RenounceRole(&_Voyager.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_Voyager *VoyagerTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Voyager.Contract.RenounceRole(&_Voyager.TransactOpts, role, account)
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
func (_Voyager *VoyagerFilterer) FilterFundsDeposited(opts *bind.FilterOpts) (*VoyagerFundsDepositedIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "FundsDeposited")
	if err != nil {
		return nil, err
	}
	return &VoyagerFundsDepositedIterator{contract: _Voyager.contract, event: "FundsDeposited", logs: logs, sub: sub}, nil
}

// WatchFundsDeposited is a free log subscription operation binding the contract event 0x99f98099e0db79801cb9821f6ccfd8ea7abdd2ee8ae98f397a66bb0b48192d3c.
//
// Solidity: event FundsDeposited(uint256 amount, uint256 originChainId, bytes32 destChainIdBytes, int64 relayerFeePct, uint256 depositId, address srcToken, bytes recipient, address depositor)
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

// ParseFundsDeposited is a log parse operation binding the contract event 0x99f98099e0db79801cb9821f6ccfd8ea7abdd2ee8ae98f397a66bb0b48192d3c.
//
// Solidity: event FundsDeposited(uint256 amount, uint256 originChainId, bytes32 destChainIdBytes, int64 relayerFeePct, uint256 depositId, address srcToken, bytes recipient, address depositor)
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
func (_Voyager *VoyagerFilterer) FilterFundsPaid(opts *bind.FilterOpts) (*VoyagerFundsPaidIterator, error) {

	logs, sub, err := _Voyager.contract.FilterLogs(opts, "FundsPaid")
	if err != nil {
		return nil, err
	}
	return &VoyagerFundsPaidIterator{contract: _Voyager.contract, event: "FundsPaid", logs: logs, sub: sub}, nil
}

// WatchFundsPaid is a free log subscription operation binding the contract event 0x91a2a988bb33c9f166372a73e2280950340fb0f04c64f58b7addfcfd660f99e1.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 chainId, uint256 nonce, bytes routerAddress)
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

// ParseFundsPaid is a log parse operation binding the contract event 0x91a2a988bb33c9f166372a73e2280950340fb0f04c64f58b7addfcfd660f99e1.
//
// Solidity: event FundsPaid(bytes32 messageHash, address forwarder, uint256 chainId, uint256 nonce, bytes routerAddress)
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
