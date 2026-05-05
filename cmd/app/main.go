package main

import (
	"auth_users/internal/app"
	"auth_users/internal/config"
	"auth_users/internal/infrastructure/email"
	rediscl "auth_users/internal/infrastructure/redis"
	"auth_users/internal/jwt"
	"auth_users/internal/repository"
	authserv "auth_users/internal/service/auth"
	jwtserv "auth_users/internal/service/jwt"
	userserv "auth_users/internal/service/user"
	"auth_users/internal/worker"
	"context"
	"fmt"
	"log/slog"
	"os"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	ctx := context.Background()

	cfg, err := config.InitConfig()
	if err != nil {
		slog.Error(err.Error())
		return
	}

	slog.Info("Config is init")

	log := setupLogger(cfg.LogLevel)
	log.Info("Logger is init")

	connString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	dataBase, err := repository.InitDataBase(log, ctx, connString)
	if err != nil {
		slog.Error("dataBase init fail")

		return
	}
	defer dataBase.Close()

	cleanupWorker := worker.NewEmailCleanupWorker(log, dataBase.Pool())
	cleanupWorker.Start(ctx)

	jwtToken := jwt.NewJwtToken()

	redisClient := rediscl.New(cfg.RedisAddress, cfg.RedisPassword, cfg.RedisDb)
	if err := redisClient.Ping(ctx); err != nil {
		log.Error("redis connection failed", "err", err)
		return
	}
	defer redisClient.Rdb.Close()

	emailSender := email.New(cfg)

	jwtService := jwtserv.NewJwtService(cfg.JwtSecret, cfg.TokenTTL, jwtToken)
	authService := authserv.NewAuthService(log, dataBase, jwtService, redisClient, emailSender)
	userService := userserv.NewUserService(log, dataBase)

	application := app.NewMainApp(log, cfg, authService, userService, jwtService)

	sign := application.Start()

	log.Info("received signal", "signal", sign.String())

	ctxTimeout, cancel := context.WithTimeout(ctx, cfg.ServTimeout)
	defer cancel()

	if err := application.Stop(ctxTimeout); err != nil {
		log.Error("application stop fail")
		return
	}

	log.Info("application stop")
}

func setupLogger(env string) *slog.Logger {
	var logger *slog.Logger

	switch env {
	case envLocal:
		logger = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)

	case envDev:
		logger = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)

	case envProd:
		logger = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)

	default:
		logger = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	}

	return logger
}
