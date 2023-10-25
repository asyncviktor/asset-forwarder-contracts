// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package DexSpanView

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

// DexSpanViewMetaData contains all meta data concerning the DexSpanView contract.
var DexSpanViewMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Upgradeable\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"contractIERC20Upgradeable\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"parts\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"}],\"name\":\"getExpectedReturn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"distribution\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Upgradeable\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"contractIERC20Upgradeable\",\"name\":\"destToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"parts\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"flags\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"destTokenEthPriceTimesGasPrice\",\"type\":\"uint256\"}],\"name\":\"getExpectedReturnWithGas\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"estimateGasAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"distribution\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nativeAddress\",\"outputs\":[{\"internalType\":\"contractIERC20Upgradeable\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wnativeAddress\",\"outputs\":[{\"internalType\":\"contractIWETH\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b5061001c600033610021565b6100d1565b61002b828261002f565b5050565b60008281526002602090815260408083206001600160a01b038516845290915290205460ff1661002b5760008281526002602090815260408083206001600160a01b03851684529091529020805460ff1916600117905561008d3390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b611c5e80620000e16000396000f3fe608060405234801561001057600080fd5b50600436106100c95760003560e01c806336568abe11610081578063a217fddf1161005b578063a217fddf1461021d578063d547741f14610225578063e2a4ac2d1461023857600080fd5b806336568abe146101a25780638373f265146101b557806391d14854146101d757600080fd5b8063248a9ca3116100b2578063248a9ca3146101175780632e476337146101485780632f2ff15d1461018d57600080fd5b806301ffc9a7146100ce578063085e2c5b146100f6575b600080fd5b6100e16100dc366004611767565b61025e565b60405190151581526020015b60405180910390f35b6101096101043660046117cb565b6102f7565b6040516100ed929190611857565b61013a610125366004611878565b60009081526002602052604090206001015490565b6040519081526020016100ed565b6001546101689073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff90911681526020016100ed565b6101a061019b366004611891565b61031a565b005b6101a06101b0366004611891565b610344565b6101c86101c33660046118c1565b6103fc565b6040516100ed9392919061191a565b6100e16101e5366004611891565b600091825260026020908152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b61013a600081565b6101a0610233366004611891565b6107ff565b6000546101689062010000900473ffffffffffffffffffffffffffffffffffffffff1681565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b0000000000000000000000000000000000000000000000000000000014806102f157507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b6000606061030a878787878760006103fc565b9199919850909650505050505050565b60008281526002602052604090206001015461033581610824565b61033f8383610831565b505050565b73ffffffffffffffffffffffffffffffffffffffff811633146103ee576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b6103f88282610925565b5050565b6040805160018082528183019092526000918291606091602080830190803683370190505090508773ffffffffffffffffffffffffffffffffffffffff168973ffffffffffffffffffffffffffffffffffffffff160361046257866000925092506107f3565b600061046d866109e0565b60408051600180825281830190925291925060009190816020015b60608152602001906001900390816104885790505090506104a7611717565b6000805b600181101561067e5760606104dc8f8f8f8f8a87600181106104cf576104cf611971565b602002015163ffffffff16565b8584600181106104ee576104ee611971565b60200201529050600061052a670de0b6b3a76400006105248d88876001811061051957610519611971565b6020020151906109fd565b90610a10565b90506105378d60016119cf565b67ffffffffffffffff81111561054f5761054f611942565b604051908082528060200260200182016040528015610578578160200160208202803683370190505b5086848151811061058b5761058b611971565b602002602001018190525060005b825181101561066857818382815181106105b5576105b5611971565b60200260200101516105c791906119e2565b8785815181106105d9576105d9611971565b60200260200101518260016105ee91906119cf565b815181106105fe576105fe611971565b60200260200101818152505084806106545750600087858151811061062557610625611971565b602002602001015182600161063a91906119cf565b8151811061064a5761064a611971565b6020026020010151135b94508061066081611a09565b915050610599565b505050808061067690611a09565b9150506104ab565b508061075f5760005b600181101561075d5760015b61069e8c60016119cf565b81101561074a578482815181106106b7576106b7611971565b602002602001015181815181106106d0576106d0611971565b6020026020010151600003610738577fffff6f1bf04115e2c5b54376aa16b901ce32309909cb1f00000000000000000085838151811061071257610712611971565b6020026020010151828151811061072b5761072b611971565b6020026020010181815250505b8061074281611a09565b915050610693565b508061075581611a09565b915050610687565b505b6107698a84610a1c565b9050809550506107e96040518061014001604052808f73ffffffffffffffffffffffffffffffffffffffff1681526020018e73ffffffffffffffffffffffffffffffffffffffff1681526020018d81526020018c81526020018b81526020018a815260200187815260200185815260200184815260200186815250611141565b9097509550505050505b96509650969350505050565b60008281526002602052604090206001015461081a81610824565b61033f8383610925565b61082e813361139b565b50565b600082815260026020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166103f857600082815260026020908152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556108c73390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b600082815260026020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16156103f857600082815260026020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b6109e8611735565b50506040805160208101909152611455815290565b6000610a098284611a41565b9392505050565b6000610a098284611a58565b8051600090606090828167ffffffffffffffff811115610a3e57610a3e611942565b604051908082528060200260200182016040528015610a7157816020015b6060815260200190600190039081610a5c5790505b50905060008267ffffffffffffffff811115610a8f57610a8f611942565b604051908082528060200260200182016040528015610ac257816020015b6060815260200190600190039081610aad5790505b50905060005b83811015610bb757610adb8860016119cf565b67ffffffffffffffff811115610af357610af3611942565b604051908082528060200260200182016040528015610b1c578160200160208202803683370190505b50838281518110610b2f57610b2f611971565b6020908102919091010152610b458860016119cf565b67ffffffffffffffff811115610b5d57610b5d611942565b604051908082528060200260200182016040528015610b86578160200160208202803683370190505b50828281518110610b9957610b99611971565b60200260200101819052508080610baf90611a09565b915050610ac8565b5060005b878111610ced5786600081518110610bd557610bd5611971565b60200260200101518181518110610bee57610bee611971565b602002602001015183600081518110610c0957610c09611971565b60200260200101518281518110610c2257610c22611971565b602090810291909101015260015b84811015610ca1577fffff6f1bf04115e2c5b54376aa16b901ce32309909cb1f000000000000000000848281518110610c6b57610c6b611971565b60200260200101518381518110610c8457610c84611971565b602090810291909101015280610c9981611a09565b915050610c30565b50600082600081518110610cb757610cb7611971565b60200260200101518281518110610cd057610cd0611971565b602090810291909101015280610ce581611a09565b915050610bbb565b5060015b83811015610faf5760005b888111610f9c5783610d0f600184611a93565b81518110610d1f57610d1f611971565b60200260200101518181518110610d3857610d38611971565b6020026020010151848381518110610d5257610d52611971565b60200260200101518281518110610d6b57610d6b611971565b60200260200101818152505080838381518110610d8a57610d8a611971565b60200260200101518281518110610da357610da3611971565b602090810291909101015260015b818111610f8957848381518110610dca57610dca611971565b60200260200101518281518110610de357610de3611971565b6020026020010151898481518110610dfd57610dfd611971565b60200260200101518281518110610e1657610e16611971565b602002602001015186600186610e2c9190611a93565b81518110610e3c57610e3c611971565b60200260200101518385610e509190611a93565b81518110610e6057610e60611971565b6020026020010151610e729190611aa6565b1315610f7757888381518110610e8a57610e8a611971565b60200260200101518181518110610ea357610ea3611971565b602002602001015185600185610eb99190611a93565b81518110610ec957610ec9611971565b60200260200101518284610edd9190611a93565b81518110610eed57610eed611971565b6020026020010151610eff9190611aa6565b858481518110610f1157610f11611971565b60200260200101518381518110610f2a57610f2a611971565b6020908102919091010152610f3f8183611a93565b848481518110610f5157610f51611971565b60200260200101518381518110610f6a57610f6a611971565b6020026020010181815250505b80610f8181611a09565b915050610db1565b5080610f9481611a09565b915050610cfc565b5080610fa781611a09565b915050610cf1565b506040805160018082528183019092529060208083019080368337019050509350866000610fde600186611a93565b90505b811561108b57828181518110610ff957610ff9611971565b6020026020010151828151811061101257611012611971565b6020026020010151826110259190611a93565b86828151811061103757611037611971565b60200260200101818152505082818151811061105557611055611971565b6020026020010151828151811061106e5761106e611971565b60200260200101519150808061108390611ace565b915050610fe1565b507fffff6f1bf04115e2c5b54376aa16b901ce32309909cb1f000000000000000000836110b9600187611a93565b815181106110c9576110c9611971565b602002602001015189815181106110e2576110e2611971565b60200260200101511461113157826110fb600186611a93565b8151811061110b5761110b611971565b6020026020010151888151811061112457611124611971565b6020026020010151611134565b60005b9550505050509250929050565b6040805160208101909152600181526000908190815b60018110156113945760008560c00151828151811061117857611178611971565b602002602001015111156113825784606001518560c0015182815181106111a1576111a1611971565b602002602001015114806111c857508181600181106111c2576111c2611971565b60200201515b806111de57506080850151658000000000001615155b156112da5761120985610100015182600181106111fd576111fd611971565b602002015184906114a9565b925060008560e00151828151811061122357611223611971565b60200260200101518660c00151838151811061124157611241611971565b60200260200101518151811061125957611259611971565b602002602001015190506112d2611291670de0b6b3a76400006105248960a001518a6101000151876001811061051957610519611971565b7fffff6f1bf04115e2c5b54376aa16b901ce32309909cb1f00000000000000000083146112be57826112c1565b60005b6112cb9190611aa6565b86906114a9565b945050611382565b60008061133f876000015188602001516113268a606001516105248c60c00151898151811061130b5761130b611971565b60200260200101518d604001516109fd90919063ffffffff16565b60018b610120015188600181106104cf576104cf611971565b909250905061134e85826114a9565b945061137d8260008151811061136657611366611971565b6020026020010151876114a990919063ffffffff16565b955050505b8061138c81611a09565b915050611157565b5050915091565b600082815260026020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff166103f8576113db816114b5565b6113e68360206114d4565b6040516020016113f7929190611b27565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a00000000000000000000000000000000000000000000000000000000082526103e591600401611ba8565b606060008267ffffffffffffffff81111561147257611472611942565b60405190808252806020026020018201604052801561149b578160200160208202803683370190505b509660009650945050505050565b6000610a0982846119cf565b60606102f173ffffffffffffffffffffffffffffffffffffffff831660145b606060006114e3836002611a41565b6114ee9060026119cf565b67ffffffffffffffff81111561150657611506611942565b6040519080825280601f01601f191660200182016040528015611530576020820181803683370190505b5090507f30000000000000000000000000000000000000000000000000000000000000008160008151811061156757611567611971565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f7800000000000000000000000000000000000000000000000000000000000000816001815181106115ca576115ca611971565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053506000611606846002611a41565b6116119060016119cf565b90505b60018111156116ae577f303132333435363738396162636465660000000000000000000000000000000085600f166010811061165257611652611971565b1a60f81b82828151811061166857611668611971565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c936116a781611ace565b9050611614565b508315610a09576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e7460448201526064016103e5565b60405180602001604052806001906020820280368337509192915050565b60405180602001604052806001905b61175d8152602001906001900390816117445790505090565b611765611bf9565b565b60006020828403121561177957600080fd5b81357fffffffff0000000000000000000000000000000000000000000000000000000081168114610a0957600080fd5b73ffffffffffffffffffffffffffffffffffffffff8116811461082e57600080fd5b600080600080600060a086880312156117e357600080fd5b85356117ee816117a9565b945060208601356117fe816117a9565b94979496505050506040830135926060810135926080909101359150565b600081518084526020808501945080840160005b8381101561184c57815187529582019590820190600101611830565b509495945050505050565b828152604060208201526000611870604083018461181c565b949350505050565b60006020828403121561188a57600080fd5b5035919050565b600080604083850312156118a457600080fd5b8235915060208301356118b6816117a9565b809150509250929050565b60008060008060008060c087890312156118da57600080fd5b86356118e5816117a9565b955060208701356118f5816117a9565b95989597505050506040840135936060810135936080820135935060a0909101359150565b838152826020820152606060408201526000611939606083018461181c565b95945050505050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b808201808211156102f1576102f16119a0565b8181036000831280158383131683831282161715611a0257611a026119a0565b5092915050565b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203611a3a57611a3a6119a0565b5060010190565b80820281158282048414176102f1576102f16119a0565b600082611a8e577f4e487b7100000000000000000000000000000000000000000000000000000000600052601260045260246000fd5b500490565b818103818111156102f1576102f16119a0565b8082018281126000831280158216821582161715611ac657611ac66119a0565b505092915050565b600081611add57611add6119a0565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0190565b60005b83811015611b1e578181015183820152602001611b06565b50506000910152565b7f416363657373436f6e74726f6c3a206163636f756e7420000000000000000000815260008351611b5f816017850160208801611b03565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351611b9c816028840160208801611b03565b01602801949350505050565b6020815260008251806020840152611bc7816040850160208701611b03565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169190910160400192915050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052605160045260246000fdfea2646970667358221220b96cb1327d2a729a62142ea17409d92d2922c861b1bf2c68f98319cd0a04cf9d64736f6c63430008120033",
}

