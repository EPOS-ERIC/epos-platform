// Package contactrequest orchestrates preparation and synchronous delivery of contact emails.
package contactrequest

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"github.com/google/uuid"
)

type scientificMetadata interface {
	PrepareResourceContactRequestEmails(context.Context, string, domain.ResourceType, uuid.UUID, string) ([]domain.ContactRequestEmail, error)
	PrepareDistributionContactRequestEmails(context.Context, string, uuid.UUID, string) ([]domain.ContactRequestEmail, error)
}

type EmailSender interface {
	SendContactRequest(context.Context, domain.ContactRequestEmail) error
}

type Service struct {
	scientificMetadata scientificMetadata
	sender             EmailSender
}

func New(scientificMetadata scientificMetadata, sender EmailSender) *Service {
	return &Service{
		scientificMetadata: scientificMetadata,
		sender:             sender,
	}
}

func (s *Service) RequestResource(ctx context.Context, actorID string, resourceType domain.ResourceType, resourceID uuid.UUID, message string) error {
	emails, err := s.scientificMetadata.PrepareResourceContactRequestEmails(ctx, actorID, resourceType, resourceID, message)
	if err != nil {
		return fmt.Errorf("prepare resource contact request emails: %w", err)
	}

	return s.send(ctx, emails)
}

func (s *Service) RequestDistribution(ctx context.Context, actorID string, distributionID uuid.UUID, message string) error {
	emails, err := s.scientificMetadata.PrepareDistributionContactRequestEmails(ctx, actorID, distributionID, message)
	if err != nil {
		return fmt.Errorf("prepare distribution contact request emails: %w", err)
	}

	return s.send(ctx, emails)
}

func (s *Service) send(ctx context.Context, emails []domain.ContactRequestEmail) error {
	if len(emails) == 0 {
		return apperror.New(apperror.CodeNotFound, "No contact points are available for this resource.")
	}
	if s.sender == nil {
		return apperror.New(apperror.CodeUpstreamUnavailable, "Unable to send email to contact points.")
	}

	sent := false
	for _, email := range emails {
		if err := s.sender.SendContactRequest(ctx, email); err != nil {
			continue
		}

		sent = true
	}

	if sent {
		return nil
	}

	return apperror.New(apperror.CodeUpstreamUnavailable, "Unable to send email to contact points.")
}
