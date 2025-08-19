package handler

import (
	"math/big"
	"net/http"
	"strconv"

	"github.com/web3jw/chain-github.com/web3jw/chain-indexer/internal/blockchain"
	"github.com/web3jw/chain-indexer/internal/repository"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, bc *blockchain.Client, repo *repository.Repo) {
	r.GET("/health", func(c *gin.Context) {
		if _, err := bc.Eth.NetworkID(c); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "rpc_error", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/block/latest", func(c *gin.Context) {
		blk, err := bc.LatestBlock()
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{
			"number": blk.Number().String(),
			"hash":   blk.Hash().Hex(),
		})
	})

	r.GET("/balance/eth/:address", func(c *gin.Context) {
		addr := c.Param("address")
		wei, err := bc.ETHBalance(addr)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		eth := new(big.Float).Quo(new(big.Float).SetInt(wei), big.NewFloat(1e18))
		c.JSON(200, gin.H{"address": addr, "wei": wei.String(), "eth": eth.Text('f', 6)})
	})

	r.GET("/balance/erc20", func(c *gin.Context) {
		token := c.Query("token")
		owner := c.Query("owner")
		if token == "" || owner == "" {
			c.JSON(400, gin.H{"error": "token & owner required"})
			return
		}
		res, err := bc.ERC20Balance(token, owner)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{
			"token":    token,
			"owner":    owner,
			"balance":  res.Balance.String(),
			"symbol":   res.Symbol,
			"decimals": res.Decimals,
		})
	})

	r.GET("/tx/:hash", func(c *gin.Context) {
		h := c.Param("hash")
		tx, from, pending, err := bc.TxByHash(h)
		if err != nil {
			c.JSON(404, gin.H{"error": err.Error()})
			return
		}
		to := ""
		if tx.To() != nil {
			to = tx.To().Hex()
		}
		c.JSON(200, gin.H{
			"hash":     tx.Hash().Hex(),
			"from":     from.Hex(),
			"to":       to,
			"valueWei": tx.Value().String(),
			"gas":      tx.Gas(),
			"gasPrice": tx.GasPrice().String(),
			"nonce":    tx.Nonce(),
			"pending":  pending,
		})
	})

	r.GET("/alerts", func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
		list, err := repo.ListLargeTransfers(c, limit, offset)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"items": list, "limit": limit, "offset": offset})
	})
}
