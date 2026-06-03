package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mh_playlet_server/api/bootstrap"
	"mh_playlet_server/core/config"
	"mh_playlet_server/core/utils/constant"

	"github.com/gin-gonic/gin"
)

var MY_ENV string

func main() {
	defer func() {
		if err := recover(); err != nil {
			log.Println("mh_playlet_server/api crashed, error:", err)
		}
	}()
	constant.MY_ENV = MY_ENV

	log.Println("starting....")
	server := gin.Default()
	bootstrap.SetupServer(server)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", config.ServerPort),
		Handler: server,
	}

	// 在 goroutine 中启动服务器
	go func() {
		log.Printf("Server is running on port %s", config.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// 优雅关闭服务器，设置 30 秒超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	} else {
		log.Println("Server shutdown gracefully")
	}

	// 关闭 Nacos 应用
	config.CloseNacosApp()
	log.Println("Application stopped")
}
