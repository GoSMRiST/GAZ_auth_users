package grpcapp

import (
	"auth_users/internal/core/auth"
	authgrpc "auth_users/internal/transport/auth/grpc"
	"google.golang.org/grpc"
	"log/slog"
	"net"
)

type JwtService interface {
	ParseJwtToken(tokenStr string) (*auth.Jwt, error)
}

type GrpcAuthApp struct {
	log        *slog.Logger
	gRPCServer *grpc.Server
	port       string
}

func NewGrpcAuthApp(
	log *slog.Logger,
	port string,
	serv JwtService,
) *GrpcAuthApp {
	gRPCServer := grpc.NewServer()

	authgrpc.RegisterAuthServer(gRPCServer, serv)

	return &GrpcAuthApp{
		log:        log,
		gRPCServer: gRPCServer,
		port:       port,
	}
}

func (as *GrpcAuthApp) Run() error {
	lis, err := net.Listen("tcp", ":"+as.port)
	if err != nil {
		return err
	}

	as.log.Info("AuthGRPC server is running on port ", slog.String("addr", lis.Addr().String()))

	if err := as.gRPCServer.Serve(lis); err != nil {
		return err
	}

	return nil
}

func (as *GrpcAuthApp) Stop() {
	as.log.Info("stopping AuthGRPC server")

	as.gRPCServer.GracefulStop()

	as.log.Info("stopped AuthGRPC server")
}
