package restapp

import (
	"auth_users/internal/config"
	"auth_users/internal/core/auth"
	"auth_users/internal/core/auth/dto"
	"auth_users/internal/middleware"
	rest "auth_users/internal/transport/user/rest"
	"context"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"log/slog"
	"net/http"
)

type UserService interface {
	GetUserByID(ctx context.Context) (*dto.GetByIdResponse, error)
	GetUserByIDPublic(ctx context.Context, id int) (*dto.GetByIdResponse, error)
	UpdateNickname(ctx context.Context, nickname *dto.UpdateNicknameRequest) error
	UpdateAvatarURL(ctx context.Context, url *dto.UpdateAvatarRequest) error
	UpdatePassword(ctx context.Context, newPassword *dto.UpdatePasswordRequest) error
	UpdateBio(ctx context.Context, bio string) error
}

type JwtService interface {
	ParseJwtToken(tokenStr string) (*auth.Jwt, error)
}

type RestUserApp struct {
	log        *slog.Logger
	restServer *http.Server
	hostAddr   string
}

func NewRestUserApp(log *slog.Logger, cfg *config.Config, userService UserService, jwtService JwtService) *RestUserApp {
	authHandler := rest.NewUserHandler(log, userService)

	engine := gin.New()
	engine.Use(gin.Recovery())

	engine.Static("/static", "../static")

	engine.Use(middleware.AuthMiddleware(jwtService))

	authHandler.RegisterRoutes(engine)

	srv := &http.Server{
		Addr:         cfg.UserHostAddress,
		Handler:      engine,
		ReadTimeout:  cfg.ServTimeout,
		WriteTimeout: cfg.ServTimeout,
		IdleTimeout:  cfg.ServTimeout,
	}

	return &RestUserApp{
		log:        log,
		restServer: srv,
		hostAddr:   cfg.UserHostAddress,
	}
}

func (a *RestUserApp) Run() error {
	a.log.Info(
		"UserRest server started",
		"addr", a.hostAddr,
	)

	if err := a.restServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		a.log.Error("UserRest server failed", "error", err)
		return err
	}

	return nil
}

func (a *RestUserApp) Stop(ctx context.Context) error {
	if err := a.restServer.Shutdown(ctx); err != nil {
		a.log.Error("UserRest shutdown error", "error", err)
		return err
	}

	a.log.Info("UserRest server stopped")

	return nil
}
