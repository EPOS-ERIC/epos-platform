package handlers

import (
	"context"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/internal/authcontext"
)

func (h *ogenHandler) ListGroups(ctx context.Context, p orchestratorapi.ListGroupsParams) ([]orchestratorapi.Group, error) {
	request := &scientificmetadatav1.ListGroupsRequest{}
	if p.ConceptId.IsSet() {
		conceptID := p.ConceptId.Value.String()
		request.ConceptId = &conceptID
	}
	if p.Name.IsSet() {
		request.Name = &p.Name.Value
	}
	if p.Position.IsSet() {
		position := p.Position.Value
		request.Position = &position
	}
	v, err := h.scientificMetadataClient.ListGroups(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("list groups: %w", err)
	}
	out := []orchestratorapi.Group{}
	for _, x := range v.Groups {
		mapped, err := toAPIProtoGroup(x)
		if err != nil {
			return nil, err
		}
		out = append(out, mapped)
	}
	return out, nil
}

func toAPIProtoGroup(v *scientificmetadatav1.Group) (orchestratorapi.Group, error) {
	if v == nil {
		return orchestratorapi.Group{}, fmt.Errorf("decode scientific-metadata group: response is empty")
	}
	id, err := parseUUID("group.id", v.Id)
	if err != nil {
		return orchestratorapi.Group{}, err
	}
	concept, err := parseUUID("group.concept_id", v.ConceptId)
	if err != nil {
		return orchestratorapi.Group{}, err
	}
	return orchestratorapi.Group{
		ID:          id,
		Name:        v.Name,
		Description: toAPINilString(v.Description),
		Label:       toAPINilString(v.Label),
		Logo:        toAPINilString(v.Logo),
		Page:        toAPINilString(v.Page),
		Color:       toAPINilString(v.Color),
		Position:    v.Position,
		ConceptID:   concept,
	}, nil
}

