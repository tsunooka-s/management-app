package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config アプリケーション設定
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
}

// ServerConfig サーバー設定
type ServerConfig struct {
	Port string
}

// DatabaseConfig データベース設定
type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
}

// .envファイルから設定を読み込む
func Load() (*Config, error) {

	// .envファイルを読み込む
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf(".env file not found: %w", err)
	}

	// 環境変数から設定情報を取得
	cfg := &Config{
		Server: ServerConfig{
			// サーバーの待ち受けポート
			Port: os.Getenv("SERVER_PORT"),
		},
		Database: DatabaseConfig{
			// データベース接続情報
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			Name:     os.Getenv("DB_NAME"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			SSLMode:  os.Getenv("DB_SSLMODE"),
		},
	}

	// 読み込んだ設定を返す
	return cfg, nil
}
