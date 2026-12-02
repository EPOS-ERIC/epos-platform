package grpcapi

import (
	"context"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	dataaccessorv1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/data_accessor/v1"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/retrieval"
)

type Server struct {
	dataaccessorv1.UnimplementedDataAccessorServiceServer
	service *retrieval.Service
}

func New(service *retrieval.Service) *Server {
	return &Server{service: service}
}

func (s *Server) RetrieveStream(request *dataaccessorv1.RetrieveStreamRequest, stream dataaccessorv1.DataAccessorService_RetrieveStreamServer) error {
	input, err := toDomainRetrievalInput(request)
	if err != nil {
		return err
	}
	return s.service.Retrieve(stream.Context(), input, streamSink{stream: stream})
}

func (s *Server) GetRetrieval(ctx context.Context, request *dataaccessorv1.GetRetrievalRequest) (*dataaccessorv1.GetRetrievalResponse, error) {
	if request == nil {
		return nil, apperror.Field("request", "Request is required.", nil)
	}
	record, err := s.service.Get(ctx, request.GetId())
	if err != nil {
		return nil, err
	}
	return &dataaccessorv1.GetRetrievalResponse{Record: toProtoRetrievalRecord(record)}, nil
}
