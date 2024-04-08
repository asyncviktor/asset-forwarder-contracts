// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package CCTPBridge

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

// ICCTPBridgeDestDetails is an auto generated low-level Go binding around an user-defined struct.
type ICCTPBridgeDestDetails struct {
	DomainId uint32
	Fee      *big.Int
	IsSet    bool
}

// IDexSpanSwapPayload is an auto generated low-level Go binding around an user-defined struct.
type IDexSpanSwapPayload struct {
	Flags       []*big.Int
	MinToAmount *big.Int
	Tokens      []common.Address
	DataTx      [][]byte
}

// CCTPBridgeMetaData contains all meta data concerning the CCTPBridge contract.
var CCTPBridgeMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"_usdcAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_tokenMessenger\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_dexspan\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PAUSER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RESOURCE_SETTER\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"destDetails\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"domainId\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"fee\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"isSet\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"dexspan\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIDexSpan\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"iDepositUSDC\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"recipient\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"multicall\",\"inputs\":[{\"name\":\"data\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"}],\"outputs\":[{\"name\":\"results\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"rescue\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setDestDetails\",\"inputs\":[{\"name\":\"_destChainIdBytes\",\"type\":\"bytes32[]\",\"internalType\":\"bytes32[]\"},{\"name\":\"_destDetails\",\"type\":\"tuple[]\",\"internalType\":\"structICCTPBridge.DestDetails[]\",\"components\":[{\"name\":\"domainId\",\"type\":\"uint32\",\"internalType\":\"uint32\"},{\"name\":\"fee\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"isSet\",\"type\":\"bool\",\"internalType\":\"bool\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"swapAndIDepositUSDC\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"recipient\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"swapPayload\",\"type\":\"tuple\",\"internalType\":\"structIDexSpan.SwapPayload\",\"components\":[{\"name\":\"flags\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"},{\"name\":\"minToAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"tokens\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"dataTx\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"tokenMessenger\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractITokenMessenger\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"update\",\"inputs\":[{\"name\":\"utype\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"_address\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"usdc\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"iUSDCDeposited\",\"inputs\":[{\"name\":\"partnerId\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"destChainIdBytes\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"usdcNonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"srcToken\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"recipient\",\"type\":\"bytes32\",\"indexed\":false,\"internalType\":\"bytes32\"},{\"name\":\"depositor\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"CCTPNotSupported\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidAmount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidFee\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidUpdateType\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UnequalLength\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"WrongReturnToken\",\"inputs\":[]}]",
	Bin: "0x60806040523480156200001157600080fd5b5060405162002cb338038062002cb38339810160408190526200003491620001aa565b60018054600380546001600160a01b038087166001600160a01b031992831617909255600280548884169216919091179055831662010000026001600160b01b031990911617811790556200008b600033620000ec565b620000b77f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07833620000ec565b620000e37f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c33620000ec565b505050620001f4565b6000828152602081815260408083206001600160a01b038516845290915290205460ff1662000189576000828152602081815260408083206001600160a01b03851684529091529020805460ff19166001179055620001483390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45b5050565b80516001600160a01b0381168114620001a557600080fd5b919050565b600080600060608486031215620001c057600080fd5b620001cb846200018d565b9250620001db602085016200018d565b9150620001eb604085016200018d565b90509250925092565b612aaf80620002046000396000f3fe6080604052600436106101755760003560e01c80637a4e4ecf116100cb578063981a8a021161007f578063d547741f11610059578063d547741f146104ab578063d9dc8694146104cb578063db618e2a146104ff57600080fd5b8063981a8a02146103ff578063a217fddf14610469578063ac9650d81461047e57600080fd5b806384756a06116100b057806384756a061461037b57806390d33ac71461039b57806391d14854146103ae57600080fd5b80637a4e4ecf146103465780638456cb591461036657600080fd5b80633e28c7d21161012d578063461178301161010757806346117830146102c95780635c975abb146102f65780636cec044b1461031357600080fd5b80633e28c7d21461024f5780633e413bee146102625780633f4ba83a146102b457600080fd5b8063248a9ca31161015e578063248a9ca3146101d15780632f2ff15d1461020f57806336568abe1461022f57600080fd5b80630171958a1461017a57806301ffc9a71461019c575b600080fd5b34801561018657600080fd5b5061019a610195366004612040565b610533565b005b3480156101a857600080fd5b506101bc6101b73660046120f9565b61067a565b60405190151581526020015b60405180910390f35b3480156101dd57600080fd5b506102016101ec36600461213b565b60009081526020819052604090206001015490565b6040519081526020016101c8565b34801561021b57600080fd5b5061019a61022a36600461217d565b610713565b34801561023b57600080fd5b5061019a61024a36600461217d565b61073d565b61019a61025d3660046121a9565b6107f5565b34801561026e57600080fd5b5060025461028f9073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff90911681526020016101c8565b3480156102c057600080fd5b5061019a610922565b3480156102d557600080fd5b5060035461028f9073ffffffffffffffffffffffffffffffffffffffff1681565b34801561030257600080fd5b50600154610100900460ff166101bc565b34801561031f57600080fd5b5060015461028f9062010000900473ffffffffffffffffffffffffffffffffffffffff1681565b34801561035257600080fd5b5061019a6103613660046121db565b61095f565b34801561037257600080fd5b5061019a610a2d565b34801561038757600080fd5b5061019a610396366004612205565b610a67565b61019a6103a93660046123a9565b610bbd565b3480156103ba57600080fd5b506101bc6103c936600461217d565b60009182526020828152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b34801561040b57600080fd5b5061044561041a36600461213b565b60046020526000908152604090208054600182015460029092015463ffffffff909116919060ff1683565b6040805163ffffffff909416845260208401929092521515908201526060016101c8565b34801561047557600080fd5b50610201600081565b34801561048a57600080fd5b5061049e6104993660046124e7565b610f6d565b6040516101c89190612633565b3480156104b757600080fd5b5061019a6104c636600461217d565b6110df565b3480156104d757600080fd5b506102017f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c81565b34801561050b57600080fd5b506102017f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07881565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb07861055d81611104565b8151835114610598576040517f1c091df100000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60005b8251811015610674578281815181106105b6576105b6612646565b6020026020010151600460008684815181106105d4576105d4612646565b6020908102919091018101518252818101929092526040908101600020835181547fffffffffffffffffffffffffffffffffffffffffffffffffffffffff000000001663ffffffff9091161781559183015160018301559190910151600290910180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169115159190911790558061066c816126a4565b91505061059b565b50505050565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b00000000000000000000000000000000000000000000000000000000148061070d57507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b60008281526020819052604090206001015461072e81611104565b610738838361110e565b505050565b73ffffffffffffffffffffffffffffffffffffffff811633146107e7576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b6107f182826111fe565b5050565b6107fd6112b5565b61082a600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610832611323565b600083815260046020526040902060020154839060ff1661087f576040517f25928b3b00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b600081815260046020526040902060010154158015906108af575060008181526004602052604090206001015434105b156108e6576040517f58d620b300000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6108f285858585611395565b50610674600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c61094c81611104565b610954611531565b61095c6115a2565b50565b600061096a81611104565b6109726112b5565b61099f600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b604051600090339084908381818185875af1925050503d80600081146109e1576040519150601f19603f3d011682016040523d82523d6000602084013e6109e6565b606091505b50909150506001811515146109fd576109fd6126dc565b50610738600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b7f539440820030c4994db4e31b6b800deafd503688728f932addfe7a410515c14c610a5781611104565b610a5f611323565b61095c61161f565b7f8b9e7a9f25b0aca3f51c01b8fee30790fb16f4d4deded8385ae6643d054bb078610a9181611104565b8260ff16600103610ae8576001805473ffffffffffffffffffffffffffffffffffffffff841662010000027fffffffffffffffffffff0000000000000000000000000000000000000000ffff909116179055505050565b8260ff16600203610b3a576003805473ffffffffffffffffffffffffffffffffffffffff84167fffffffffffffffffffffffff0000000000000000000000000000000000000000909116179055505050565b8260ff16600303610b8c576002805473ffffffffffffffffffffffffffffffffffffffff84167fffffffffffffffffffffffff0000000000000000000000000000000000000000909116179055505050565b6040517e64280000000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b610bc56112b5565b610bf2600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00169055565b610bfa611323565b600084815260046020526040902060020154849060ff16610c47576040517f25928b3b00000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b60008181526004602052604090206001015415801590610c77575060008181526004602052604090206001015434105b15610cae576040517f58d620b300000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6002546040830151805173ffffffffffffffffffffffffffffffffffffffff90921691610cdd90600190612727565b81518110610ced57610ced612646565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1614610d42576040517ff099a50400000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6000610d958360400151600081518110610d5e57610d5e612646565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1673eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee1490565b15610dfb57600086815260046020526040812060010154610db69034612727565b905084811015610df2576040517f2c5211c600000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b84915050610e68565b610e6833600160029054906101000a900473ffffffffffffffffffffffffffffffffffffffff16868660400151600081518110610e3a57610e3a612646565b602002602001015173ffffffffffffffffffffffffffffffffffffffff1661167b909392919063ffffffff16565b6001805460408581015160208701518751606089015193517fe738aa8d0000000000000000000000000000000000000000000000000000000081526000966201000090960473ffffffffffffffffffffffffffffffffffffffff169563e738aa8d958995610ee39590948e9491939092913090600401612775565b60206040518083038185885af1158015610f01573d6000803e3d6000fd5b50505050506040513d601f19601f82011682018060405250810190610f269190612833565b9050610f3488888884611395565b505050610f66600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001681179055565b5050505050565b60608167ffffffffffffffff811115610f8857610f88611e8f565b604051908082528060200260200182016040528015610fbb57816020015b6060815260200190600190039081610fa65790505b50905060005b828110156110d85760008030868685818110610fdf57610fdf612646565b9050602002810190610ff1919061284c565b604051610fff9291906128b8565b600060405180830381855af49150503d806000811461103a576040519150601f19603f3d011682016040523d82523d6000602084013e61103f565b606091505b5091509150816110a55760448151101561105857600080fd5b6004810190508080602001905181019061107291906128c8565b6040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016107de919061293f565b808484815181106110b8576110b8612646565b6020026020010181905250505080806110d0906126a4565b915050610fc1565b5092915050565b6000828152602081905260409020600101546110fa81611104565b61073883836111fe565b61095c8133611757565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166107f15760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556111a03390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16156107f15760008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b60015460ff16611321576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601f60248201527f5265656e7472616e637947756172643a207265656e7472616e742063616c6c0060448201526064016107de565b565b600154610100900460ff1615611321576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601060248201527f5061757361626c653a207061757365640000000000000000000000000000000060448201526064016107de565b6002546113ba9073ffffffffffffffffffffffffffffffffffffffff1633308461167b565b6003546002546113e49173ffffffffffffffffffffffffffffffffffffffff91821691168361180f565b60035460008481526004602081905260408083205460025491517f6fd3504e00000000000000000000000000000000000000000000000000000000815292830186905263ffffffff1660248301526044820186905273ffffffffffffffffffffffffffffffffffffffff908116606483015291929190911690636fd3504e906084016020604051808303816000875af1158015611485573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906114a99190612952565b600254604080518881526020810186905290810187905267ffffffffffffffff8316606082015273ffffffffffffffffffffffffffffffffffffffff909116608082015260a081018590523360c08201529091507f297a8bc8b87367a63661d6429dbab51be5cefd71ce6a3050fa900a8f276d66d99060e00160405180910390a15050505050565b600154610100900460ff16611321576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601460248201527f5061757361626c653a206e6f742070617573656400000000000000000000000060448201526064016107de565b6115aa611531565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff1690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390a1565b611627611323565b600180547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00ff166101001790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a2586115f53390565b60405173ffffffffffffffffffffffffffffffffffffffff808516602483015283166044820152606481018290526106749085907f23b872dd00000000000000000000000000000000000000000000000000000000906084015b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe08184030181529190526020810180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff167fffffffff0000000000000000000000000000000000000000000000000000000090931692909217909152611908565b60008281526020818152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166107f15761179581611a17565b6117a0836020611a36565b6040516020016117b192919061297c565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a00000000000000000000000000000000000000000000000000000000082526107de9160040161293f565b6040517fdd62ed3e00000000000000000000000000000000000000000000000000000000815230600482015273ffffffffffffffffffffffffffffffffffffffff83811660248301526000919085169063dd62ed3e90604401602060405180830381865afa158015611885573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906118a99190612833565b9050610674847f095ea7b300000000000000000000000000000000000000000000000000000000856118db86866129fd565b60405173ffffffffffffffffffffffffffffffffffffffff909216602483015260448201526064016116d5565b600061196a826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff16611c809092919063ffffffff16565b905080516000148061198b57508080602001905181019061198b9190612a10565b610738576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e60448201527f6f7420737563636565640000000000000000000000000000000000000000000060648201526084016107de565b606061070d73ffffffffffffffffffffffffffffffffffffffff831660145b60606000611a45836002612a2d565b611a509060026129fd565b67ffffffffffffffff811115611a6857611a68611e8f565b6040519080825280601f01601f191660200182016040528015611a92576020820181803683370190505b5090507f300000000000000000000000000000000000000000000000000000000000000081600081518110611ac957611ac9612646565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f780000000000000000000000000000000000000000000000000000000000000081600181518110611b2c57611b2c612646565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053506000611b68846002612a2d565b611b739060016129fd565b90505b6001811115611c10577f303132333435363738396162636465660000000000000000000000000000000085600f1660108110611bb457611bb4612646565b1a60f81b828281518110611bca57611bca612646565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c93611c0981612a44565b9050611b76565b508315611c79576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e7460448201526064016107de565b9392505050565b6060611c8f8484600085611c97565b949350505050565b606082471015611d29576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602660248201527f416464726573733a20696e73756666696369656e742062616c616e636520666f60448201527f722063616c6c000000000000000000000000000000000000000000000000000060648201526084016107de565b6000808673ffffffffffffffffffffffffffffffffffffffff168587604051611d52919061270b565b60006040518083038185875af1925050503d8060008114611d8f576040519150601f19603f3d011682016040523d82523d6000602084013e611d94565b606091505b5091509150611da587838387611db0565b979650505050505050565b60608315611e46578251600003611e3f5773ffffffffffffffffffffffffffffffffffffffff85163b611e3f576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e747261637400000060448201526064016107de565b5081611c8f565b611c8f8383815115611e5b5781518083602001fd5b806040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016107de919061293f565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b6040516060810167ffffffffffffffff81118282101715611ee157611ee1611e8f565b60405290565b6040516080810167ffffffffffffffff81118282101715611ee157611ee1611e8f565b604051601f82017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe016810167ffffffffffffffff81118282101715611f5157611f51611e8f565b604052919050565b600067ffffffffffffffff821115611f7357611f73611e8f565b5060051b60200190565b801515811461095c57600080fd5b600082601f830112611f9c57600080fd5b81356020611fb1611fac83611f59565b611f0a565b82815260609283028501820192828201919087851115611fd057600080fd5b8387015b858110156120335781818a031215611fec5760008081fd5b611ff4611ebe565b813563ffffffff811681146120095760008081fd5b8152818601358682015260408083013561202281611f7d565b908201528452928401928101611fd4565b5090979650505050505050565b6000806040838503121561205357600080fd5b823567ffffffffffffffff8082111561206b57600080fd5b818501915085601f83011261207f57600080fd5b8135602061208f611fac83611f59565b82815260059290921b840181019181810190898411156120ae57600080fd5b948201945b838610156120cc578535825294820194908201906120b3565b965050860135925050808211156120e257600080fd5b506120ef85828601611f8b565b9150509250929050565b60006020828403121561210b57600080fd5b81357fffffffff0000000000000000000000000000000000000000000000000000000081168114611c7957600080fd5b60006020828403121561214d57600080fd5b5035919050565b803573ffffffffffffffffffffffffffffffffffffffff8116811461217857600080fd5b919050565b6000806040838503121561219057600080fd5b823591506121a060208401612154565b90509250929050565b600080600080608085870312156121bf57600080fd5b5050823594602084013594506040840135936060013592509050565b600080604083850312156121ee57600080fd5b6121f783612154565b946020939093013593505050565b6000806040838503121561221857600080fd5b823560ff8116811461222957600080fd5b91506121a060208401612154565b600082601f83011261224857600080fd5b81356020612258611fac83611f59565b82815260059290921b8401810191818101908684111561227757600080fd5b8286015b848110156122995761228c81612154565b835291830191830161227b565b509695505050505050565b600067ffffffffffffffff8211156122be576122be611e8f565b50601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe01660200190565b600082601f8301126122fb57600080fd5b8135602061230b611fac83611f59565b82815260059290921b8401810191818101908684111561232a57600080fd5b8286015b8481101561229957803567ffffffffffffffff81111561234e5760008081fd5b8701603f810189136123605760008081fd5b848101356040612372611fac836122a4565b8281528b828486010111156123875760008081fd5b828285018983013760009281018801929092525084525091830191830161232e565b600080600080600060a086880312156123c157600080fd5b8535945060208087013594506040870135935060608701359250608087013567ffffffffffffffff808211156123f657600080fd5b908801906080828b03121561240a57600080fd5b612412611ee7565b82358281111561242157600080fd5b8301601f81018c1361243257600080fd5b8035612440611fac82611f59565b81815260059190911b8201860190868101908e83111561245f57600080fd5b928701925b8284101561247d57833582529287019290870190612464565b80855250505050838301358482015260408301359350818411156124a057600080fd5b6124ac8b858501612237565b604082015260608301359350818411156124c557600080fd5b6124d18b8585016122ea565b6060820152809450505050509295509295909350565b600080602083850312156124fa57600080fd5b823567ffffffffffffffff8082111561251257600080fd5b818501915085601f83011261252657600080fd5b81358181111561253557600080fd5b8660208260051b850101111561254a57600080fd5b60209290920196919550909350505050565b60005b8381101561257757818101518382015260200161255f565b50506000910152565b6000815180845261259881602086016020860161255c565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169290920160200192915050565b600082825180855260208086019550808260051b84010181860160005b84811015612033577fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0868403018952612621838351612580565b988401989250908301906001016125e7565b602081526000611c7960208301846125ca565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82036126d5576126d5612675565b5060010190565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052600160045260246000fd5b6000825161271d81846020870161255c565b9190910192915050565b8181038181111561070d5761070d612675565b600081518084526020808501945080840160005b8381101561276a5781518752958201959082019060010161274e565b509495945050505050565b60e08082528851908201819052600090602090610100840190828c01845b828110156127c557815173ffffffffffffffffffffffffffffffffffffffff1684529284019290840190600101612793565b505050898285015288604085015283810360608501526127e5818961273a565b91505082810360808401526127fa81876125ca565b91505061280b60a083018515159052565b73ffffffffffffffffffffffffffffffffffffffff831660c083015298975050505050505050565b60006020828403121561284557600080fd5b5051919050565b60008083357fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe184360301811261288157600080fd5b83018035915067ffffffffffffffff82111561289c57600080fd5b6020019150368190038213156128b157600080fd5b9250929050565b8183823760009101908152919050565b6000602082840312156128da57600080fd5b815167ffffffffffffffff8111156128f157600080fd5b8201601f8101841361290257600080fd5b8051612910611fac826122a4565b81815285602083850101111561292557600080fd5b61293682602083016020860161255c565b95945050505050565b602081526000611c796020830184612580565b60006020828403121561296457600080fd5b815167ffffffffffffffff81168114611c7957600080fd5b7f416363657373436f6e74726f6c3a206163636f756e74200000000000000000008152600083516129b481601785016020880161255c565b7f206973206d697373696e6720726f6c652000000000000000000000000000000060179184019182015283516129f181602884016020880161255c565b01602801949350505050565b8082018082111561070d5761070d612675565b600060208284031215612a2257600080fd5b8151611c7981611f7d565b808202811582820484141761070d5761070d612675565b600081612a5357612a53612675565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff019056fea2646970667358221220ffe63d27abbab2e6bb84e3f08328a55e11356c01d52637f0187646a8ac857c1364736f6c63430008140033",
}

