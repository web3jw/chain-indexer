package service

import (
	"context"
	"log"
	"math/big"

	"github.com/web3jw/chain-github.com/web3jw/chain-indexer/internal/blockchain"
	"github.com/web3jw/chain-indexer/internal/repository"

	"github.com/ethereum/go-ethereum/core/types"
)

type Watcher struct {
	Client         *blockchain.Client
	Repo           *repository.Repo
	ThresholdWei   *big.Int
}

func NewWatcher(c *blockchain.Client, r *repository.Repo, thresholdWei *big.Int) *Watcher {
	return &Watcher{Client: c, Repo: r, ThresholdWei: thresholdWei}
}

func (w *Watcher) Start(ctx context.Context) error {
	headers := make(chan *types.Header, 32)
	sub, err := w.Client.Eth.SubscribeNewHead(ctx, headers)
	if err != nil {
		return err
	}
	log.Printf("[watcher] listening, threshold=%s wei", w.ThresholdWei.String())

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-sub.Err():
			return err
		case h := <-headers:
			if h == nil {
				continue
			}
			w.scanBlock(h)
		}
	}
}

func (w *Watcher) scanBlock(h *types.Header) {
	blk, err := w.Client.Eth.BlockByHash(context.Background(), h.Hash())
	if err != nil {
		log.Printf("block fetch err: %v", err)
		return
	}
	for _, tx := range blk.Transactions() {
		// 过滤大额
		if tx.Value().Cmp(w.ThresholdWei) < 0 {
			continue
		}
		signer := types.LatestSignerForChainID(tx.ChainId())
		from, err := types.Sender(signer, tx)
		if err != nil {
			log.Printf("sender err: %v", err)
			continue
		}
		to := ""
		if tx.To() != nil {
			to = tx.To().Hex()
		}
		rec := repository.LargeTransfer{
			TxHash:      tx.Hash().Hex(),
			From:        from.Hex(),
			To:          to,
			AmountWei:   tx.Value().String(),
			BlockNumber: blk.Number().Int64(),
		}
		if err := w.Repo.InsertLargeTransfer(context.Background(), rec); err != nil {
			log.Printf("insert err: %v", err)
		}
	}
}
