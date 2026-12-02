package handlers

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) ListContactPoints(ctx context.Context, p orchestratorapi.ListContactPointsParams) ([]orchestratorapi.ContactPoint, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	var email *string
	if p.Email.IsSet() {
		email = &p.Email.Value
	}
	v, err := h.scientificMetadataClient.ListContactPoints(ctx, actor, email)
	if err != nil {
		return nil, fmt.Errorf("list contact points: %w", err)
	}
	out := []orchestratorapi.ContactPoint{}
	for _, x := range v.ContactPoints {
		mapped, err := toAPIProtoContactPoint(x)
		if err != nil {
			return nil, err
		}
		out = append(out, mapped)
	}
	return out, nil
}

func (h *ogenHandler) GetContactPoint(ctx context.Context, q orchestratorapi.GetContactPointParams) (*orchestratorapi.ContactPoint, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	v, err := h.scientificMetadataClient.GetContactPoint(ctx, actor, q.ContactPointId.String())
	if err != nil {
		return nil, fmt.Errorf("get contact point: %w", err)
	}
	r, err := toAPIProtoContactPoint(v.ContactPoint)
	if err != nil {
		return nil, fmt.Errorf("get contact point: %w", err)
	}
	return &r, nil
}

func (h *ogenHandler) ListOrganizations(ctx context.Context, p orchestratorapi.ListOrganizationsParams) ([]orchestratorapi.CanonicalOrganization, error) {
	var name, countryCode *string
	if p.Name.IsSet() {
		name = &p.Name.Value
	}
	if p.CountryCode.IsSet() {
		countryCode = &p.CountryCode.Value
	}
	v, err := h.organizations.List(ctx, name, countryCode)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	out := []orchestratorapi.CanonicalOrganization{}
	for _, x := range v.Organizations {
		mapped, err := toAPIProtoOrganization(x)
		if err != nil {
			return nil, err
		}
		out = append(out, mapped)
	}
	return out, nil
}

func (h *ogenHandler) GetOrganization(ctx context.Context, p orchestratorapi.GetOrganizationParams) (*orchestratorapi.CanonicalOrganization, error) {
	v, err := h.organizations.Get(ctx, p.OrganizationId.String())
	if err != nil {
		return nil, fmt.Errorf("get organization: %w", err)
	}
	r, err := toAPIProtoOrganization(v.Organization)
	if err != nil {
		return nil, fmt.Errorf("get organization: %w", err)
	}
	return &r, nil
}

func (h *ogenHandler) CreateOrganization(ctx context.Context, q *orchestratorapi.CreateOrganizationRequest) (*orchestratorapi.CanonicalOrganization, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	v, err := h.organizations.Create(ctx, a, toDomainCreateOrganization(q))
	if err != nil {
		return nil, fmt.Errorf("create organization: %w", err)
	}
	r, err := toAPIProtoOrganization(v)
	if err != nil {
		return nil, fmt.Errorf("create organization: %w", err)
	}
	return &r, nil
}

func (h *ogenHandler) ReplaceOrganization(ctx context.Context, q *orchestratorapi.ReplaceOrganizationRequest, p orchestratorapi.ReplaceOrganizationParams) (*orchestratorapi.CanonicalOrganization, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	v, err := h.organizations.Replace(ctx, a, p.OrganizationId.String(), toDomainReplaceOrganization(q))
	if err != nil {
		return nil, fmt.Errorf("replace organization: %w", err)
	}
	r, err := toAPIProtoOrganization(v)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) CreateContactPoint(ctx context.Context, q *orchestratorapi.CreateContactPointRequest) (*orchestratorapi.ContactPoint, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	v, err := h.contactPoints.Create(ctx, a, q.Email)
	if err != nil {
		return nil, err
	}
	r, err := toAPIProtoContactPoint(v)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) ReplaceContactPoint(ctx context.Context, q *orchestratorapi.ReplaceContactPointRequest, p orchestratorapi.ReplaceContactPointParams) (*orchestratorapi.ContactPoint, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	v, err := h.contactPoints.Replace(ctx, a, p.ContactPointId.String(), q.Email)
	if err != nil {
		return nil, err
	}
	r, err := toAPIProtoContactPoint(v)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) DeleteContactPoint(ctx context.Context, p orchestratorapi.DeleteContactPointParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	return h.contactPoints.Delete(ctx, a, p.ContactPointId.String())
}

func (h *ogenHandler) DeleteOrganization(ctx context.Context, p orchestratorapi.DeleteOrganizationParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	if err := h.organizations.Delete(ctx, a, p.OrganizationId.String()); err != nil {
		return fmt.Errorf("delete organization: %w", err)
	}
	return nil
}
