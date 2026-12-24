package mcp

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"slices"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	pb "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
	"github.com/google/uuid"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxSearchMatches = 25

type draftEditsInput struct {
	Draft jsontext.Value `json:"draft"`
	Patch jsontext.Value `json:"patch"`
}

func proposeDraftEdits(_ context.Context, _ *sdk.CallToolRequest, input draftEditsInput) (*sdk.CallToolResult, DraftProposal, error) {
	proposal, err := ProposeDraftEdits(input.Draft, input.Patch)
	return nil, proposal, err
}

type categoryLookupInput struct {
	GroupID string `json:"group_id" jsonschema:"UUID of the group whose categories to list."`
}

type categoryMatch struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	ParentCategoryID *string `json:"parent_category_id" jsonschema:"Parent category ID, or null for a root category."`
}

type categoryLookupResult struct {
	Categories []categoryMatch `json:"categories"`
}

type organizationSearchInput struct {
	Name        string  `json:"name" jsonschema:"Nonblank organization name or name fragment."`
	CountryCode *string `json:"country_code,omitempty" jsonschema:"Optional country code to narrow the results."`
}

type organizationMatch struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Locality string `json:"locality,omitempty"`
	Country  string `json:"country,omitempty"`
}

type contactPointSearchInput struct {
	Query string `json:"query" jsonschema:"Nonblank email address or email fragment."`
}

type contactPointMatch struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type searchResult[T any] struct {
	Matches   []T  `json:"matches"`
	Truncated bool `json:"truncated" jsonschema:"True if more records matched. Narrow the query to see more relevant results."`
}

func (t Service) listGroupCategories(ctx context.Context, _ *sdk.CallToolRequest, input categoryLookupInput) (*sdk.CallToolResult, categoryLookupResult, error) {
	groupID, err := uuid.Parse(input.GroupID)
	if err != nil || groupID == uuid.Nil {
		return nil, categoryLookupResult{}, errors.New("group_id must be a nonzero UUID")
	}

	response, err := t.metadata.ListCategories(ctx, &pb.ListCategoriesRequest{GroupId: groupID.String()})
	if err != nil {
		return nil, categoryLookupResult{}, lookupError(err)
	}

	categories := make([]categoryMatch, 0, len(response.GetCategories()))
	for _, category := range response.GetCategories() {
		categories = append(categories, categoryMatch{
			ID:               category.GetId(),
			Name:             category.GetName(),
			ParentCategoryID: category.ParentCategoryId,
		})
	}

	return nil, categoryLookupResult{Categories: categories}, nil
}

func (t Service) searchOrganizations(ctx context.Context, _ *sdk.CallToolRequest, input organizationSearchInput) (*sdk.CallToolResult, searchResult[organizationMatch], error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, searchResult[organizationMatch]{}, errors.New("name must not be blank")
	}

	response, err := t.organizations.List(ctx, &name, input.CountryCode)
	if err != nil {
		return nil, searchResult[organizationMatch]{}, lookupError(err)
	}

	organizations := response.GetOrganizations()
	matches := organizations[:min(len(organizations), maxSearchMatches)]
	result := searchResult[organizationMatch]{
		Matches:   make([]organizationMatch, 0, len(matches)),
		Truncated: len(matches) < len(organizations),
	}
	for _, organization := range matches {
		result.Matches = append(result.Matches, organizationMatch{
			ID:       organization.GetId(),
			Name:     organization.GetName(),
			Locality: organization.GetLocality(),
			Country:  organization.GetCountry(),
		})
	}

	return nil, result, nil
}

func (t Service) searchContactPoints(ctx context.Context, _ *sdk.CallToolRequest, input contactPointSearchInput) (*sdk.CallToolResult, searchResult[contactPointMatch], error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, searchResult[contactPointMatch]{}, apperror.Default(apperror.CodeUnauthenticated)
	}

	query := strings.TrimSpace(input.Query)
	if query == "" {
		return nil, searchResult[contactPointMatch]{}, errors.New("query must not be blank")
	}

	response, err := t.metadata.ListContactPoints(ctx, actor, &query)
	if err != nil {
		return nil, searchResult[contactPointMatch]{}, lookupError(err)
	}

	contacts := response.GetContactPoints()
	slices.SortStableFunc(contacts, func(a, b *pb.ContactPoint) int {
		aExact := strings.EqualFold(a.GetEmail(), query)
		bExact := strings.EqualFold(b.GetEmail(), query)
		switch {
		case aExact == bExact:
			return 0
		case aExact:
			return -1
		default:
			return 1
		}
	})

	matches := contacts[:min(len(contacts), maxSearchMatches)]
	result := searchResult[contactPointMatch]{
		Matches:   make([]contactPointMatch, 0, len(matches)),
		Truncated: len(matches) < len(contacts),
	}

	for _, contact := range matches {
		result.Matches = append(result.Matches, contactPointMatch{ID: contact.GetId(), Email: contact.GetEmail()})
	}

	return nil, result, nil
}

func lookupError(err error) error {
	if appErr, ok := errors.AsType[*apperror.AppError](err); ok {
		return apperror.New(appErr.Code, appErr.Detail)
	}

	return apperror.Default(apperror.CodeInternal)
}
