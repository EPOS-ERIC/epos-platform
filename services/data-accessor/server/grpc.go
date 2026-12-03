package server

import (
	"context"
	"log/slog"

	sharedgrpc "github.com/EPOS-ERIC/epos-platform/packages/go/grpcserver"
	dataaccessorv1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/data_accessor/v1"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/config"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/grpcapi"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/retrieval"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/upstream"
	"google.golang.org/grpc"
)

func Run(ctx context.Context, cfg config.Config, log *slog.Logger, repo retrieval.Repository, client *upstream.Client, healthCheck func(context.Context) error) error {
	service, err := retrieval.New(repo, client, log, uint64(cfg.SchemaMaxBytes), uint64(cfg.MaxResponseBytes))
	if err != nil {
		return err
	}
	api := grpcapi.New(service)
	return sharedgrpc.Run(ctx, sharedgrpc.Config{
		HealthCheck: healthCheck,
		Address:     ":" + cfg.ServerPort,
		Logger:      log,
		ValidationError: func(_ *grpc.UnaryServerInfo, err error) error {
			return grpcapi.ValidationAppError(err)
		},
		StreamValidationError: func(_ *grpc.StreamServerInfo, err error) error {
			return grpcapi.ValidationAppError(err)
		},
		Register: func(server *grpc.Server) {
			dataaccessorv1.RegisterDataAccessorServiceServer(server, api)
		},
	})
}
