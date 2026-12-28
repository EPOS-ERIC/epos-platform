// Package resource orchestrates resource reads and conversion discovery.
package resource

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	metadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"github.com/google/uuid"
)

type scientificMetadata interface {
	GetResourceVersion(context.Context, string, domain.ResourceType, uuid.UUID, uuid.UUID) (*metadatav1.GetResourceVersionResponse, domain.ResourceVersion, error)
	CopyResource(context.Context, string, string, metadatav1.ResourceType, string) (*metadatav1.CopyPublishedResourceResponse, map[uuid.UUID]uuid.UUID, error)
	CreateResourceDraftFromPublication(context.Context, string, metadatav1.ResourceType, string) (*metadatav1.DraftResourceFromPublicationResponse, map[uuid.UUID]uuid.UUID, error)
	CreateResourceDraftFromArchive(context.Context, string, metadatav1.ResourceType, string, string) (*metadatav1.DraftResourceFromArchiveResponse, map[uuid.UUID]uuid.UUID, error)
	ReplaceResourceDraft(context.Context, string, string, string, *metadatav1.ReplaceResourceDraftRequest) (*metadatav1.ReplaceResourceDraftResponse, []uuid.UUID, error)
	DiscardResourceDraft(context.Context, string, metadatav1.ResourceType, string, string) ([]uuid.UUID, error)
	PrepareDatasetSubmission(context.Context, string, string, string) (int32, []domain.SubmissionDistribution, error)
	SubmitResource(context.Context, string, metadatav1.ResourceType, string, string, *int32) (*metadatav1.SubmitResourceResponse, error)
}

type dataAccessor interface {
	CheckAccess(context.Context, domain.PreparedRequest) (domain.RetrievalResponse, error)
}

type converter interface {
	AvailableConversions(context.Context) ([]domain.AvailableConversion, error)
	CopyRelations(context.Context, string, map[uuid.UUID]uuid.UUID) error
	RemoveRelations(context.Context, string, []uuid.UUID) error
}

type Service struct {
	metadata     scientificMetadata
	converter    converter
	log          *slog.Logger
	dataAccessor dataAccessor
}

func New(log *slog.Logger, metadata scientificMetadata, converter converter, dataAccessor dataAccessor) *Service {
	return &Service{
		metadata:     metadata,
		converter:    converter,
		log:          log,
		dataAccessor: dataAccessor,
	}
}

// Submit returns the upstream response unchanged after distribution checks.
func (s *Service) Submit(ctx context.Context, actor string, kind metadatav1.ResourceType, id, version string) (*metadatav1.SubmitResourceResponse, error) {
	var testedRevision *int32
	if kind == metadatav1.ResourceType_RESOURCE_TYPE_DATASET {
		revision, targets, err := s.metadata.PrepareDatasetSubmission(ctx, actor, id, version)
		if err != nil {
			return nil, fmt.Errorf("prepare submission: %w", err)
		}

		failures := make([]string, len(targets))
		var wg sync.WaitGroup
		for i, target := range targets {
			wg.Go(func() {
				response, err := s.dataAccessor.CheckAccess(ctx, target.Request)
				if err != nil {
					reason := "request failed"
					if apperror.IsCode(err, apperror.CodeUpstreamTimeout) {
						reason = "request timed out"
					} else if apperror.IsCode(err, apperror.CodeUpstreamUnavailable) {
						reason = "could not connect to the provider"
					}

					failures[i] = fmt.Sprintf("Request for url '%s' failed: %s.", target.Request.URL, reason)

					return
				}

				if response.Body != nil {
					defer response.Body.Close()
				}

				if response.StatusCode < 200 || response.StatusCode >= 300 {
					failures[i] = fmt.Sprintf("Request for url '%s' failed: HTTP %d.", target.Request.URL, response.StatusCode)
					return
				}

				if response.Body == nil {
					failures[i] = fmt.Sprintf("Request for url '%s' failed: empty response.", target.Request.URL)
					return
				}

				var b [1]byte
				n, readErr := response.Body.Read(b[:])
				if n == 0 {
					reason := "response read failed"
					if readErr == io.EOF {
						reason = "empty response"
					}

					failures[i] = fmt.Sprintf("Request for url '%s' failed: %s.", target.Request.URL, reason)
				}
			})
		}

		wg.Wait()
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		details := make([]string, 0, len(failures))
		for _, failure := range failures {
			if failure != "" {
				details = append(details, failure)
			}
		}

		if len(details) > 0 {
			return nil, apperror.New(apperror.CodeSubmissionCheckFailed, strings.Join(details, " "))
		}

		testedRevision = &revision
	}

	return s.metadata.SubmitResource(ctx, actor, kind, id, version, testedRevision)
}

