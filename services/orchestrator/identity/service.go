// Package identity contains Orchestrator user and group identity use-cases.
package identity

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/clients"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
)

type Service struct {
	scientificMetadata *clients.ScientificMetadata
	log                *slog.Logger
}

func NewService(log *slog.Logger, scientificMetadata *clients.ScientificMetadata) *Service {
	return &Service{
		scientificMetadata: scientificMetadata,
		log:                log.With("component", "identity-service"),
	}
}

func (s *Service) GetUser(ctx context.Context, actorID, id string) (domain.User, error) {
	if id == "" {
		return domain.User{}, fmt.Errorf("invalid user id: %w", apperror.Default(apperror.CodeValidationFailed))
	}

	user, err := s.scientificMetadata.GetUser(ctx, actorID, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user from scientific-metadata: %w", err)
	}

	return user, nil
}

func (s *Service) EnsureUser(ctx context.Context, identity domain.ActorIdentity) (domain.User, error) {
	user, err := s.scientificMetadata.GetUser(ctx, identity.AuthIdentifier, identity.AuthIdentifier)
	if apperror.IsCode(err, apperror.CodeNotFound) {
		err = s.scientificMetadata.ProvisionUser(ctx, identity)
		if err == nil || apperror.IsCode(err, apperror.CodeConflict) {
			user, err = s.GetUser(ctx, identity.AuthIdentifier, identity.AuthIdentifier)
		}
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("ensure scientific-metadata user: %w", err)
	}

	return user, nil
}

func (s *Service) UserForAPIToken(ctx context.Context, digest []byte) (domain.User, error) {
	userID, err := s.scientificMetadata.ValidateUserAPIToken(ctx, digest)
	if err != nil {
		return domain.User{}, err
	}

	return s.GetUser(ctx, userID, userID)
}
