package blockchain

import (
	"context"
	"errors"
	"math/big"

	geth "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	gethclient "github.com/ethereum/go-ethereum/ethclient"
)

type Client struct {
	RPC     string
	Eth     *gethclient.Client
	ChainID *big.Int
}

func NewClient(rpc string) (*Client, error) {
	if rpc == "" {
		return nil, errors.New("RPC_URL is empty")
	}
	c, err := gethclient.Dial(rpc)
	if err != nil {
		return nil, err
	}
	id, err := c.NetworkID(context.Background())
	if err != nil {
		return nil, err
	}
	return &Client{RPC: rpc, Eth: c, ChainID: id}, nil
}

func (c *Client) LatestBlock() (*types.Block, error) {
	return c.Eth.BlockByNumber(context.Background(), nil)
}

func (c *Client) ETHBalance(addr string) (*big.Int, error) {
	if !common.IsHexAddress(addr) {
		return nil, errors.New("invalid address")
	}
	return c.Eth.BalanceAt(context.Background(), common.HexToAddress(addr), nil)
}

func (c *Client) TxByHash(hash string) (*types.Transaction, common.Address, bool, error) {
	h := common.HexToHash(hash)
	tx, pending, err := c.Eth.TransactionByHash(context.Background(), h)
	if err != nil {
		return nil, common.Address{}, false, err
	}
	// 兼容：通过 signer 推导 from
	signer := types.LatestSignerForChainID(tx.ChainId())
	from, err := types.Sender(signer, tx)
	if err != nil {
		return nil, common.Address{}, pending, err
	}
	return tx, from, pending, nil
}

// 原始 logs（供 ERC20 事件查询等）
func (c *Client) FilterLogs(q geth.FilterQuery) ([]types.Log, error) {
	return c.Eth.FilterLogs(context.Background(), q)
}
