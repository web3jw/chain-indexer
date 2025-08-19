package config

import (
	"log"
	"os"
)

type Config struct {
	RPCURL string
	DBURL  string
}

func LoadConfig() *Config {
	rpc := os.Getenv("RPC_URL")
	db := os.Getenv("DB_URL")

	if rpc == "" || db == "" {
		log.Fatal("❌ Missing RPC_URL or DB_URL in environment")
	}

	return &Config{
		RPCURL: rpc,
		DBURL:  db,
	}
}
