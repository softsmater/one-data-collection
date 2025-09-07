package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

// Config 应用配置
type Config struct {
	ServerPort string
}

// LoadConfig 加载配置
func LoadConfig() (*Config, error) {
	// 加载.env文件
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: failed to load .env file: %v\n", err)
	}

	return &Config{
		ServerPort: getEnv("PORT", "8080"),
	}, nil
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}