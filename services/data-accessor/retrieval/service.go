// Package retrieval coordinates retrieval execution, persistence, and streaming.
package retrieval

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/domain"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/schema"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const streamChunkSize = 64 * 1024

type Repository interface {
	CreatePlaceholder(context.Context, domain.PreparedRetrieval, domain.ResponseHead) (domain.RetrievalRecord, error)
	FinalizeRetrieval(context.Context, int64, string, int64) error
	ReplaceOutputParameters(context.Context, uuid.UUID, uuid.UUID, []domain.OutputParameter) error
	GetByID(context.Context, int64) (domain.RetrievalRecord, error)
}

type UpstreamClient interface {
	ExecuteStream(context.Context, domain.PreparedRetrieval) (*UpstreamResponse, error)
}

type StreamSink interface {
	SendHeaders(*domain.RetrievalRecord, domain.ResponseHead) error
	SendChunk([]byte) error
}

type UpstreamResponse struct {
	Head domain.ResponseHead
	Body io.ReadCloser
}

type Service struct {
	repo             Repository
	client           UpstreamClient
	log              *slog.Logger
	responseBodySize metric.Int64Histogram
	schemaBudget     uint64
	maxResponseBytes uint64
}

func New(repo Repository, client UpstreamClient, log *slog.Logger, schemaBudget, maxResponseBytes uint64) (*Service, error) {
	if log == nil {
		log = slog.Default()
	}

	responseBodySize, err := otel.Meter("github.com/EPOS-ERIC/epos-platform/services/data-accessor/retrieval").Int64Histogram(
		"http.client.response.body.size",
		metric.WithUnit("By"),
		metric.WithDescription("Size of response bodies passed through from upstream HTTP requests."),
	)
	if err != nil {
		return nil, fmt.Errorf("create upstream response body size histogram: %w", err)
	}

	return &Service{
		repo:             repo,
		client:           client,
		log:              log,
		responseBodySize: responseBodySize,
		schemaBudget:     schemaBudget,
		maxResponseBytes: maxResponseBytes,
	}, nil
}

func (s *Service) Get(ctx context.Context, id int64) (domain.RetrievalRecord, error) {
	if id <= 0 {
		return domain.RetrievalRecord{}, apperror.Field("id", "ID must be a positive integer.", nil)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Retrieve(ctx context.Context, input domain.RetrievalInput, sink StreamSink) error {
	prepared, err := domain.NewPreparedRetrieval(input)
	if err != nil {
		return err
	}

	response, err := s.client.ExecuteStream(ctx, prepared)
	if err != nil {
		s.log.DebugContext(ctx, "upstream request failed",
			"method", prepared.Method,
			"url", prepared.URL,
			"headers", prepared.Headers,
			"body", string(prepared.Body),
			"error", err,
		)
		return upstreamError(ctx, err)
	}
	defer func() { _ = response.Body.Close() }()

	var size int64
	defer func() {
		s.responseBodySize.Record(ctx, size, metric.WithAttributes(
			attribute.String("http.request.method", prepared.Method),
			attribute.Int("http.response.status_code", response.Head.StatusCode),
		))
	}()

	if response.Head.StatusCode >= http.StatusBadRequest {
		s.log.DebugContext(ctx, "upstream request failed",
			"method", prepared.Method,
			"url", prepared.URL,
			"headers", prepared.Headers,
			"body", string(prepared.Body),
			"status", response.Head.StatusCode,
			"resource_id", prepared.ResourceID.String(),
			"version_id", prepared.VersionID.String(),
		)
	}

	if response.Head.ContentLength >= 0 && uint64(response.Head.ContentLength) > s.maxResponseBytes {
		return apperror.Default(apperror.CodeInternal)
	}

	var record domain.RetrievalRecord
	var headerRecord *domain.RetrievalRecord
	if !prepared.SkipPersistence {
		record, err = s.repo.CreatePlaceholder(ctx, prepared, response.Head)
		if err != nil {
			return apperror.Wrap(apperror.CodeInternal, "", err)
		}
		headerRecord = &record
	}
	if err := sink.SendHeaders(headerRecord, response.Head); err != nil {
		return s.streamError(ctx, record.ID)
	}

	var payloadHash hash.Hash
	if !prepared.SkipPersistence {
		payloadHash = sha256.New()
	}
	var sample []byte
	overBudget := prepared.SkipPersistence || s.schemaBudget == 0
	buffer := make([]byte, streamChunkSize)
	for {
		count, readErr := response.Body.Read(buffer)
		if count > 0 {
			if uint64(size)+uint64(count) > s.maxResponseBytes {
				s.markIncomplete(ctx, record.ID)
				return apperror.Default(apperror.CodeInternal)
			}
			if payloadHash != nil {
				_, _ = payloadHash.Write(buffer[:count])
			}
			size += int64(count)
			if !overBudget {
				if uint64(size) > s.schemaBudget {
					overBudget = true
					sample = nil
				} else {
					sample = append(sample, buffer[:count]...)
				}
			}
			if err := sink.SendChunk(append([]byte(nil), buffer[:count]...)); err != nil {
				return s.streamError(ctx, record.ID)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return s.readError(ctx, record.ID, readErr)
		}
	}
	if payloadHash == nil {
		return nil
	}
	if err := s.repo.FinalizeRetrieval(ctx, record.ID, hex.EncodeToString(payloadHash.Sum(nil)), size); err != nil {
		return apperror.Wrap(apperror.CodeInternal, "", err)
	}
	s.discoverOutputSchema(ctx, prepared, response.Head.ContentType, sample)
	return nil
}

func (s *Service) streamError(ctx context.Context, id int64) error {
	s.markIncomplete(ctx, id)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	return apperror.Default(apperror.CodeInternal)
}

func (s *Service) readError(ctx context.Context, id int64, cause error) error {
	s.markIncomplete(ctx, id)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	var networkError net.Error
	if errors.As(cause, &networkError) && networkError.Timeout() {
		return apperror.Default(apperror.CodeUpstreamTimeout)
	}
	return apperror.Default(apperror.CodeInternal)
}

func (s *Service) markIncomplete(ctx context.Context, id int64) {
	if id <= 0 {
		return
	}
	finalizeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.repo.FinalizeRetrieval(finalizeCtx, id, "", -1); err != nil {
		s.log.ErrorContext(finalizeCtx, "mark incomplete retrieval", "retrieval_id", id, "error", err)
	}
}

func upstreamError(ctx context.Context, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	var networkError net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &networkError) && networkError.Timeout()) {
		return apperror.Wrap(apperror.CodeUpstreamTimeout, "", err)
	}
	return apperror.Wrap(apperror.CodeUpstreamUnavailable, "", err)
}

func (s *Service) discoverOutputSchema(ctx context.Context, request domain.PreparedRetrieval, contentType string, payload []byte) {
	if len(payload) == 0 {
		return
	}
	parameters, parsed := schema.Extract(contentType, payload)
	if !parsed {
		return
	}
	if err := s.repo.ReplaceOutputParameters(ctx, request.ResourceID, request.VersionID, parameters); err != nil {
		s.log.ErrorContext(ctx, "discover output schema: replace output parameters", "error", err)
	}
}
