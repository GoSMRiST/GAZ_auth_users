package app

import (
	agrpcapp "auth_users/internal/app/grpcapp/token"
	ugrpcapp "auth_users/internal/app/grpcapp/user"
	arestapp "auth_users/internal/app/restapp/auth"
	urestapp "auth_users/internal/app/restapp/user"
	"auth_users/internal/config"
	"auth_users/internal/service/auth"
	"auth_users/internal/service/jwt"
	"auth_users/internal/service/user"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

type MainApp struct {
	log *slog.Logger

	AuthGRPCServer *agrpcapp.GrpcAuthApp
	AuthRESTServer *arestapp.RestAuthApp

	UserRESTServer *urestapp.RestUserApp
	UserGRPCServer *ugrpcapp.GrpcUserApp
}

func NewMainApp(log *slog.Logger,
	cfg *config.Config,
	authServ *auth.AuthService,
	userServ *user.UserService,
	jwtService *jwt.JwtService,
) *MainApp {
	authGRPCServer := agrpcapp.NewGrpcAuthApp(log, cfg.AuthGrpcPort, jwtService)
	authRestServer := arestapp.NewRestAuthApp(log, cfg, authServ)

	userGRPCServer := ugrpcapp.NewGrpcUserApp(log, cfg.UserGrpcPort, userServ)
	userRestServer := urestapp.NewRestUserApp(log, cfg, userServ, jwtService)

	return &MainApp{
		log: log,

		AuthGRPCServer: authGRPCServer,
		AuthRESTServer: authRestServer,

		UserRESTServer: userRestServer,
		UserGRPCServer: userGRPCServer,
	}
}

func (app *MainApp) Start() os.Signal {
	go func() {
		if err := app.AuthGRPCServer.Run(); err != nil {
			app.log.Error("Auth gRPC stopped", "err", err)
		}
	}()

	go func() {
		if err := app.UserGRPCServer.Run(); err != nil {
			app.log.Error("User gRPC stopped", "err", err)
		}
	}()

	go func() {
		if err := app.AuthRESTServer.Run(); err != nil {
			app.log.Error("Auth REST stopped", "err", err)
		}
	}()

	go func() {
		if err := app.UserRESTServer.Run(); err != nil {
			app.log.Error("User REST stopped", "err", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	return <-stop
}

func (app *MainApp) Stop(ctx context.Context) error {
	app.AuthGRPCServer.Stop()
	app.UserGRPCServer.Stop()

	if err := app.AuthRESTServer.Stop(ctx); err != nil {
		app.log.Error("failed to stop REST server", "error", err)
		return err
	}
	if err := app.UserRESTServer.Stop(ctx); err != nil {
		app.log.Error("failed to stop REST server", "error", err)
		return err
	}

	return nil
}
