package grpcapi

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/metadataimport"
	"go.opentelemetry.io/otel/trace"
)

type importParser interface {
	Parse(io.Reader) (domain.ImportBatch, error)
}

type ImportServer struct {
	scientificmetadatav1.UnimplementedImportServiceServer
	service *metadataimport.Service
	parser  importParser
}

func NewImport(service *metadataimport.Service, parser importParser) *ImportServer {
	return &ImportServer{service: service, parser: parser}
}

func (s *ImportServer) ImportTurtle(ctx context.Context, request *scientificmetadatav1.ImportTurtleRequest) (*scientificmetadatav1.ImportTurtleResponse, error) {
	if request == nil {
		return nil, apperror.New(apperror.CodeValidationFailed, "import request is required") //nolint:wrapcheck
	}

	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	batch, err := s.parser.Parse(bytes.NewReader(request.GetTurtle()))
	if err != nil {
		trace.SpanFromContext(ctx).RecordError(err)
		return nil, fmt.Errorf("parse Turtle: %w: %w", apperror.Default(apperror.CodeValidationFailed), err)
	}
	batch.ResolveSyncedOrganizations = request.GetResolveSyncedOrganizations()

	result, err := s.service.Import(ctx, actor, batch)
	if err != nil {
		return nil, err
	}

	response, err := toProtoImportResponse(result)
	if err != nil {
		return nil, err
	}
	return response, nil
}
