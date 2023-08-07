// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.0;
import "openzeppelin-contracts-upgradeable/contracts-upgradeable/token/ERC20/ERC20Upgradeable.sol";
import "openzeppelin-contracts-upgradeable/contracts-upgradeable/proxy/utils/Initializable.sol";

contract UpgradeableERC20 is Initializable, ERC20Upgradeable {
    function initialize(
        string memory _name,
        string memory _symbol
    ) public initializer {
        __ERC20_init(_name, _symbol);
        _mint(msg.sender, 1000000 * 10 ** decimals());
    }
}
