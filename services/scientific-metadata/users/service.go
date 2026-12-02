// Package users provides Scientific Metadata user operations.
package users

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
)

type Store interface {
	GetUserByID(context.Context, string) (domain.User, error)
	ListUsers(context.Context) ([]domain.UserSummary, error)
	CreateUser(context.Context, domain.UserClaims) (domain.User, error)
	GrantGlobalPermission(context.Context, string, domain.GlobalPermission, string) (bool, error)
	RevokeGlobalPermission(context.Context, string, domain.GlobalPermission) error
	AssignGlobalRole(context.Context, string, string, string) (bool, error)
	RemoveGlobalRole(context.Context, string, string) error
	BlockUser(context.Context, string, string, string) error
	UnblockUser(context.Context, string) error
	IssueAPIToken(context.Context, string, []byte) error
	RotateAPIToken(context.Context, string, []byte) error
	RevokeAPIToken(context.Context, string) error
	FindUserByTokenDigest(context.Context, []byte) (string, error)
}

type Authorizer interface {
	CanReadUser(context.Context, string, string) (domain.Result, error)
	CanListUsers(context.Context, string) (domain.Result, error)
	AuthorizeGlobal(context.Context, string, domain.GlobalPermission) (domain.Result, error)
	AuthorizeActiveUser(context.Context, string) (domain.Result, error)
}

type Notifier interface {
	Build(context.Context, domain.NotificationEvent) ([]domain.Notification, error)
}

type Service struct {
	store      Store
	authorizer Authorizer
	log        *slog.Logger
	notifier   Notifier
}

func New(log *slog.Logger, store Store, authorizer Authorizer, notifier Notifier) *Service {
	if log == nil {
		panic("users: nil logger")
	}
	if store == nil {
		panic("users: nil store")
	}
	if authorizer == nil {
		panic("users: nil authorizer")
	}
	if notifier == nil {
		panic("users: nil notifier")
	}
	return &Service{
		store:      store,
		authorizer: authorizer,
		log:        log.With("component", "users-service"),
		notifier:   notifier,
	}
}

