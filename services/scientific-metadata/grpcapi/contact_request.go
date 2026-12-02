package grpcapi

import (
	"context"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/contactrequests"
)

type ContactRequestServer struct {
	scientificmetadatav1.UnimplementedContactRequestServiceServer
	contactRequests *contactrequests.Service
}

func NewContactRequest(contactRequests *contactrequests.Service) *ContactRequestServer {
	return &ContactRequestServer{contactRequests: contactRequests}
}

func (s *ContactRequestServer) PrepareEmails(ctx context.Context, request *scientificmetadatav1.PrepareEmailsRequest) (*scientificmetadatav1.PrepareEmailsResponse, error) {
	if request == nil {
		return nil, apperror.New(apperror.CodeValidationFailed, "contact request is required")
	}

	actor, err := actorFromContext(ctx)
	if err != nil {
		return nil, err
	}

	target, err := toDomainContactRequestTarget(request)
	if err != nil {
		return nil, err
	}

	emails, err := s.contactRequests.Prepare(ctx, actor, target, request.GetMessage())
	if err != nil {
		return nil, err
	}

	return &scientificmetadatav1.PrepareEmailsResponse{Emails: toProtoPreparedContactEmails(emails)}, nil
}
