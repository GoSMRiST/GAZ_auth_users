package restapp

import (
	"auth_users/internal/config"
	"auth_users/internal/core/auth/dto"
	rest "auth_users/internal/transport/auth/rest"
	"context"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"log/slog"
	"net/http"
)

type AuthService interface {
	Register(ctx context.Context, user *dto.RegisterRequest) error
	Login(ctx context.Context, user *dto.LoginRequest) (*dto.LoginResponse, error)
	VerifyEmail(ctx context.Context, token string) (*dto.RegisterResponse, error)
	ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error
	ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error
}

type EmailSender interface {
	SendVerification(to string, token string) error
}

type RestAuthApp struct {
	log        *slog.Logger
	restServer *http.Server
	hostAddr   string
}

func NewRestAuthApp(
	log *slog.Logger,
	cfg *config.Config,
	authService AuthService,
) *RestAuthApp {
	authHandler := rest.NewAuthHandler(log, authService)

	engine := gin.New()
	engine.Use(gin.Recovery())

	authHandler.RegisterRoutes(engine)

	srv := &http.Server{
		Addr:         cfg.AuthHostAddress,
		Handler:      engine,
		ReadTimeout:  cfg.ServTimeout,
		WriteTimeout: cfg.ServTimeout,
		IdleTimeout:  cfg.ServTimeout,
	}

	return &RestAuthApp{
		log:        log,
		restServer: srv,
		hostAddr:   cfg.AuthHostAddress,
	}
}

func (a *RestAuthApp) Run() error {
	a.log.Info(
		"AuthRest server started",
		"addr", a.hostAddr,
	)

	if err := a.restServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		a.log.Error("AuthRest server failed", "error", err)
		return err
	}

	return nil
}

func (a *RestAuthApp) Stop(ctx context.Context) error {
	if err := a.restServer.Shutdown(ctx); err != nil {
		a.log.Error("AuthRest shutdown error", "error", err)
		return err
	}

	a.log.Info("AuthRest server stopped")

	return nil
}