func (s *Service) GetByID(ctx context.Context, actorID, userID string) (domain.User, error) {
	if userID == "self" {
		userID = actorID
	}

	// Resolve self before authorization so callers can distinguish a missing
	// authenticated user and provision it. Keep this limited to self-reads to
	// avoid exposing whether other user IDs exist to unauthorized callers.
	var self domain.User
	var err error
	if actorID == userID {
		self, err = s.store.GetUserByID(ctx, userID)
		if apperror.IsCode(err, apperror.CodeNotFound) {
			return domain.User{}, apperror.Default(apperror.CodeNotFound)
		}
		if err != nil {
			return domain.User{}, fmt.Errorf("get user by id: %w", err)
		}
	}

	allowed, err := s.authorizer.CanReadUser(ctx, actorID, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("authorize user read: %w", err)
	}

	if !allowed.Allowed {
		return domain.User{}, apperror.Default(apperror.CodePermissionDenied)
	}

	if actorID == userID {
		return self, nil
	}

	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (s *Service) List(ctx context.Context, actorID string) ([]domain.UserSummary, error) {
	allowed, err := s.authorizer.CanListUsers(ctx, actorID)
	if err != nil {
		return nil, fmt.Errorf("authorize user list: %w", err)
	}

	if !allowed.Allowed {
		return nil, apperror.Default(apperror.CodePermissionDenied)
	}

	users, err := s.store.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	return users, nil
}

func (s *Service) GrantGlobalPermission(ctx context.Context, actorID, userID string, permission domain.GlobalPermission) ([]domain.Notification, error) {
	allowed, err := s.authorizer.AuthorizeGlobal(ctx, actorID, domain.GlobalPermissionPermissionManage)
	if err != nil {
		return nil, fmt.Errorf("authorize global permission grant: %w", err)
	}

	if !allowed.Allowed {
		return nil, apperror.Default(apperror.CodePermissionDenied)
	}

	changed, err := s.store.GrantGlobalPermission(ctx, userID, permission, actorID)
	if err != nil {
		return nil, fmt.Errorf("grant global permission: %w", err)
	}
	if !changed {
		return nil, nil
	}

	notifications, buildErr := s.notifier.Build(ctx, domain.PermissionAssigned{
		ActorID:      actorID,
		SubjectID:    userID,
		TargetUserID: userID,
		Permission:   string(permission),
	})
	if buildErr != nil {
		s.log.ErrorContext(ctx, "build notification notifications failed", "event", domain.NotificationEventPermissionAssigned, "error", buildErr)
		notifications = nil
	}

	return notifications, nil
}

func (s *Service) RevokeGlobalPermission(ctx context.Context, actorID, userID string, permission domain.GlobalPermission) error {
	allowed, err := s.authorizer.AuthorizeGlobal(ctx, actorID, domain.GlobalPermissionPermissionManage)
	if err != nil {
		return fmt.Errorf("authorize global permission revoke: %w", err)
	}

	if !allowed.Allowed {
		return apperror.Default(apperror.CodePermissionDenied)
	}

	err = s.store.RevokeGlobalPermission(ctx, userID, permission)
	if err != nil {
		return fmt.Errorf("revoke global permission: %w", err)
	}

	return nil
}

func (s *Service) AssignGlobalRole(ctx context.Context, actorID, userID, role string) ([]domain.Notification, error) {
	allowed, err := s.authorizer.AuthorizeGlobal(ctx, actorID, domain.GlobalPermissionAdminManage)
	if err != nil {
		return nil, fmt.Errorf("authorize global role assignment: %w", err)
	}
	if !allowed.Allowed {
		return nil, apperror.Default(apperror.CodePermissionDenied)
	}

	changed, err := s.store.AssignGlobalRole(ctx, userID, actorID, role)
	if err != nil {
		return nil, fmt.Errorf("assign global role: %w", err)
	}
	if !changed {
		return nil, nil
	}

	notifications, buildErr := s.notifier.Build(ctx, domain.RoleAssigned{
		ActorID:      actorID,
		SubjectID:    userID,
		TargetUserID: userID,
		Role:         role,
	})
	if buildErr != nil {
		s.log.ErrorContext(ctx, "build notification notifications failed", "event", domain.NotificationEventRoleAssigned, "error", buildErr)
		notifications = nil
	}

	return notifications, nil
}

func (s *Service) RemoveGlobalRole(ctx context.Context, actorID, userID, role string) error {
	// the only global role as of now is ADMIN
	allowed, err := s.authorizer.AuthorizeGlobal(ctx, actorID, domain.GlobalPermissionAdminManage)
	if err != nil {
		return fmt.Errorf("authorize global role removal: %w", err)
	}
	if !allowed.Allowed {
		return apperror.Default(apperror.CodePermissionDenied)
	}

	err = s.store.RemoveGlobalRole(ctx, userID, role)
	if err != nil {
		return fmt.Errorf("remove global role: %w", err)
	}

	return nil
}

func (s *Service) BlockUser(ctx context.Context, actorID, userID, reason string) error {
	allowed, err := s.authorizer.AuthorizeGlobal(ctx, actorID, domain.GlobalPermissionUserBlock)
	if err != nil {
		return fmt.Errorf("authorize user blocking: %w", err)
	}
	if !allowed.Allowed {
		return apperror.Default(apperror.CodePermissionDenied)
	}

	err = s.store.BlockUser(ctx, actorID, userID, reason)
	if err != nil {
		return fmt.Errorf("block user: %w", err)
	}

	return nil
}

func (s *Service) UnblockUser(ctx context.Context, actorID, userID string) error {
	allowed, err := s.authorizer.AuthorizeGlobal(ctx, actorID, domain.GlobalPermissionUserBlock)
	if err != nil {
		return fmt.Errorf("authorize user unblocking: %w", err)
	}
	if !allowed.Allowed {
		return apperror.Default(apperror.CodePermissionDenied)
	}

	err = s.store.UnblockUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("unblock user: %w", err)
	}

	return nil
}

func (s *Service) Create(ctx context.Context, claims domain.UserClaims) (domain.User, error) {
	user, err := s.store.CreateUser(ctx, claims)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