// DexSpanViewABI is the input ABI used to generate the binding from.
// Deprecated: Use DexSpanViewMetaData.ABI instead.
var DexSpanViewABI = DexSpanViewMetaData.ABI

// DexSpanViewBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use DexSpanViewMetaData.Bin instead.
var DexSpanViewBin = DexSpanViewMetaData.Bin

// DeployDexSpanView deploys a new Ethereum contract, binding an instance of DexSpanView to it.
func DeployDexSpanView(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *DexSpanView, error) {
	parsed, err := DexSpanViewMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(DexSpanViewBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &DexSpanView{DexSpanViewCaller: DexSpanViewCaller{contract: contract}, DexSpanViewTransactor: DexSpanViewTransactor{contract: contract}, DexSpanViewFilterer: DexSpanViewFilterer{contract: contract}}, nil
}

// DexSpanView is an auto generated Go binding around an Ethereum contract.
type DexSpanView struct {
	DexSpanViewCaller     // Read-only binding to the contract
	DexSpanViewTransactor // Write-only binding to the contract
	DexSpanViewFilterer   // Log filterer for contract events
}

// DexSpanViewCaller is an auto generated read-only Go binding around an Ethereum contract.
type DexSpanViewCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanViewTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DexSpanViewTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanViewFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DexSpanViewFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DexSpanViewSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DexSpanViewSession struct {
	Contract     *DexSpanView      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DexSpanViewCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DexSpanViewCallerSession struct {
	Contract *DexSpanViewCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// DexSpanViewTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DexSpanViewTransactorSession struct {
	Contract     *DexSpanViewTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// DexSpanViewRaw is an auto generated low-level Go binding around an Ethereum contract.
type DexSpanViewRaw struct {
	Contract *DexSpanView // Generic contract binding to access the raw methods on
}

// DexSpanViewCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DexSpanViewCallerRaw struct {
	Contract *DexSpanViewCaller // Generic read-only contract binding to access the raw methods on
}

// DexSpanViewTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DexSpanViewTransactorRaw struct {
	Contract *DexSpanViewTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDexSpanView creates a new instance of DexSpanView, bound to a specific deployed contract.
func NewDexSpanView(address common.Address, backend bind.ContractBackend) (*DexSpanView, error) {
	contract, err := bindDexSpanView(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DexSpanView{DexSpanViewCaller: DexSpanViewCaller{contract: contract}, DexSpanViewTransactor: DexSpanViewTransactor{contract: contract}, DexSpanViewFilterer: DexSpanViewFilterer{contract: contract}}, nil
}

// NewDexSpanViewCaller creates a new read-only instance of DexSpanView, bound to a specific deployed contract.
func NewDexSpanViewCaller(address common.Address, caller bind.ContractCaller) (*DexSpanViewCaller, error) {
	contract, err := bindDexSpanView(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DexSpanViewCaller{contract: contract}, nil
}

// NewDexSpanViewTransactor creates a new write-only instance of DexSpanView, bound to a specific deployed contract.
func NewDexSpanViewTransactor(address common.Address, transactor bind.ContractTransactor) (*DexSpanViewTransactor, error) {
	contract, err := bindDexSpanView(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DexSpanViewTransactor{contract: contract}, nil
}

// NewDexSpanViewFilterer creates a new log filterer instance of DexSpanView, bound to a specific deployed contract.
func NewDexSpanViewFilterer(address common.Address, filterer bind.ContractFilterer) (*DexSpanViewFilterer, error) {
	contract, err := bindDexSpanView(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DexSpanViewFilterer{contract: contract}, nil
}

// bindDexSpanView binds a generic wrapper to an already deployed contract.
func bindDexSpanView(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DexSpanViewMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DexSpanView *DexSpanViewRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DexSpanView.Contract.DexSpanViewCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DexSpanView *DexSpanViewRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DexSpanView.Contract.DexSpanViewTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DexSpanView *DexSpanViewRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DexSpanView.Contract.DexSpanViewTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DexSpanView *DexSpanViewCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DexSpanView.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DexSpanView *DexSpanViewTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DexSpanView.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DexSpanView *DexSpanViewTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DexSpanView.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DexSpanView *DexSpanViewCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DexSpanView *DexSpanViewSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _DexSpanView.Contract.DEFAULTADMINROLE(&_DexSpanView.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_DexSpanView *DexSpanViewCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _DexSpanView.Contract.DEFAULTADMINROLE(&_DexSpanView.CallOpts)
}

// GetExpectedReturn is a free data retrieval call binding the contract method 0x085e2c5b.
//
// Solidity: function getExpectedReturn(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags) view returns(uint256 returnAmount, uint256[] distribution)
func (_DexSpanView *DexSpanViewCaller) GetExpectedReturn(opts *bind.CallOpts, fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int) (struct {
	ReturnAmount *big.Int
	Distribution []*big.Int
}, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "getExpectedReturn", fromToken, destToken, amount, parts, flags)

	outstruct := new(struct {
		ReturnAmount *big.Int
		Distribution []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReturnAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Distribution = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetExpectedReturn is a free data retrieval call binding the contract method 0x085e2c5b.
//
// Solidity: function getExpectedReturn(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags) view returns(uint256 returnAmount, uint256[] distribution)
func (_DexSpanView *DexSpanViewSession) GetExpectedReturn(fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int) (struct {
	ReturnAmount *big.Int
	Distribution []*big.Int
}, error) {
	return _DexSpanView.Contract.GetExpectedReturn(&_DexSpanView.CallOpts, fromToken, destToken, amount, parts, flags)
}

// GetExpectedReturn is a free data retrieval call binding the contract method 0x085e2c5b.
//
// Solidity: function getExpectedReturn(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags) view returns(uint256 returnAmount, uint256[] distribution)
func (_DexSpanView *DexSpanViewCallerSession) GetExpectedReturn(fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int) (struct {
	ReturnAmount *big.Int
	Distribution []*big.Int
}, error) {
	return _DexSpanView.Contract.GetExpectedReturn(&_DexSpanView.CallOpts, fromToken, destToken, amount, parts, flags)
}

// GetExpectedReturnWithGas is a free data retrieval call binding the contract method 0x8373f265.
//
// Solidity: function getExpectedReturnWithGas(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags, uint256 destTokenEthPriceTimesGasPrice) view returns(uint256 returnAmount, uint256 estimateGasAmount, uint256[] distribution)
func (_DexSpanView *DexSpanViewCaller) GetExpectedReturnWithGas(opts *bind.CallOpts, fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int, destTokenEthPriceTimesGasPrice *big.Int) (struct {
	ReturnAmount      *big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "getExpectedReturnWithGas", fromToken, destToken, amount, parts, flags, destTokenEthPriceTimesGasPrice)

	outstruct := new(struct {
		ReturnAmount      *big.Int
		EstimateGasAmount *big.Int
		Distribution      []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReturnAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.EstimateGasAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Distribution = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetExpectedReturnWithGas is a free data retrieval call binding the contract method 0x8373f265.
//
// Solidity: function getExpectedReturnWithGas(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags, uint256 destTokenEthPriceTimesGasPrice) view returns(uint256 returnAmount, uint256 estimateGasAmount, uint256[] distribution)
func (_DexSpanView *DexSpanViewSession) GetExpectedReturnWithGas(fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int, destTokenEthPriceTimesGasPrice *big.Int) (struct {
	ReturnAmount      *big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	return _DexSpanView.Contract.GetExpectedReturnWithGas(&_DexSpanView.CallOpts, fromToken, destToken, amount, parts, flags, destTokenEthPriceTimesGasPrice)
}

// GetExpectedReturnWithGas is a free data retrieval call binding the contract method 0x8373f265.
//
// Solidity: function getExpectedReturnWithGas(address fromToken, address destToken, uint256 amount, uint256 parts, uint256 flags, uint256 destTokenEthPriceTimesGasPrice) view returns(uint256 returnAmount, uint256 estimateGasAmount, uint256[] distribution)
func (_DexSpanView *DexSpanViewCallerSession) GetExpectedReturnWithGas(fromToken common.Address, destToken common.Address, amount *big.Int, parts *big.Int, flags *big.Int, destTokenEthPriceTimesGasPrice *big.Int) (struct {
	ReturnAmount      *big.Int
	EstimateGasAmount *big.Int
	Distribution      []*big.Int
}, error) {
	return _DexSpanView.Contract.GetExpectedReturnWithGas(&_DexSpanView.CallOpts, fromToken, destToken, amount, parts, flags, destTokenEthPriceTimesGasPrice)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DexSpanView *DexSpanViewCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DexSpanView *DexSpanViewSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _DexSpanView.Contract.GetRoleAdmin(&_DexSpanView.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_DexSpanView *DexSpanViewCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _DexSpanView.Contract.GetRoleAdmin(&_DexSpanView.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DexSpanView *DexSpanViewCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DexSpanView *DexSpanViewSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _DexSpanView.Contract.HasRole(&_DexSpanView.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_DexSpanView *DexSpanViewCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _DexSpanView.Contract.HasRole(&_DexSpanView.CallOpts, role, account)
}

// NativeAddress is a free data retrieval call binding the contract method 0x2e476337.
//
// Solidity: function nativeAddress() view returns(address)
func (_DexSpanView *DexSpanViewCaller) NativeAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "nativeAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NativeAddress is a free data retrieval call binding the contract method 0x2e476337.
//
// Solidity: function nativeAddress() view returns(address)
func (_DexSpanView *DexSpanViewSession) NativeAddress() (common.Address, error) {
	return _DexSpanView.Contract.NativeAddress(&_DexSpanView.CallOpts)
}

// NativeAddress is a free data retrieval call binding the contract method 0x2e476337.
//
// Solidity: function nativeAddress() view returns(address)
func (_DexSpanView *DexSpanViewCallerSession) NativeAddress() (common.Address, error) {
	return _DexSpanView.Contract.NativeAddress(&_DexSpanView.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DexSpanView *DexSpanViewCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DexSpanView *DexSpanViewSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _DexSpanView.Contract.SupportsInterface(&_DexSpanView.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_DexSpanView *DexSpanViewCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _DexSpanView.Contract.SupportsInterface(&_DexSpanView.CallOpts, interfaceId)
}

// WnativeAddress is a free data retrieval call binding the contract method 0xe2a4ac2d.
//
// Solidity: function wnativeAddress() view returns(address)
func (_DexSpanView *DexSpanViewCaller) WnativeAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "wnativeAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WnativeAddress is a free data retrieval call binding the contract method 0xe2a4ac2d.
//
// Solidity: function wnativeAddress() view returns(address)
func (_DexSpanView *DexSpanViewSession) WnativeAddress() (common.Address, error) {
	return _DexSpanView.Contract.WnativeAddress(&_DexSpanView.CallOpts)
}

// WnativeAddress is a free data retrieval call binding the contract method 0xe2a4ac2d.
//
// Solidity: function wnativeAddress() view returns(address)
func (_DexSpanView *DexSpanViewCallerSession) WnativeAddress() (common.Address, error) {
	return _DexSpanView.Contract.WnativeAddress(&_DexSpanView.CallOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.Contract.GrantRole(&_DexSpanView.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.Contract.GrantRole(&_DexSpanView.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.Contract.RenounceRole(&_DexSpanView.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.Contract.RenounceRole(&_DexSpanView.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.Contract.RevokeRole(&_DexSpanView.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_DexSpanView *DexSpanViewTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _DexSpanView.Contract.RevokeRole(&_DexSpanView.TransactOpts, role, account)
}

// DexSpanViewInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the DexSpanView contract.
type DexSpanViewInitializedIterator struct {
	Event *DexSpanViewInitialized // Event containing the contract specifics and raw log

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
func (it *DexSpanViewInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DexSpanViewInitialized)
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
		it.Event = new(DexSpanViewInitialized)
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
func (it *DexSpanViewInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DexSpanViewInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DexSpanViewInitialized represents a Initialized event raised by the DexSpanView contract.
type DexSpanViewInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_DexSpanView *DexSpanViewFilterer) FilterInitialized(opts *bind.FilterOpts) (*DexSpanViewInitializedIterator, error) {

	logs, sub, err := _DexSpanView.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &DexSpanViewInitializedIterator{contract: _DexSpanView.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_DexSpanView *DexSpanViewFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *DexSpanViewInitialized) (event.Subscription, error) {

	logs, sub, err := _DexSpanView.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DexSpanViewInitialized)
				if err := _DexSpanView.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_DexSpanView *DexSpanViewFilterer) ParseInitialized(log types.Log) (*DexSpanViewInitialized, error) {
	event := new(DexSpanViewInitialized)
	if err := _DexSpanView.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DexSpanViewRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the DexSpanView contract.
type DexSpanViewRoleAdminChangedIterator struct {
	Event *DexSpanViewRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *DexSpanViewRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DexSpanViewRoleAdminChanged)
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
		it.Event = new(DexSpanViewRoleAdminChanged)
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
func (it *DexSpanViewRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DexSpanViewRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DexSpanViewRoleAdminChanged represents a RoleAdminChanged event raised by the DexSpanView contract.
type DexSpanViewRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_DexSpanView *DexSpanViewFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*DexSpanViewRoleAdminChangedIterator, error) {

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

	logs, sub, err := _DexSpanView.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &DexSpanViewRoleAdminChangedIterator{contract: _DexSpanView.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_DexSpanView *DexSpanViewFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *DexSpanViewRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _DexSpanView.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DexSpanViewRoleAdminChanged)
				if err := _DexSpanView.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_DexSpanView *DexSpanViewFilterer) ParseRoleAdminChanged(log types.Log) (*DexSpanViewRoleAdminChanged, error) {
	event := new(DexSpanViewRoleAdminChanged)
	if err := _DexSpanView.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DexSpanViewRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the DexSpanView contract.
type DexSpanViewRoleGrantedIterator struct {
	Event *DexSpanViewRoleGranted // Event containing the contract specifics and raw log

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
func (it *DexSpanViewRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DexSpanViewRoleGranted)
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
		it.Event = new(DexSpanViewRoleGranted)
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
func (it *DexSpanViewRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DexSpanViewRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DexSpanViewRoleGranted represents a RoleGranted event raised by the DexSpanView contract.
type DexSpanViewRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_DexSpanView *DexSpanViewFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*DexSpanViewRoleGrantedIterator, error) {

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

	logs, sub, err := _DexSpanView.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &DexSpanViewRoleGrantedIterator{contract: _DexSpanView.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_DexSpanView *DexSpanViewFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *DexSpanViewRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _DexSpanView.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DexSpanViewRoleGranted)
				if err := _DexSpanView.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_DexSpanView *DexSpanViewFilterer) ParseRoleGranted(log types.Log) (*DexSpanViewRoleGranted, error) {
	event := new(DexSpanViewRoleGranted)
	if err := _DexSpanView.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DexSpanViewRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the DexSpanView contract.
type DexSpanViewRoleRevokedIterator struct {
	Event *DexSpanViewRoleRevoked // Event containing the contract specifics and raw log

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
func (it *DexSpanViewRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DexSpanViewRoleRevoked)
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
		it.Event = new(DexSpanViewRoleRevoked)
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
func (it *DexSpanViewRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DexSpanViewRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DexSpanViewRoleRevoked represents a RoleRevoked event raised by the DexSpanView contract.
type DexSpanViewRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_DexSpanView *DexSpanViewFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*DexSpanViewRoleRevokedIterator, error) {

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

	logs, sub, err := _DexSpanView.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &DexSpanViewRoleRevokedIterator{contract: _DexSpanView.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_DexSpanView *DexSpanViewFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *DexSpanViewRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _DexSpanView.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DexSpanViewRoleRevoked)
				if err := _DexSpanView.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_DexSpanView *DexSpanViewFilterer) ParseRoleRevoked(log types.Log) (*DexSpanViewRoleRevoked, error) {
	event := new(DexSpanViewRoleRevoked)
	if err := _DexSpanView.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
