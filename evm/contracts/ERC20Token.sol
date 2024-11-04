// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "@openzeppelin/contracts/token/ERC20/extensions/ERC20Permit.sol";

contract ERC20Token is ERC20, ERC20Permit {
    uint8 decimal;

    constructor(
        string memory _name,
        string memory _symbol,
        uint8 _decimal,
        uint256 _supply
    ) ERC20(_name, _symbol) ERC20Permit(_name) {
        decimal = _decimal;
        _mint(msg.sender, _supply * 10 ** decimals());
    }

    function decimals() public view virtual override returns (uint8) {
        return decimal;
    }
}
