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
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"DEXES_COUNT_UPDATED\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getExpectedReturn\",\"inputs\":[{\"name\":\"fromToken\",\"type\":\"address\",\"internalType\":\"contractIERC20Upgradeable\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"contractIERC20Upgradeable\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"parts\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"flags\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"returnAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"distribution\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getExpectedReturnWithGas\",\"inputs\":[{\"name\":\"fromToken\",\"type\":\"address\",\"internalType\":\"contractIERC20Upgradeable\"},{\"name\":\"destToken\",\"type\":\"address\",\"internalType\":\"contractIERC20Upgradeable\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"parts\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"flags\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"destTokenEthPriceTimesGasPrice\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"returnAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"estimateGasAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"distribution\",\"type\":\"uint256[]\",\"internalType\":\"uint256[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nativeAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20Upgradeable\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"wnativeAddress\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIWETH\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false}]",
	Bin: "0x608060405234801561001057600080fd5b5061001c600033610021565b6100d1565b61002b828261002f565b5050565b60008281526003602090815260408083206001600160a01b038516845290915290205460ff1661002b5760008281526003602090815260408083206001600160a01b03851684529091529020805460ff1916600117905561008d3390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b611c6b80620000e16000396000f3fe608060405234801561001057600080fd5b50600436106100d45760003560e01c80638373f26511610081578063d547741f1161005b578063d547741f14610230578063e2a4ac2d14610243578063f9636f301461026357600080fd5b80638373f265146101c057806391d14854146101e2578063a217fddf1461022857600080fd5b80632e476337116100b25780632e476337146101535780632f2ff15d1461019857806336568abe146101ad57600080fd5b806301ffc9a7146100d9578063085e2c5b14610101578063248a9ca314610122575b600080fd5b6100ec6100e7366004611774565b61026b565b60405190151581526020015b60405180910390f35b61011461010f3660046117d8565b610304565b6040516100f8929190611864565b610145610130366004611885565b60009081526003602052604090206001015490565b6040519081526020016100f8565b6002546101739073ffffffffffffffffffffffffffffffffffffffff1681565b60405173ffffffffffffffffffffffffffffffffffffffff90911681526020016100f8565b6101ab6101a636600461189e565b610327565b005b6101ab6101bb36600461189e565b610351565b6101d36101ce3660046118ce565b610409565b6040516100f893929190611927565b6100ec6101f036600461189e565b600091825260036020908152604080842073ffffffffffffffffffffffffffffffffffffffff93909316845291905290205460ff1690565b610145600081565b6101ab61023e36600461189e565b61080c565b6001546101739073ffffffffffffffffffffffffffffffffffffffff1681565b610145600181565b60007fffffffff0000000000000000000000000000000000000000000000000000000082167f7965db0b0000000000000000000000000000000000000000000000000000000014806102fe57507f01ffc9a7000000000000000000000000000000000000000000000000000000007fffffffff000000000000000000000000000000000000000000000000000000008316145b92915050565b6000606061031787878787876000610409565b9199919850909650505050505050565b60008281526003602052604090206001015461034281610831565b61034c838361083e565b505050565b73ffffffffffffffffffffffffffffffffffffffff811633146103fb576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201527f20726f6c657320666f722073656c66000000000000000000000000000000000060648201526084015b60405180910390fd5b6104058282610932565b5050565b6040805160018082528183019092526000918291606091602080830190803683370190505090508773ffffffffffffffffffffffffffffffffffffffff168973ffffffffffffffffffffffffffffffffffffffff160361046f5786600092509250610800565b600061047a866109ed565b60408051600180825281830190925291925060009190816020015b60608152602001906001900390816104955790505090506104b4611724565b6000805b600181101561068b5760606104e98f8f8f8f8a87600181106104dc576104dc61197e565b602002015163ffffffff16565b8584600181106104fb576104fb61197e565b602002015290506000610537670de0b6b3a76400006105318d8887600181106105265761052661197e565b602002015190610a0a565b90610a1d565b90506105448d60016119dc565b67ffffffffffffffff81111561055c5761055c61194f565b604051908082528060200260200182016040528015610585578160200160208202803683370190505b508684815181106105985761059861197e565b602002602001018190525060005b825181101561067557818382815181106105c2576105c261197e565b60200260200101516105d491906119ef565b8785815181106105e6576105e661197e565b60200260200101518260016105fb91906119dc565b8151811061060b5761060b61197e565b6020026020010181815250508480610661575060008785815181106106325761063261197e565b602002602001015182600161064791906119dc565b815181106106575761065761197e565b6020026020010151135b94508061066d81611a16565b9150506105a6565b505050808061068390611a16565b9150506104b8565b508061076c5760005b600181101561076a5760015b6106ab8c60016119dc565b811015610757578482815181106106c4576106c461197e565b602002602001015181815181106106dd576106dd61197e565b6020026020010151600003610745577fffff6f1bf04115e2c5b54376aa16b901ce32309909cb1f00000000000000000085838151811061071f5761071f61197e565b602002602001015182815181106107385761073861197e565b6020026020010181815250505b8061074f81611a16565b9150506106a0565b508061076281611a16565b915050610694565b505b6107768a84610a29565b9050809550506107f66040518061014001604052808f73ffffffffffffffffffffffffffffffffffffffff1681526020018e73ffffffffffffffffffffffffffffffffffffffff1681526020018d81526020018c81526020018b81526020018a81526020018781526020018581526020018481526020018681525061114e565b9097509550505050505b96509650969350505050565b60008281526003602052604090206001015461082781610831565b61034c8383610932565b61083b81336113a8565b50565b600082815260036020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff1661040557600082815260036020908152604080832073ffffffffffffffffffffffffffffffffffffffff85168452909152902080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff001660011790556108d43390565b73ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b600082815260036020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff161561040557600082815260036020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516808552925280832080547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0016905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b6109f5611742565b50506040805160208101909152611462815290565b6000610a168284611a4e565b9392505050565b6000610a168284611a65565b8051600090606090828167ffffffffffffffff811115610a4b57610a4b61194f565b604051908082528060200260200182016040528015610a7e57816020015b6060815260200190600190039081610a695790505b50905060008267ffffffffffffffff811115610a9c57610a9c61194f565b604051908082528060200260200182016040528015610acf57816020015b6060815260200190600190039081610aba5790505b50905060005b83811015610bc457610ae88860016119dc565b67ffffffffffffffff811115610b0057610b0061194f565b604051908082528060200260200182016040528015610b29578160200160208202803683370190505b50838281518110610b3c57610b3c61197e565b6020908102919091010152610b528860016119dc565b67ffffffffffffffff811115610b6a57610b6a61194f565b604051908082528060200260200182016040528015610b93578160200160208202803683370190505b50828281518110610ba657610ba661197e565b60200260200101819052508080610bbc90611a16565b915050610ad5565b5060005b878111610cfa5786600081518110610be257610be261197e565b60200260200101518181518110610bfb57610bfb61197e565b602002602001015183600081518110610c1657610c1661197e565b60200260200101518281518110610c2f57610c2f61197e565b602090810291909101015260015b84811015610cae577fffff6f1bf04115e2c5b54376aa16b901ce32309909cb1f000000000000000000848281518110610c7857610c7861197e565b60200260200101518381518110610c9157610c9161197e565b602090810291909101015280610ca681611a16565b915050610c3d565b50600082600081518110610cc457610cc461197e565b60200260200101518281518110610cdd57610cdd61197e565b602090810291909101015280610cf281611a16565b915050610bc8565b5060015b83811015610fbc5760005b888111610fa95783610d1c600184611aa0565b81518110610d2c57610d2c61197e565b60200260200101518181518110610d4557610d4561197e565b6020026020010151848381518110610d5f57610d5f61197e565b60200260200101518281518110610d7857610d7861197e565b60200260200101818152505080838381518110610d9757610d9761197e565b60200260200101518281518110610db057610db061197e565b602090810291909101015260015b818111610f9657848381518110610dd757610dd761197e565b60200260200101518281518110610df057610df061197e565b6020026020010151898481518110610e0a57610e0a61197e565b60200260200101518281518110610e2357610e2361197e565b602002602001015186600186610e399190611aa0565b81518110610e4957610e4961197e565b60200260200101518385610e5d9190611aa0565b81518110610e6d57610e6d61197e565b6020026020010151610e7f9190611ab3565b1315610f8457888381518110610e9757610e9761197e565b60200260200101518181518110610eb057610eb061197e565b602002602001015185600185610ec69190611aa0565b81518110610ed657610ed661197e565b60200260200101518284610eea9190611aa0565b81518110610efa57610efa61197e565b6020026020010151610f0c9190611ab3565b858481518110610f1e57610f1e61197e565b60200260200101518381518110610f3757610f3761197e565b6020908102919091010152610f4c8183611aa0565b848481518110610f5e57610f5e61197e565b60200260200101518381518110610f7757610f7761197e565b6020026020010181815250505b80610f8e81611a16565b915050610dbe565b5080610fa181611a16565b915050610d09565b5080610fb481611a16565b915050610cfe565b506040805160018082528183019092529060208083019080368337019050509350866000610feb600186611aa0565b90505b8115611098578281815181106110065761100661197e565b6020026020010151828151811061101f5761101f61197e565b6020026020010151826110329190611aa0565b8682815181106110445761104461197e565b6020026020010181815250508281815181106110625761106261197e565b6020026020010151828151811061107b5761107b61197e565b60200260200101519150808061109090611adb565b915050610fee565b507fffff6f1bf04115e2c5b54376aa16b901ce32309909cb1f000000000000000000836110c6600187611aa0565b815181106110d6576110d661197e565b602002602001015189815181106110ef576110ef61197e565b60200260200101511461113e5782611108600186611aa0565b815181106111185761111861197e565b602002602001015188815181106111315761113161197e565b6020026020010151611141565b60005b9550505050509250929050565b6040805160208101909152600181526000908190815b60018110156113a15760008560c0015182815181106111855761118561197e565b6020026020010151111561138f5784606001518560c0015182815181106111ae576111ae61197e565b602002602001015114806111d557508181600181106111cf576111cf61197e565b60200201515b806111eb57506080850151658000000000001615155b156112e757611216856101000151826001811061120a5761120a61197e565b602002015184906114b6565b925060008560e0015182815181106112305761123061197e565b60200260200101518660c00151838151811061124e5761124e61197e565b6020026020010151815181106112665761126661197e565b602002602001015190506112df61129e670de0b6b3a76400006105318960a001518a610100015187600181106105265761052661197e565b7fffff6f1bf04115e2c5b54376aa16b901ce32309909cb1f00000000000000000083146112cb57826112ce565b60005b6112d89190611ab3565b86906114b6565b94505061138f565b60008061134c876000015188602001516113338a606001516105318c60c0015189815181106113185761131861197e565b60200260200101518d60400151610a0a90919063ffffffff16565b60018b610120015188600181106104dc576104dc61197e565b909250905061135b85826114b6565b945061138a826000815181106113735761137361197e565b6020026020010151876114b690919063ffffffff16565b955050505b8061139981611a16565b915050611164565b5050915091565b600082815260036020908152604080832073ffffffffffffffffffffffffffffffffffffffff8516845290915290205460ff16610405576113e8816114c2565b6113f38360206114e1565b604051602001611404929190611b34565b604080517fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0818403018152908290527f08c379a00000000000000000000000000000000000000000000000000000000082526103f291600401611bb5565b606060008267ffffffffffffffff81111561147f5761147f61194f565b6040519080825280602002602001820160405280156114a8578160200160208202803683370190505b509660009650945050505050565b6000610a1682846119dc565b60606102fe73ffffffffffffffffffffffffffffffffffffffff831660145b606060006114f0836002611a4e565b6114fb9060026119dc565b67ffffffffffffffff8111156115135761151361194f565b6040519080825280601f01601f19166020018201604052801561153d576020820181803683370190505b5090507f3000000000000000000000000000000000000000000000000000000000000000816000815181106115745761157461197e565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053507f7800000000000000000000000000000000000000000000000000000000000000816001815181106115d7576115d761197e565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a9053506000611613846002611a4e565b61161e9060016119dc565b90505b60018111156116bb577f303132333435363738396162636465660000000000000000000000000000000085600f166010811061165f5761165f61197e565b1a60f81b8282815181106116755761167561197e565b60200101907effffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff1916908160001a90535060049490941c936116b481611adb565b9050611621565b508315610a16576040517f08c379a000000000000000000000000000000000000000000000000000000000815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e7460448201526064016103f2565b60405180602001604052806001906020820280368337509192915050565b60405180602001604052806001905b61176a8152602001906001900390816117515790505090565b611772611c06565b565b60006020828403121561178657600080fd5b81357fffffffff0000000000000000000000000000000000000000000000000000000081168114610a1657600080fd5b73ffffffffffffffffffffffffffffffffffffffff8116811461083b57600080fd5b600080600080600060a086880312156117f057600080fd5b85356117fb816117b6565b9450602086013561180b816117b6565b94979496505050506040830135926060810135926080909101359150565b600081518084526020808501945080840160005b838110156118595781518752958201959082019060010161183d565b509495945050505050565b82815260406020820152600061187d6040830184611829565b949350505050565b60006020828403121561189757600080fd5b5035919050565b600080604083850312156118b157600080fd5b8235915060208301356118c3816117b6565b809150509250929050565b60008060008060008060c087890312156118e757600080fd5b86356118f2816117b6565b95506020870135611902816117b6565b95989597505050506040840135936060810135936080820135935060a0909101359150565b8381528260208201526060604082015260006119466060830184611829565b95945050505050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b808201808211156102fe576102fe6119ad565b8181036000831280158383131683831282161715611a0f57611a0f6119ad565b5092915050565b60007fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8203611a4757611a476119ad565b5060010190565b80820281158282048414176102fe576102fe6119ad565b600082611a9b577f4e487b7100000000000000000000000000000000000000000000000000000000600052601260045260246000fd5b500490565b818103818111156102fe576102fe6119ad565b8082018281126000831280158216821582161715611ad357611ad36119ad565b505092915050565b600081611aea57611aea6119ad565b507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0190565b60005b83811015611b2b578181015183820152602001611b13565b50506000910152565b7f416363657373436f6e74726f6c3a206163636f756e7420000000000000000000815260008351611b6c816017850160208801611b10565b7f206973206d697373696e6720726f6c65200000000000000000000000000000006017918401918201528351611ba9816028840160208801611b10565b01602801949350505050565b6020815260008251806020840152611bd4816040850160208701611b10565b601f017fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe0169190910160400192915050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052605160045260246000fdfea26469706673582212205420162f9cdc9679d3dc6261974fa64c3b861d1cb1e15d590349e7c73cbae52564736f6c63430008140033",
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

// DEXESCOUNTUPDATED is a free data retrieval call binding the contract method 0xf9636f30.
//
// Solidity: function DEXES_COUNT_UPDATED() view returns(uint256)
func (_DexSpanView *DexSpanViewCaller) DEXESCOUNTUPDATED(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DexSpanView.contract.Call(opts, &out, "DEXES_COUNT_UPDATED")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DEXESCOUNTUPDATED is a free data retrieval call binding the contract method 0xf9636f30.
//
// Solidity: function DEXES_COUNT_UPDATED() view returns(uint256)
func (_DexSpanView *DexSpanViewSession) DEXESCOUNTUPDATED() (*big.Int, error) {
	return _DexSpanView.Contract.DEXESCOUNTUPDATED(&_DexSpanView.CallOpts)
}

// DEXESCOUNTUPDATED is a free data retrieval call binding the contract method 0xf9636f30.
//
// Solidity: function DEXES_COUNT_UPDATED() view returns(uint256)
func (_DexSpanView *DexSpanViewCallerSession) DEXESCOUNTUPDATED() (*big.Int, error) {
	return _DexSpanView.Contract.DEXESCOUNTUPDATED(&_DexSpanView.CallOpts)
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
