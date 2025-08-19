package main

import (
	"context"
	"log"
	"math/big"
	"os"
	"os/signal"
	"syscall"

	"github.com/web3jw/chain-github.com/web3jw/chain-indexer/internal/blockchain"
	"github.com/web3jw/chain-indexer/internal/handler"
	"github.com/web3jw/chain-indexer/internal/repository"
	"github.com/web3jw/chain-indexer/internal/service"

	"github.com/gin-gonic/gin"
)

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("%s is required", key)
	}
	return v
}

func main() {
	rpc := mustEnv("RPC_URL")
	dbURL := mustEnv("DB_URL")
	thresholdEth := os.Getenv("LARGE_TRANSFER_ETH")
	if thresholdEth == "" {
		thresholdEth = "10"
	}
	th, ok := new(big.Int).SetString(thresholdEth, 10)
	if !ok {
		log.Fatal("invalid LARGE_TRANSFER_ETH")
	}
	thresholdWei := new(big.Int).Mul(th, big.NewInt(1e18))

	// Clients
	bc, err := blockchain.NewClient(rpc)
	if err != nil {
		log.Fatal(err)
	}
	repo, err := repository.New(dbURL)
	if err != nil {
		log.Fatal(err)
	}

	// Watcher
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		w := service.NewWatcher(bc, repo, thresholdWei)
		if err := w.Start(ctx); err != nil {
			log.Printf("watcher stopped: %v", err)
		}
	}()

	// HTTP
	r := gin.Default()
	handler.RegisterRoutes(r, bc, repo)
	addr := ":" + getenvDefault("PORT", "8080")
	log.Printf("🚀 server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func getenvDefault(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
