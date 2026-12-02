package grpcapi

import (
	dataaccessorv1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/data_accessor/v1"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/domain"
)

type streamSink struct {
	stream dataaccessorv1.DataAccessorService_RetrieveStreamServer
}

func (s streamSink) SendHeaders(record *domain.RetrievalRecord, head domain.ResponseHead) error {
	headers := &dataaccessorv1.RetrieveStreamHeaders{
		UpstreamStatus: int32(head.StatusCode),
		ContentType:    head.ContentType,
	}
	if record != nil {
		headers.Record = toProtoRetrievalRecord(*record)
	}
	return s.stream.Send(&dataaccessorv1.RetrieveStreamResponse{
		Event: &dataaccessorv1.RetrieveStreamResponse_Headers{Headers: headers},
	})
}

func (s streamSink) SendChunk(chunk []byte) error {
	return s.stream.Send(&dataaccessorv1.RetrieveStreamResponse{
		Event: &dataaccessorv1.RetrieveStreamResponse_Chunk{Chunk: chunk},
	})
}