func (s *Service) GetVersion(ctx context.Context, actor string, resourceType domain.ResourceType, resourceID, versionID uuid.UUID) (*metadatav1.GetResourceVersionResponse, domain.ResourceVersion, error) {
	response, resource, err := s.metadata.GetResourceVersion(ctx, actor, resourceType, resourceID, versionID)
	if err != nil {
		return nil, domain.ResourceVersion{}, fmt.Errorf("get resource version: %w", err)
	}

	if !resource.IsDataset {
		return response, resource, nil
	}

	conversions, err := s.converter.AvailableConversions(ctx)
	if apperror.IsCode(err, apperror.CodeUpstreamUnavailable) || apperror.IsCode(err, apperror.CodeUpstreamTimeout) {
		return response, resource, nil
	}
	if err != nil {
		return nil, domain.ResourceVersion{}, fmt.Errorf("list available conversions: %w", err)
	}

	resource.ConversionsByDistribution = make(map[uuid.UUID][]domain.AvailableConversion, len(conversions))
	for _, conversion := range conversions {
		resource.ConversionsByDistribution[conversion.DistributionID] = append(resource.ConversionsByDistribution[conversion.DistributionID], conversion)
	}

	return response, resource, nil
}

func (s *Service) Copy(ctx context.Context, actor, group string, kind metadatav1.ResourceType, id string) (*metadatav1.CopyPublishedResourceResponse, error) {
	response, pairs, err := s.metadata.CopyResource(ctx, actor, group, kind, id)
	if err != nil {
		return nil, err
	}

	if err := s.converter.CopyRelations(ctx, actor, pairs); err != nil {
		s.log.ErrorContext(ctx, "copy converter relations failed", "resource_id", id, "distribution_pairs", distributionPairsAsStrings(pairs), "error", err)
	}

	return response, nil
}

func (s *Service) DraftPublication(ctx context.Context, actor string, kind metadatav1.ResourceType, id string) (*metadatav1.DraftResourceFromPublicationResponse, error) {
	response, pairs, err := s.metadata.CreateResourceDraftFromPublication(ctx, actor, kind, id)
	if err != nil {
		return nil, err
	}

	if err := s.converter.CopyRelations(ctx, actor, pairs); err != nil {
		s.log.ErrorContext(ctx, "copy converter relations failed", "resource_id", id, "distribution_pairs", distributionPairsAsStrings(pairs), "error", err)
	}

	return response, nil
}

func (s *Service) DraftArchive(ctx context.Context, actor string, kind metadatav1.ResourceType, id, versionID string) (*metadatav1.DraftResourceFromArchiveResponse, error) {
	response, pairs, err := s.metadata.CreateResourceDraftFromArchive(ctx, actor, kind, id, versionID)
	if err != nil {
		return nil, err
	}

	if err := s.converter.CopyRelations(ctx, actor, pairs); err != nil {
		s.log.ErrorContext(ctx, "copy converter relations failed", "resource_id", id, "distribution_pairs", distributionPairsAsStrings(pairs), "error", err)
	}

	return response, nil
}

func (s *Service) Replace(ctx context.Context, actor, id, version string, request *metadatav1.ReplaceResourceDraftRequest) (*metadatav1.ReplaceResourceDraftResponse, error) {
	response, removed, err := s.metadata.ReplaceResourceDraft(ctx, actor, id, version, request)
	if err != nil {
		return nil, err
	}

	if err := s.converter.RemoveRelations(ctx, actor, removed); err != nil {
		s.log.ErrorContext(ctx, "remove converter relations failed", "resource_id", id, "removed_distribution_ids", distributionIDsAsStrings(removed), "error", err)
	}

	return response, nil
}

func (s *Service) Discard(ctx context.Context, actor string, kind metadatav1.ResourceType, id, version string) error {
	removed, err := s.metadata.DiscardResourceDraft(ctx, actor, kind, id, version)
	if err != nil {
		return err
	}

	if err := s.converter.RemoveRelations(ctx, actor, removed); err != nil {
		s.log.ErrorContext(ctx, "remove converter relations failed", "resource_id", id, "removed_distribution_ids", distributionIDsAsStrings(removed), "error", err)
	}

	return nil
}

func distributionPairsAsStrings(pairs map[uuid.UUID]uuid.UUID) map[string]string {
	formatted := make(map[string]string, len(pairs))
	for source, target := range pairs {
		formatted[source.String()] = target.String()
	}
	return formatted
}

func distributionIDsAsStrings(ids []uuid.UUID) []string {
	formatted := make([]string, len(ids))
	for i, id := range ids {
		formatted[i] = id.String()
	}
	return formatted
}
