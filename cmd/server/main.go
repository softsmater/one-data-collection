package main

import (
	"fmt"
	"log"
	"net/http"

	"music-api-service/config"
	"music-api-service/internal"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v\n", err)
	}

	// 初始化服务
	musicService := internal.NewMusicService(cfg)
	handler := internal.NewHandler(musicService)

	// 设置路由
	mux := http.NewServeMux()
	mux.HandleFunc("/music/info", handler.MusicInfo)

	// 静态文件服务
	mux.Handle("/web/", http.StripPrefix("/web/", http.FileServer(http.Dir("./web"))))

	// 应用中间件
	http.Handle("/", internal.Recovery(internal.Logger(mux)))

	// 启动服务器
	fmt.Printf("Server starting on port %s...\n", cfg.ServerPort)
	if err := http.ListenAndServe(":"+cfg.ServerPort, nil); err != nil {
		log.Fatalf("Server failed to start: %v\n", err)
	}
}