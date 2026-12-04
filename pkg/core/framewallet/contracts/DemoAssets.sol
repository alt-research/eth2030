// SPDX-License-Identifier: CC0-1.0
pragma solidity 0.8.38;

// A bounded ERC-20 reference fixture, not an ecosystem compatibility claim.
// Specification: https://eips.ethereum.org/EIPS/eip-20
contract DemoToken {
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;
    uint256 public totalSupply;
    string public constant name = "PQ Demo Token";
    string public constant symbol = "PQDEMO";
    uint8 public constant decimals = 0;
    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);

    constructor(address holder) {
        totalSupply = 1000000;
        balanceOf[holder] = totalSupply;
        emit Transfer(address(0), holder, totalSupply);
    }
    function transfer(address to, uint256 value) external returns (bool) {
        move(msg.sender, to, value);
        return true;
    }
    function approve(address spender, uint256 value) external returns (bool) {
        allowance[msg.sender][spender] = value;
        emit Approval(msg.sender, spender, value);
        return true;
    }
    function transferFrom(address from, address to, uint256 value) external returns (bool) {
        allowance[from][msg.sender] -= value;
        move(from, to, value);
        return true;
    }
    function move(address from, address to, uint256 value) private {
        require(to != address(0), "zero recipient");
        balanceOf[from] -= value;
        balanceOf[to] += value;
        emit Transfer(from, to, value);
    }
}

contract DemoAssetFactory {
    DemoToken public last;
    function deploy() external returns (DemoToken) {
        require(address(last) == address(0), "already deployed");
        last = new DemoToken(msg.sender);
        return last;
    }
}

contract DemoSpender {
    function pull(DemoToken token, address from, address to, uint256 amount) external {
        require(msg.sender == from, "not token owner");
        require(token.transferFrom(from, to, amount), "transfer failed");
    }
}

contract DemoReverter {
    uint256 public writes;
    function fail() external {
        writes++;
        revert("intentional business failure");
    }
}
