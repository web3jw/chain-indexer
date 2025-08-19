package blockchain

import (
	"context"
	"math/big"
	"strings"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
)

var erc20ABI abi.ABI

func init() {
	// 只保留用到的函数
	j := `[{"constant":true,"inputs":[{"name":"_owner","type":"address"}],"name":"balanceOf","outputs":[{"name":"","type":"uint256"}],"type":"function"},
	       {"constant":true,"inputs":[],"name":"symbol","outputs":[{"name":"","type":"string"}],"type":"function"},
	       {"constant":true,"inputs":[],"name":"decimals","outputs":[{"name":"","type":"uint8"}],"type":"function"}]`
	//erc20ABI, _ = abi.JSON(strings.NewReader(j))

	var err error
	erc20ABI, err = abi.JSON(strings.NewReader(j))
	if err != nil {
		panic(fmt.Sprintf("ABI 解析失败，致命错误: %v", err)) // 初始化失败必须终止
	}
}

type ERC20Balance struct {
	Balance  *big.Int
	Symbol   string
	Decimals uint8
}

func (c *Client) ERC20Balance(token, owner string) (*ERC20Balance, error) {
	tok := common.HexToAddress(token)
	usr := common.HexToAddress(owner)
	contract := bind.NewBoundContract(tok, erc20ABI, c.Eth, c.Eth, c.Eth)
	ctx := context.Background()

	// balance
	var bal = new(big.Int) // 初始化一个 *big.Int
	out1 := []any{&bal} 
	if err := contract.Call(&bind.CallOpts{Context: ctx}, &out1, "balanceOf", usr); err != nil {
		return nil, fmt.Errorf("调用 balanceOf 失败1: %w", err)
	}

	// symbol
	var sym string
	out2 := []interface{}{&sym}
	if err := contract.Call(&bind.CallOpts{Context: ctx}, &out2, "symbol"); err != nil {
		return nil, err
	}
	// decimals
	var dec uint8
	out3 := []interface{}{&dec}
	if err := contract.Call(&bind.CallOpts{Context: ctx}, &out3, "decimals"); err != nil {
		return nil, err
	}
	return &ERC20Balance{Balance: bal, Symbol: sym, Decimals: dec}, nil
}
