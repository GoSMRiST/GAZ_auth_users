package grpcapp

import (
	"auth_users/internal/core/auth/dto"
	usergrpc "auth_users/internal/transport/user/grpc"
	"context"
	"google.golang.org/grpc"
	"log/slog"
	"net"
)

type UserService interface {
	GetUserByID(ctx context.Context) (*dto.GetByIdResponse, error)
	UpdateSubscription(ctx context.Context, sub *dto.UpdateSubscriptionRequest) error
}

type GrpcUserApp struct {
	log        *slog.Logger
	gRPCServer *grpc.Server
	port       string
}

func NewGrpcUserApp(
	log *slog.Logger,
	port string,
	serv UserService,
) *GrpcUserApp {
	gRPCServer := grpc.NewServer()

	usergrpc.RegisterUserServer(gRPCServer, serv)

	return &GrpcUserApp{
		log:        log,
		gRPCServer: gRPCServer,
		port:       port,
	}
}

func (as *GrpcUserApp) Run() error {
	lis, err := net.Listen("tcp", ":"+as.port)
	if err != nil {
		return err
	}

	as.log.Info("UserGRPC server is running on port ", slog.String("addr", lis.Addr().String()))

	if err := as.gRPCServer.Serve(lis); err != nil {
		return err
	}

	return nil
}

func (as *GrpcUserApp) Stop() {
	as.log.Info("stopping UserGRPC server")

	as.gRPCServer.GracefulStop()

	as.log.Info("stopped UserGRPC server")
}