// CCTPBridgeABI is the input ABI used to generate the binding from.
// Deprecated: Use CCTPBridgeMetaData.ABI instead.
var CCTPBridgeABI = CCTPBridgeMetaData.ABI

// CCTPBridgeBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use CCTPBridgeMetaData.Bin instead.
var CCTPBridgeBin = CCTPBridgeMetaData.Bin

// DeployCCTPBridge deploys a new Ethereum contract, binding an instance of CCTPBridge to it.
func DeployCCTPBridge(auth *bind.TransactOpts, backend bind.ContractBackend, _usdcAddress common.Address, _tokenMessenger common.Address, _dexspan common.Address) (common.Address, *types.Transaction, *CCTPBridge, error) {
	parsed, err := CCTPBridgeMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(CCTPBridgeBin), backend, _usdcAddress, _tokenMessenger, _dexspan)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &CCTPBridge{CCTPBridgeCaller: CCTPBridgeCaller{contract: contract}, CCTPBridgeTransactor: CCTPBridgeTransactor{contract: contract}, CCTPBridgeFilterer: CCTPBridgeFilterer{contract: contract}}, nil
}

// CCTPBridge is an auto generated Go binding around an Ethereum contract.
type CCTPBridge struct {
	CCTPBridgeCaller     // Read-only binding to the contract
	CCTPBridgeTransactor // Write-only binding to the contract
	CCTPBridgeFilterer   // Log filterer for contract events
}

