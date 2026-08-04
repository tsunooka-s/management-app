package main

import (
	"log"
	"net/http"

	"management-app/backend/internal/config"
	"management-app/backend/internal/repository/postgres"

	"github.com/gin-gonic/gin"
)

func main() {

	// 設定ファイル読み込み
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// DB接続
	db, err := postgres.NewDatabase(cfg)
	if err != nil {
		log.Fatal(err)
	}
	// プログラム終了時にDB接続を閉じる
	defer db.Close()

	log.Println("Database connected successfully")

	// Ginルーターを作成
	router := gin.Default()

	// ヘルスチェックAPI
	// サーバーが正常に起動しているか確認するためのエンドポイント
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// HTTPサーバーを起動
	// 設定ファイルで指定したポート番号で待ち受ける
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal(err)
	}
}
