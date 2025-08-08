package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"http-calendar/config"
	"http-calendar/internal/repository/inmemory"
	"http-calendar/internal/router"
	"http-calendar/internal/service"
	"http-calendar/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	// Читаем конфиг
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("failed to initialize config: %v", err)
	}

	// Создаем логирование
	logger.SetupLogger(cfg.LoggerConfig)
	defer func() {
		_ = zap.L().Sync()
	}()
	zap.S().Info("logger initialized")

	// Создаем хранилище событий
	eventRepo := inmemory.NewInMemoryRepository()
	zap.S().Info("in-memory event repository initialized")

	// Создаем сервис событий
	eventService := service.NewEventService(eventRepo)
	zap.S().Info("event service initialized")

	// Инициализируем роутер
	mux := router.NewRouter(eventService)

	// Конфигурируем сервер
	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// Запускаем сервер в отдельной горутине
	zap.S().Infow("starting HTTP server", "addr", addr)
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zap.S().Fatalf("server listen error: %v", err)
		}
	}()

	// Ожидаем сигнал завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	zap.S().Info("shutting down HTTP server...")

	// Корректно останавливаем сервер с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		zap.S().Errorf("server shutdown error: %v", err)
	} else {
		zap.S().Info("server stopped gracefully")
	}
}