// CCTPBridgeCaller is an auto generated read-only Go binding around an Ethereum contract.
type CCTPBridgeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CCTPBridgeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CCTPBridgeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CCTPBridgeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CCTPBridgeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CCTPBridgeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CCTPBridgeSession struct {
	Contract     *CCTPBridge       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CCTPBridgeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CCTPBridgeCallerSession struct {
	Contract *CCTPBridgeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// CCTPBridgeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CCTPBridgeTransactorSession struct {
	Contract     *CCTPBridgeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// CCTPBridgeRaw is an auto generated low-level Go binding around an Ethereum contract.
type CCTPBridgeRaw struct {
	Contract *CCTPBridge // Generic contract binding to access the raw methods on
}

// CCTPBridgeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CCTPBridgeCallerRaw struct {
	Contract *CCTPBridgeCaller // Generic read-only contract binding to access the raw methods on
}

// CCTPBridgeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CCTPBridgeTransactorRaw struct {
	Contract *CCTPBridgeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCCTPBridge creates a new instance of CCTPBridge, bound to a specific deployed contract.
func NewCCTPBridge(address common.Address, backend bind.ContractBackend) (*CCTPBridge, error) {
	contract, err := bindCCTPBridge(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CCTPBridge{CCTPBridgeCaller: CCTPBridgeCaller{contract: contract}, CCTPBridgeTransactor: CCTPBridgeTransactor{contract: contract}, CCTPBridgeFilterer: CCTPBridgeFilterer{contract: contract}}, nil
}

// NewCCTPBridgeCaller creates a new read-only instance of CCTPBridge, bound to a specific deployed contract.
func NewCCTPBridgeCaller(address common.Address, caller bind.ContractCaller) (*CCTPBridgeCaller, error) {
	contract, err := bindCCTPBridge(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CCTPBridgeCaller{contract: contract}, nil
}

// NewCCTPBridgeTransactor creates a new write-only instance of CCTPBridge, bound to a specific deployed contract.
func NewCCTPBridgeTransactor(address common.Address, transactor bind.ContractTransactor) (*CCTPBridgeTransactor, error) {
	contract, err := bindCCTPBridge(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CCTPBridgeTransactor{contract: contract}, nil
}

// NewCCTPBridgeFilterer creates a new log filterer instance of CCTPBridge, bound to a specific deployed contract.
func NewCCTPBridgeFilterer(address common.Address, filterer bind.ContractFilterer) (*CCTPBridgeFilterer, error) {
	contract, err := bindCCTPBridge(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CCTPBridgeFilterer{contract: contract}, nil
}

// bindCCTPBridge binds a generic wrapper to an already deployed contract.
func bindCCTPBridge(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CCTPBridgeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CCTPBridge *CCTPBridgeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CCTPBridge.Contract.CCTPBridgeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CCTPBridge *CCTPBridgeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CCTPBridge.Contract.CCTPBridgeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CCTPBridge *CCTPBridgeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CCTPBridge.Contract.CCTPBridgeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CCTPBridge *CCTPBridgeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CCTPBridge.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CCTPBridge *CCTPBridgeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CCTPBridge.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CCTPBridge *CCTPBridgeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CCTPBridge.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _CCTPBridge.Contract.DEFAULTADMINROLE(&_CCTPBridge.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _CCTPBridge.Contract.DEFAULTADMINROLE(&_CCTPBridge.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeCaller) PAUSER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "PAUSER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeSession) PAUSER() ([32]byte, error) {
	return _CCTPBridge.Contract.PAUSER(&_CCTPBridge.CallOpts)
}

// PAUSER is a free data retrieval call binding the contract method 0xd9dc8694.
//
// Solidity: function PAUSER() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeCallerSession) PAUSER() ([32]byte, error) {
	return _CCTPBridge.Contract.PAUSER(&_CCTPBridge.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeCaller) RESOURCESETTER(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "RESOURCE_SETTER")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeSession) RESOURCESETTER() ([32]byte, error) {
	return _CCTPBridge.Contract.RESOURCESETTER(&_CCTPBridge.CallOpts)
}

// RESOURCESETTER is a free data retrieval call binding the contract method 0xdb618e2a.
//
// Solidity: function RESOURCE_SETTER() view returns(bytes32)
func (_CCTPBridge *CCTPBridgeCallerSession) RESOURCESETTER() ([32]byte, error) {
	return _CCTPBridge.Contract.RESOURCESETTER(&_CCTPBridge.CallOpts)
}

// DestDetails is a free data retrieval call binding the contract method 0x981a8a02.
//
// Solidity: function destDetails(bytes32 ) view returns(uint32 domainId, uint256 fee, bool isSet)
func (_CCTPBridge *CCTPBridgeCaller) DestDetails(opts *bind.CallOpts, arg0 [32]byte) (struct {
	DomainId uint32
	Fee      *big.Int
	IsSet    bool
}, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "destDetails", arg0)

	outstruct := new(struct {
		DomainId uint32
		Fee      *big.Int
		IsSet    bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.DomainId = *abi.ConvertType(out[0], new(uint32)).(*uint32)
	outstruct.Fee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.IsSet = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// DestDetails is a free data retrieval call binding the contract method 0x981a8a02.
//
// Solidity: function destDetails(bytes32 ) view returns(uint32 domainId, uint256 fee, bool isSet)
func (_CCTPBridge *CCTPBridgeSession) DestDetails(arg0 [32]byte) (struct {
	DomainId uint32
	Fee      *big.Int
	IsSet    bool
}, error) {
	return _CCTPBridge.Contract.DestDetails(&_CCTPBridge.CallOpts, arg0)
}

// DestDetails is a free data retrieval call binding the contract method 0x981a8a02.
//
// Solidity: function destDetails(bytes32 ) view returns(uint32 domainId, uint256 fee, bool isSet)
func (_CCTPBridge *CCTPBridgeCallerSession) DestDetails(arg0 [32]byte) (struct {
	DomainId uint32
	Fee      *big.Int
	IsSet    bool
}, error) {
	return _CCTPBridge.Contract.DestDetails(&_CCTPBridge.CallOpts, arg0)
}

// Dexspan is a free data retrieval call binding the contract method 0x6cec044b.
//
// Solidity: function dexspan() view returns(address)
func (_CCTPBridge *CCTPBridgeCaller) Dexspan(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "dexspan")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Dexspan is a free data retrieval call binding the contract method 0x6cec044b.
//
// Solidity: function dexspan() view returns(address)
func (_CCTPBridge *CCTPBridgeSession) Dexspan() (common.Address, error) {
	return _CCTPBridge.Contract.Dexspan(&_CCTPBridge.CallOpts)
}

// Dexspan is a free data retrieval call binding the contract method 0x6cec044b.
//
// Solidity: function dexspan() view returns(address)
func (_CCTPBridge *CCTPBridgeCallerSession) Dexspan() (common.Address, error) {
	return _CCTPBridge.Contract.Dexspan(&_CCTPBridge.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_CCTPBridge *CCTPBridgeCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_CCTPBridge *CCTPBridgeSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _CCTPBridge.Contract.GetRoleAdmin(&_CCTPBridge.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_CCTPBridge *CCTPBridgeCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _CCTPBridge.Contract.GetRoleAdmin(&_CCTPBridge.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_CCTPBridge *CCTPBridgeCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_CCTPBridge *CCTPBridgeSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _CCTPBridge.Contract.HasRole(&_CCTPBridge.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_CCTPBridge *CCTPBridgeCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _CCTPBridge.Contract.HasRole(&_CCTPBridge.CallOpts, role, account)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_CCTPBridge *CCTPBridgeCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_CCTPBridge *CCTPBridgeSession) Paused() (bool, error) {
	return _CCTPBridge.Contract.Paused(&_CCTPBridge.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_CCTPBridge *CCTPBridgeCallerSession) Paused() (bool, error) {
	return _CCTPBridge.Contract.Paused(&_CCTPBridge.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CCTPBridge *CCTPBridgeCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CCTPBridge *CCTPBridgeSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _CCTPBridge.Contract.SupportsInterface(&_CCTPBridge.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_CCTPBridge *CCTPBridgeCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _CCTPBridge.Contract.SupportsInterface(&_CCTPBridge.CallOpts, interfaceId)
}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_CCTPBridge *CCTPBridgeCaller) TokenMessenger(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "tokenMessenger")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_CCTPBridge *CCTPBridgeSession) TokenMessenger() (common.Address, error) {
	return _CCTPBridge.Contract.TokenMessenger(&_CCTPBridge.CallOpts)
}

// TokenMessenger is a free data retrieval call binding the contract method 0x46117830.
//
// Solidity: function tokenMessenger() view returns(address)
func (_CCTPBridge *CCTPBridgeCallerSession) TokenMessenger() (common.Address, error) {
	return _CCTPBridge.Contract.TokenMessenger(&_CCTPBridge.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_CCTPBridge *CCTPBridgeCaller) Usdc(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CCTPBridge.contract.Call(opts, &out, "usdc")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_CCTPBridge *CCTPBridgeSession) Usdc() (common.Address, error) {
	return _CCTPBridge.Contract.Usdc(&_CCTPBridge.CallOpts)
}

// Usdc is a free data retrieval call binding the contract method 0x3e413bee.
//
// Solidity: function usdc() view returns(address)
func (_CCTPBridge *CCTPBridgeCallerSession) Usdc() (common.Address, error) {
	return _CCTPBridge.Contract.Usdc(&_CCTPBridge.CallOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.Contract.GrantRole(&_CCTPBridge.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.Contract.GrantRole(&_CCTPBridge.TransactOpts, role, account)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0x3e28c7d2.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount) payable returns()
func (_CCTPBridge *CCTPBridgeTransactor) IDepositUSDC(opts *bind.TransactOpts, partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "iDepositUSDC", partnerId, destChainIdBytes, recipient, amount)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0x3e28c7d2.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount) payable returns()
func (_CCTPBridge *CCTPBridgeSession) IDepositUSDC(partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _CCTPBridge.Contract.IDepositUSDC(&_CCTPBridge.TransactOpts, partnerId, destChainIdBytes, recipient, amount)
}

// IDepositUSDC is a paid mutator transaction binding the contract method 0x3e28c7d2.
//
// Solidity: function iDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount) payable returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) IDepositUSDC(partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int) (*types.Transaction, error) {
	return _CCTPBridge.Contract.IDepositUSDC(&_CCTPBridge.TransactOpts, partnerId, destChainIdBytes, recipient, amount)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_CCTPBridge *CCTPBridgeTransactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_CCTPBridge *CCTPBridgeSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _CCTPBridge.Contract.Multicall(&_CCTPBridge.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) returns(bytes[] results)
func (_CCTPBridge *CCTPBridgeTransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _CCTPBridge.Contract.Multicall(&_CCTPBridge.TransactOpts, data)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_CCTPBridge *CCTPBridgeTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_CCTPBridge *CCTPBridgeSession) Pause() (*types.Transaction, error) {
	return _CCTPBridge.Contract.Pause(&_CCTPBridge.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) Pause() (*types.Transaction, error) {
	return _CCTPBridge.Contract.Pause(&_CCTPBridge.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.Contract.RenounceRole(&_CCTPBridge.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.Contract.RenounceRole(&_CCTPBridge.TransactOpts, role, account)
}

// Rescue is a paid mutator transaction binding the contract method 0x7a4e4ecf.
//
// Solidity: function rescue(address token, uint256 amount) returns()
func (_CCTPBridge *CCTPBridgeTransactor) Rescue(opts *bind.TransactOpts, token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "rescue", token, amount)
}

// Rescue is a paid mutator transaction binding the contract method 0x7a4e4ecf.
//
// Solidity: function rescue(address token, uint256 amount) returns()
func (_CCTPBridge *CCTPBridgeSession) Rescue(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _CCTPBridge.Contract.Rescue(&_CCTPBridge.TransactOpts, token, amount)
}

// Rescue is a paid mutator transaction binding the contract method 0x7a4e4ecf.
//
// Solidity: function rescue(address token, uint256 amount) returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) Rescue(token common.Address, amount *big.Int) (*types.Transaction, error) {
	return _CCTPBridge.Contract.Rescue(&_CCTPBridge.TransactOpts, token, amount)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.Contract.RevokeRole(&_CCTPBridge.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _CCTPBridge.Contract.RevokeRole(&_CCTPBridge.TransactOpts, role, account)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x0171958a.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256,bool)[] _destDetails) returns()
func (_CCTPBridge *CCTPBridgeTransactor) SetDestDetails(opts *bind.TransactOpts, _destChainIdBytes [][32]byte, _destDetails []ICCTPBridgeDestDetails) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "setDestDetails", _destChainIdBytes, _destDetails)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x0171958a.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256,bool)[] _destDetails) returns()
func (_CCTPBridge *CCTPBridgeSession) SetDestDetails(_destChainIdBytes [][32]byte, _destDetails []ICCTPBridgeDestDetails) (*types.Transaction, error) {
	return _CCTPBridge.Contract.SetDestDetails(&_CCTPBridge.TransactOpts, _destChainIdBytes, _destDetails)
}

// SetDestDetails is a paid mutator transaction binding the contract method 0x0171958a.
//
// Solidity: function setDestDetails(bytes32[] _destChainIdBytes, (uint32,uint256,bool)[] _destDetails) returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) SetDestDetails(_destChainIdBytes [][32]byte, _destDetails []ICCTPBridgeDestDetails) (*types.Transaction, error) {
	return _CCTPBridge.Contract.SetDestDetails(&_CCTPBridge.TransactOpts, _destChainIdBytes, _destDetails)
}

// SwapAndIDepositUSDC is a paid mutator transaction binding the contract method 0x90d33ac7.
//
// Solidity: function swapAndIDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount, (uint256[],uint256,address[],bytes[]) swapPayload) payable returns()
func (_CCTPBridge *CCTPBridgeTransactor) SwapAndIDepositUSDC(opts *bind.TransactOpts, partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int, swapPayload IDexSpanSwapPayload) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "swapAndIDepositUSDC", partnerId, destChainIdBytes, recipient, amount, swapPayload)
}

// SwapAndIDepositUSDC is a paid mutator transaction binding the contract method 0x90d33ac7.
//
// Solidity: function swapAndIDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount, (uint256[],uint256,address[],bytes[]) swapPayload) payable returns()
func (_CCTPBridge *CCTPBridgeSession) SwapAndIDepositUSDC(partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int, swapPayload IDexSpanSwapPayload) (*types.Transaction, error) {
	return _CCTPBridge.Contract.SwapAndIDepositUSDC(&_CCTPBridge.TransactOpts, partnerId, destChainIdBytes, recipient, amount, swapPayload)
}

// SwapAndIDepositUSDC is a paid mutator transaction binding the contract method 0x90d33ac7.
//
// Solidity: function swapAndIDepositUSDC(uint256 partnerId, bytes32 destChainIdBytes, bytes32 recipient, uint256 amount, (uint256[],uint256,address[],bytes[]) swapPayload) payable returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) SwapAndIDepositUSDC(partnerId *big.Int, destChainIdBytes [32]byte, recipient [32]byte, amount *big.Int, swapPayload IDexSpanSwapPayload) (*types.Transaction, error) {
	return _CCTPBridge.Contract.SwapAndIDepositUSDC(&_CCTPBridge.TransactOpts, partnerId, destChainIdBytes, recipient, amount, swapPayload)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_CCTPBridge *CCTPBridgeTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_CCTPBridge *CCTPBridgeSession) Unpause() (*types.Transaction, error) {
	return _CCTPBridge.Contract.Unpause(&_CCTPBridge.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) Unpause() (*types.Transaction, error) {
	return _CCTPBridge.Contract.Unpause(&_CCTPBridge.TransactOpts)
}

// Update is a paid mutator transaction binding the contract method 0x84756a06.
//
// Solidity: function update(uint8 utype, address _address) returns()
func (_CCTPBridge *CCTPBridgeTransactor) Update(opts *bind.TransactOpts, utype uint8, _address common.Address) (*types.Transaction, error) {
	return _CCTPBridge.contract.Transact(opts, "update", utype, _address)
}

// Update is a paid mutator transaction binding the contract method 0x84756a06.
//
// Solidity: function update(uint8 utype, address _address) returns()
func (_CCTPBridge *CCTPBridgeSession) Update(utype uint8, _address common.Address) (*types.Transaction, error) {
	return _CCTPBridge.Contract.Update(&_CCTPBridge.TransactOpts, utype, _address)
}

// Update is a paid mutator transaction binding the contract method 0x84756a06.
//
// Solidity: function update(uint8 utype, address _address) returns()
func (_CCTPBridge *CCTPBridgeTransactorSession) Update(utype uint8, _address common.Address) (*types.Transaction, error) {
	return _CCTPBridge.Contract.Update(&_CCTPBridge.TransactOpts, utype, _address)
}

// CCTPBridgePausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the CCTPBridge contract.
type CCTPBridgePausedIterator struct {
	Event *CCTPBridgePaused // Event containing the contract specifics and raw log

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
func (it *CCTPBridgePausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CCTPBridgePaused)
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
		it.Event = new(CCTPBridgePaused)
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
func (it *CCTPBridgePausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CCTPBridgePausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CCTPBridgePaused represents a Paused event raised by the CCTPBridge contract.
type CCTPBridgePaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_CCTPBridge *CCTPBridgeFilterer) FilterPaused(opts *bind.FilterOpts) (*CCTPBridgePausedIterator, error) {

	logs, sub, err := _CCTPBridge.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &CCTPBridgePausedIterator{contract: _CCTPBridge.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_CCTPBridge *CCTPBridgeFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *CCTPBridgePaused) (event.Subscription, error) {

	logs, sub, err := _CCTPBridge.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CCTPBridgePaused)
				if err := _CCTPBridge.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_CCTPBridge *CCTPBridgeFilterer) ParsePaused(log types.Log) (*CCTPBridgePaused, error) {
	event := new(CCTPBridgePaused)
	if err := _CCTPBridge.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CCTPBridgeRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the CCTPBridge contract.
type CCTPBridgeRoleAdminChangedIterator struct {
	Event *CCTPBridgeRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *CCTPBridgeRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CCTPBridgeRoleAdminChanged)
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
		it.Event = new(CCTPBridgeRoleAdminChanged)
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
func (it *CCTPBridgeRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CCTPBridgeRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CCTPBridgeRoleAdminChanged represents a RoleAdminChanged event raised by the CCTPBridge contract.
type CCTPBridgeRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_CCTPBridge *CCTPBridgeFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*CCTPBridgeRoleAdminChangedIterator, error) {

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

	logs, sub, err := _CCTPBridge.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &CCTPBridgeRoleAdminChangedIterator{contract: _CCTPBridge.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_CCTPBridge *CCTPBridgeFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *CCTPBridgeRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _CCTPBridge.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CCTPBridgeRoleAdminChanged)
				if err := _CCTPBridge.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_CCTPBridge *CCTPBridgeFilterer) ParseRoleAdminChanged(log types.Log) (*CCTPBridgeRoleAdminChanged, error) {
	event := new(CCTPBridgeRoleAdminChanged)
	if err := _CCTPBridge.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CCTPBridgeRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the CCTPBridge contract.
type CCTPBridgeRoleGrantedIterator struct {
	Event *CCTPBridgeRoleGranted // Event containing the contract specifics and raw log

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
func (it *CCTPBridgeRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CCTPBridgeRoleGranted)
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
		it.Event = new(CCTPBridgeRoleGranted)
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
func (it *CCTPBridgeRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CCTPBridgeRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CCTPBridgeRoleGranted represents a RoleGranted event raised by the CCTPBridge contract.
type CCTPBridgeRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_CCTPBridge *CCTPBridgeFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*CCTPBridgeRoleGrantedIterator, error) {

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

	logs, sub, err := _CCTPBridge.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &CCTPBridgeRoleGrantedIterator{contract: _CCTPBridge.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_CCTPBridge *CCTPBridgeFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *CCTPBridgeRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _CCTPBridge.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CCTPBridgeRoleGranted)
				if err := _CCTPBridge.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_CCTPBridge *CCTPBridgeFilterer) ParseRoleGranted(log types.Log) (*CCTPBridgeRoleGranted, error) {
	event := new(CCTPBridgeRoleGranted)
	if err := _CCTPBridge.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CCTPBridgeRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the CCTPBridge contract.
type CCTPBridgeRoleRevokedIterator struct {
	Event *CCTPBridgeRoleRevoked // Event containing the contract specifics and raw log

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
func (it *CCTPBridgeRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CCTPBridgeRoleRevoked)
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
		it.Event = new(CCTPBridgeRoleRevoked)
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
func (it *CCTPBridgeRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CCTPBridgeRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CCTPBridgeRoleRevoked represents a RoleRevoked event raised by the CCTPBridge contract.
type CCTPBridgeRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_CCTPBridge *CCTPBridgeFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*CCTPBridgeRoleRevokedIterator, error) {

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

	logs, sub, err := _CCTPBridge.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &CCTPBridgeRoleRevokedIterator{contract: _CCTPBridge.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_CCTPBridge *CCTPBridgeFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *CCTPBridgeRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _CCTPBridge.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CCTPBridgeRoleRevoked)
				if err := _CCTPBridge.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_CCTPBridge *CCTPBridgeFilterer) ParseRoleRevoked(log types.Log) (*CCTPBridgeRoleRevoked, error) {
	event := new(CCTPBridgeRoleRevoked)
	if err := _CCTPBridge.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CCTPBridgeUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the CCTPBridge contract.
type CCTPBridgeUnpausedIterator struct {
	Event *CCTPBridgeUnpaused // Event containing the contract specifics and raw log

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
func (it *CCTPBridgeUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CCTPBridgeUnpaused)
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
		it.Event = new(CCTPBridgeUnpaused)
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
func (it *CCTPBridgeUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CCTPBridgeUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CCTPBridgeUnpaused represents a Unpaused event raised by the CCTPBridge contract.
type CCTPBridgeUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_CCTPBridge *CCTPBridgeFilterer) FilterUnpaused(opts *bind.FilterOpts) (*CCTPBridgeUnpausedIterator, error) {

	logs, sub, err := _CCTPBridge.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &CCTPBridgeUnpausedIterator{contract: _CCTPBridge.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_CCTPBridge *CCTPBridgeFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *CCTPBridgeUnpaused) (event.Subscription, error) {

	logs, sub, err := _CCTPBridge.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CCTPBridgeUnpaused)
				if err := _CCTPBridge.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_CCTPBridge *CCTPBridgeFilterer) ParseUnpaused(log types.Log) (*CCTPBridgeUnpaused, error) {
	event := new(CCTPBridgeUnpaused)
	if err := _CCTPBridge.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CCTPBridgeIUSDCDepositedIterator is returned from FilterIUSDCDeposited and is used to iterate over the raw logs and unpacked data for IUSDCDeposited events raised by the CCTPBridge contract.
type CCTPBridgeIUSDCDepositedIterator struct {
	Event *CCTPBridgeIUSDCDeposited // Event containing the contract specifics and raw log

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
func (it *CCTPBridgeIUSDCDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CCTPBridgeIUSDCDeposited)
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
		it.Event = new(CCTPBridgeIUSDCDeposited)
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
func (it *CCTPBridgeIUSDCDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CCTPBridgeIUSDCDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CCTPBridgeIUSDCDeposited represents a IUSDCDeposited event raised by the CCTPBridge contract.
type CCTPBridgeIUSDCDeposited struct {
	PartnerId        *big.Int
	Amount           *big.Int
	DestChainIdBytes [32]byte
	UsdcNonce        *big.Int
	SrcToken         common.Address
	Recipient        [32]byte
	Depositor        common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterIUSDCDeposited is a free log retrieval operation binding the contract event 0x297a8bc8b87367a63661d6429dbab51be5cefd71ce6a3050fa900a8f276d66d9.
//
// Solidity: event iUSDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 usdcNonce, address srcToken, bytes32 recipient, address depositor)
func (_CCTPBridge *CCTPBridgeFilterer) FilterIUSDCDeposited(opts *bind.FilterOpts) (*CCTPBridgeIUSDCDepositedIterator, error) {

	logs, sub, err := _CCTPBridge.contract.FilterLogs(opts, "iUSDCDeposited")
	if err != nil {
		return nil, err
	}
	return &CCTPBridgeIUSDCDepositedIterator{contract: _CCTPBridge.contract, event: "iUSDCDeposited", logs: logs, sub: sub}, nil
}

// WatchIUSDCDeposited is a free log subscription operation binding the contract event 0x297a8bc8b87367a63661d6429dbab51be5cefd71ce6a3050fa900a8f276d66d9.
//
// Solidity: event iUSDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 usdcNonce, address srcToken, bytes32 recipient, address depositor)
func (_CCTPBridge *CCTPBridgeFilterer) WatchIUSDCDeposited(opts *bind.WatchOpts, sink chan<- *CCTPBridgeIUSDCDeposited) (event.Subscription, error) {

	logs, sub, err := _CCTPBridge.contract.WatchLogs(opts, "iUSDCDeposited")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CCTPBridgeIUSDCDeposited)
				if err := _CCTPBridge.contract.UnpackLog(event, "iUSDCDeposited", log); err != nil {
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

// ParseIUSDCDeposited is a log parse operation binding the contract event 0x297a8bc8b87367a63661d6429dbab51be5cefd71ce6a3050fa900a8f276d66d9.
//
// Solidity: event iUSDCDeposited(uint256 partnerId, uint256 amount, bytes32 destChainIdBytes, uint256 usdcNonce, address srcToken, bytes32 recipient, address depositor)
func (_CCTPBridge *CCTPBridgeFilterer) ParseIUSDCDeposited(log types.Log) (*CCTPBridgeIUSDCDeposited, error) {
	event := new(CCTPBridgeIUSDCDeposited)
	if err := _CCTPBridge.contract.UnpackLog(event, "iUSDCDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
