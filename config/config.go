package config

import (
	"log"
	"os"
	"path/filepath"
  	"runtime"
	"github.com/joho/godotenv"
)

type Config struct {
	RPCURL string
	DBURL  string
	LARGE_TRANSFER_ETH string
}

func LoadConfig() *Config {
	// 获取当前文件（main.go）的绝对路径
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		panic("无法获取当前文件路径")
	}

	// 从当前文件路径推导出项目根目录
	// 例如：currentFile 是 "project-root/cmd/main.go"，则根目录是 "project-root"
	projectRoot := filepath.Dir(filepath.Dir(currentFile))  // 向上两级（根据实际目录调整）

	// 拼接 .env 文件的绝对路径
	envPath := filepath.Join(projectRoot, ".env")

	err := godotenv.Load(envPath)
	if err != nil {
		// 这里可以打印警告，但不要直接 fatal，因为生产环境可能不使用 .env 文件
		log.Printf("警告：未找到 .env 文件，将尝试读取系统环境变量: %v", err)
	}

	rpc := os.Getenv("RPC_URL")
	db := os.Getenv("DB_URL")
	large_transfer_eth := os.Getenv("LARGE_TRANSFER_ETH")

	if rpc == "" || db == "" || large_transfer_eth == "" {
		log.Fatal("❌ Missing RPC_URL or DB_URL in environment")
	}

	return &Config{
		RPCURL: rpc,
		DBURL:  db,
		LARGE_TRANSFER_ETH:large_transfer_eth,
	}
}