func (h *ogenHandler) GetGroup(ctx context.Context, q orchestratorapi.GetGroupParams) (*orchestratorapi.Group, error) {
	v, err := h.scientificMetadataClient.GetGroup(ctx, &scientificmetadatav1.GetGroupRequest{GroupId: q.GroupId.String()})
	if err != nil {
		return nil, fmt.Errorf("get group: %w", err)
	}
	r, err := toAPIProtoGroup(v.Group)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) CreateGroup(ctx context.Context, q *orchestratorapi.CreateGroupRequest) (*orchestratorapi.Group, error) {
	actor, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	in := &scientificmetadatav1.CreateGroupRequest{
		Name:        q.Name,
		Description: toClientStringPtr(q.Description),
		Label:       toClientStringPtr(q.Label),
		Logo:        toClientStringPtr(q.Logo),
		Page:        toClientStringPtr(q.Page),
		Color:       toClientStringPtr(q.Color),
		ConceptId:   q.ConceptID.String(),
		Position:    q.Position.Or(0),
	}
	v, err := h.scientificMetadataClient.CreateGroup(ctx, actor, in)
	if err != nil {
		return nil, fmt.Errorf("create group: %w", err)
	}
	r, err := toAPIProtoGroup(v.Group)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) ReplaceGroup(ctx context.Context, q *orchestratorapi.ReplaceGroupRequest, params orchestratorapi.ReplaceGroupParams) (*orchestratorapi.Group, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	in := &scientificmetadatav1.ReplaceGroupRequest{
		GroupId:     params.GroupId.String(),
		Name:        q.Name,
		Description: toClientStringPtr(q.Description),
		Label:       toClientStringPtr(q.Label),
		Logo:        toClientStringPtr(q.Logo),
		Page:        toClientStringPtr(q.Page),
		Color:       toClientStringPtr(q.Color),
		ConceptId:   q.ConceptID.String(),
		Position:    q.Position.Or(0),
	}
	v, err := h.scientificMetadataClient.ReplaceGroup(ctx, a, in)
	if err != nil {
		return nil, fmt.Errorf("replace group: %w", err)
	}
	r, err := toAPIProtoGroup(v.Group)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) ListGroupCategories(ctx context.Context, q orchestratorapi.ListGroupCategoriesParams) ([]orchestratorapi.Category, error) {
	request := &scientificmetadatav1.ListCategoriesRequest{GroupId: q.GroupId.String()}
	if q.Name.IsSet() {
		request.Name = &q.Name.Value
	}
	if q.ParentCategoryId.IsSet() {
		parentCategoryID := q.ParentCategoryId.Value.String()
		request.ParentCategoryId = &parentCategoryID
	}
	v, err := h.scientificMetadataClient.ListCategories(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	out := []orchestratorapi.Category{}
	for _, x := range v.Categories {
		mapped, err := toAPIProtoCategory(x)
		if err != nil {
			return nil, err
		}
		out = append(out, mapped)
	}
	return out, nil
}

func (h *ogenHandler) GetGroupCategory(ctx context.Context, q orchestratorapi.GetGroupCategoryParams) (*orchestratorapi.Category, error) {
	v, err := h.scientificMetadataClient.GetCategory(ctx, &scientificmetadatav1.GetCategoryRequest{
		GroupId:    q.GroupId.String(),
		CategoryId: q.CategoryId.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("get category: %w", err)
	}
	r, err := toAPIProtoCategory(v.Category)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) CreateGroupCategory(ctx context.Context, q *orchestratorapi.CreateCategoryRequest, params orchestratorapi.CreateGroupCategoryParams) (*orchestratorapi.Category, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	in := &scientificmetadatav1.CreateCategoryRequest{
		GroupId: params.GroupId.String(),
		Name:    q.Name,
	}
	if q.ParentCategoryID.Set && !q.ParentCategoryID.Null {
		in.ParentCategoryId = new(q.ParentCategoryID.Value.String())
	}
	v, err := h.scientificMetadataClient.CreateCategory(ctx, a, in)
	if err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}
	r, err := toAPIProtoCategory(v.Category)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) ReplaceGroupCategory(ctx context.Context, q *orchestratorapi.ReplaceCategoryRequest, params orchestratorapi.ReplaceGroupCategoryParams) (*orchestratorapi.Category, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	in := &scientificmetadatav1.ReplaceCategoryRequest{
		GroupId:    params.GroupId.String(),
		CategoryId: params.CategoryId.String(),
		Name:       q.Name,
	}
	if !q.ParentCategoryID.Null {
		in.ParentCategoryId = new(q.ParentCategoryID.Value.String())
	}
	v, err := h.scientificMetadataClient.ReplaceCategory(ctx, a, in)
	if err != nil {
		return nil, fmt.Errorf("replace category: %w", err)
	}
	r, err := toAPIProtoCategory(v.Category)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) DecideGroupRoleRequest(ctx context.Context, p orchestratorapi.DecideGroupRoleRequestParams) (*orchestratorapi.GroupMembership, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	decision, err := toProtoDecision(p.Decision)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.DecideRoleRequest(ctx, p.GroupId.String(), p.RequestId.String(), decision, a)
	if err != nil {
		return nil, fmt.Errorf("decide role request: %w", err)
	}
	r, err := toAPIProtoGroupMembership(v.Membership)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) AssignGroupRole(ctx context.Context, p orchestratorapi.AssignGroupRoleParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	role, err := toProtoGroupRole(p.Role)
	if err != nil {
		return err
	}
	if err := h.scientificMetadataClient.AssignGroupRole(ctx, p.GroupId.String(), p.UserId, role, a); err != nil {
		return fmt.Errorf("assign group role: %w", err)
	}
	return nil
}

func (h *ogenHandler) RemoveGroupRole(ctx context.Context, p orchestratorapi.RemoveGroupRoleParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	role, err := toProtoGroupRole(p.Role)
	if err != nil {
		return err
	}
	if err := h.scientificMetadataClient.RemoveGroupRole(ctx, p.GroupId.String(), p.UserId, role, a); err != nil {
		return fmt.Errorf("remove group role: %w", err)
	}
	return nil
}

func (h *ogenHandler) GrantGroupPermission(ctx context.Context, p orchestratorapi.GrantGroupPermissionParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	permission, err := domain.NewGroupPermission(string(p.Permission))
	if err != nil {
		return fmt.Errorf("map group permission: %w", err)
	}
	if err := h.scientificMetadataClient.GrantGroupPermission(ctx, p.GroupId.String(), p.UserId, permission, a); err != nil {
		return fmt.Errorf("grant group permission: %w", err)
	}
	return nil
}

func (h *ogenHandler) RevokeGroupPermission(ctx context.Context, p orchestratorapi.RevokeGroupPermissionParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	permission, err := domain.NewGroupPermission(string(p.Permission))
	if err != nil {
		return fmt.Errorf("map group permission: %w", err)
	}
	if err := h.scientificMetadataClient.RevokeGroupPermission(ctx, p.GroupId.String(), p.UserId, permission, a); err != nil {
		return fmt.Errorf("revoke group permission: %w", err)
	}
	return nil
}

func (h *ogenHandler) WithdrawGroupMembershipRequest(ctx context.Context, p orchestratorapi.WithdrawGroupMembershipRequestParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	if err := h.scientificMetadataClient.WithdrawMembershipRequest(ctx, p.GroupId.String(), a); err != nil {
		return fmt.Errorf("withdraw membership request: %w", err)
	}
	return nil
}

func (h *ogenHandler) WithdrawGroupRoleRequest(ctx context.Context, p orchestratorapi.WithdrawGroupRoleRequestParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	if err := h.scientificMetadataClient.WithdrawRoleRequest(ctx, p.GroupId.String(), p.RequestId.String(), a); err != nil {
		return fmt.Errorf("withdraw role request: %w", err)
	}
	return nil
}

func (h *ogenHandler) RequestGroupRole(ctx context.Context, q *orchestratorapi.CreateRoleRequest, p orchestratorapi.RequestGroupRoleParams) (*orchestratorapi.RoleRequest, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	role, err := toProtoRoleRequestRole(q.Role)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.RequestRole(ctx, p.GroupId.String(), role, a)
	if err != nil {
		return nil, fmt.Errorf("request role: %w", err)
	}
	r, err := toAPIProtoRoleRequest(v.Request)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) DeleteGroupCategory(ctx context.Context, params orchestratorapi.DeleteGroupCategoryParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	if _, err := h.scientificMetadataClient.DeleteCategory(ctx, a, &scientificmetadatav1.DeleteCategoryRequest{GroupId: params.GroupId.String(), CategoryId: params.CategoryId.String()}); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	return nil
}

func (h *ogenHandler) DeleteGroup(ctx context.Context, p orchestratorapi.DeleteGroupParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	if _, err := h.scientificMetadataClient.DeleteGroup(ctx, a, &scientificmetadatav1.DeleteGroupRequest{GroupId: p.GroupId.String()}); err != nil {
		return fmt.Errorf("delete group: %w", err)
	}
	return nil
}

func (h *ogenHandler) ListGroupMemberships(ctx context.Context, params orchestratorapi.ListGroupMembershipsParams) ([]orchestratorapi.GroupMembership, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	v, err := h.scientificMetadataClient.ListGroupMemberships(ctx, a, &scientificmetadatav1.ListGroupMembershipsRequest{GroupId: params.GroupId.String()})
	if err != nil {
		return nil, fmt.Errorf("list group memberships: %w", err)
	}
	out := []orchestratorapi.GroupMembership{}
	for _, x := range v.Memberships {
		mapped, err := toAPIProtoGroupMembership(x)
		if err != nil {
			return nil, err
		}
		out = append(out, mapped)
	}
	return out, nil
}

func (h *ogenHandler) RequestGroupMembership(ctx context.Context, q *orchestratorapi.CreateMembershipRequest, params orchestratorapi.RequestGroupMembershipParams) (*orchestratorapi.GroupMembership, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	roles := make([]scientificmetadatav1.GroupRole, len(q.Roles))
	for i := range q.Roles {
		role, err := toProtoMembershipRole(q.Roles[i])
		if err != nil {
			return nil, err
		}
		roles[i] = role
	}
	v, err := h.scientificMetadataClient.RequestMembership(ctx, params.GroupId.String(), a, roles)
	if err != nil {
		return nil, fmt.Errorf("request membership: %w", err)
	}
	r, err := toAPIProtoGroupMembership(v.Membership)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) DecideGroupMembership(ctx context.Context, params orchestratorapi.DecideGroupMembershipParams) (*orchestratorapi.GroupMembership, error) {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return nil, apperror.Default(apperror.CodeUnauthenticated)
	}
	decision, err := toProtoDecision(params.Decision)
	if err != nil {
		return nil, err
	}
	v, err := h.scientificMetadataClient.DecideMembership(ctx, params.GroupId.String(), params.UserId, decision, a)
	if err != nil {
		return nil, fmt.Errorf("decide membership: %w", err)
	}
	r, err := toAPIProtoGroupMembership(v.Membership)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (h *ogenHandler) DeleteGroupMembership(ctx context.Context, params orchestratorapi.DeleteGroupMembershipParams) error {
	a, ok := authcontext.ActorID(ctx)
	if !ok {
		return apperror.Default(apperror.CodeUnauthenticated)
	}
	if err := h.scientificMetadataClient.RevokeMembership(ctx, params.GroupId.String(), params.UserId, a); err != nil {
		return fmt.Errorf("revoke membership: %w", err)
	}
	return nil
}
