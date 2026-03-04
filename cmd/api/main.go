package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"shortify/internal/app"
	"shortify/internal/config"
	"shortify/internal/infra/logger"
	handlers "shortify/internal/transport/http"
	"syscall"
	"time"

	"github.com/spf13/viper"
)

func main() {
	if err := config.Init("config"); err != nil {
		log.Fatalf("Config initialization error: %v", err)
	}

	logger.Init()

	port := viper.GetString("server.port")

	if port == "" {
		port = "8080"
	}

	logger.Logger.Infof("Building dependencies")
	deps, err := app.BuildDependencies()
	if err != nil {
		logger.Logger.Fatalf("Dependency initialization error: %v", err)
	}
	srv := &http.Server{
		Addr:         ":" + port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
		Handler:      handlers.SetupHandlers(deps),
	}

	go func() {
		log.Printf("Server started on port :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server ...")
}
