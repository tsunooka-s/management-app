package main

import (
	"log"

	"management-app/backend/internal/config"
	"management-app/backend/internal/handler"
	"management-app/backend/internal/repository/postgres"
	"management-app/backend/internal/router"
	"management-app/backend/internal/service"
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
	defer db.Close()

	log.Println("Database connected successfully")

	// 各レイヤーを生成
	userRepository := postgres.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	// ルーティング設定
	engine := router.SetupRouter(userHandler)

	// HTTPサーバーを起動
	if err := engine.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal(err)
	}
}
