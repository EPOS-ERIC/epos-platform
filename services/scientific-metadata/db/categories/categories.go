// Package categories provides PostgreSQL persistence for categories.
package categories

import (
	"context"
	"errors"
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/db/sqlc"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	*sqlc.Queries
}

func New(db *pgxpool.Pool) *Repo {
	return &Repo{Queries: sqlc.New(db)}
}

func (r *Repo) List(ctx context.Context, groupID uuid.UUID, name *string, parentCategoryID *uuid.UUID) ([]domain.Category, error) {
	_, err := r.GetGroupByID(ctx, groupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.Default(apperror.CodeNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("check group: %w", err)
	}

	rows, err := r.ListGroupCategories(ctx, sqlc.ListGroupCategoriesParams{
		GroupID:          groupID,
		Name:             name,
		ParentCategoryID: parentCategoryID,
	})
	if err != nil {
		return nil, fmt.Errorf("list group categories: %w", err)
	}

	result := make([]domain.Category, 0, len(rows))
	for _, row := range rows {
		category, err := toDomainCategory(row)
		if err != nil {
			return nil, fmt.Errorf("construct category %s: %w", row.ID, err)
		}
		result = append(result, category)
	}

	return result, nil
}

func (r *Repo) Get(ctx context.Context, groupID, categoryID uuid.UUID) (domain.Category, error) {
	row, err := r.GetGroupCategory(ctx, sqlc.GetGroupCategoryParams{
		GroupID: groupID,
		ID:      categoryID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Category{}, apperror.Default(apperror.CodeNotFound)
	}
	if err != nil {
		return domain.Category{}, fmt.Errorf("get group category: %w", err)
	}

	category, err := toDomainCategory(row)
	if err != nil {
		return domain.Category{}, fmt.Errorf("construct category %s: %w", row.ID, err)
	}

	return category, nil
}

func (r *Repo) Create(ctx context.Context, groupID uuid.UUID, input domain.CategoryInput) (domain.Category, error) {
	id := uuid.New()
	row, err := r.CreateGroupCategory(ctx, toCreateCategoryParams(id, groupID, input))
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgErr.Code {
			case "23505":
				return domain.Category{}, apperror.Wrap(apperror.CodeConflict, "", fmt.Errorf("insert category: %w", err))
			case "23503":
				return domain.Category{}, apperror.Wrap(apperror.CodeNotFound, "", fmt.Errorf("insert category: %w", err))
			case "P0001":
				return domain.Category{}, apperror.Wrap(apperror.CodeValidationFailed, "", fmt.Errorf("insert category: %w", err))
			}
		}
		return domain.Category{}, fmt.Errorf("insert category: %w", err)
	}

	category, err := toDomainCategory(row)
	if err != nil {
		return domain.Category{}, fmt.Errorf("construct category %s: %w", row.ID, err)
	}

	return category, nil
}

func (r *Repo) Replace(ctx context.Context, groupID, categoryID uuid.UUID, input domain.CategoryInput) (domain.Category, error) {
	row, err := r.ReplaceGroupCategory(ctx, toReplaceCategoryParams(groupID, categoryID, input))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Category{}, apperror.Default(apperror.CodeNotFound)
	}
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgErr.Code {
			case "23505":
				return domain.Category{}, apperror.Wrap(apperror.CodeConflict, "", fmt.Errorf("update category: %w", err))
			case "23503":
				return domain.Category{}, apperror.Wrap(apperror.CodeNotFound, "", fmt.Errorf("update category: %w", err))
			case "23514", "P0001":
				return domain.Category{}, apperror.Wrap(apperror.CodeValidationFailed, "", fmt.Errorf("update category: %w", err))
			}
		}
		return domain.Category{}, fmt.Errorf("update category: %w", err)
	}

	category, err := toDomainCategory(row)
	if err != nil {
		return domain.Category{}, fmt.Errorf("construct category %s: %w", row.ID, err)
	}

	return category, nil
}

func (r *Repo) Delete(ctx context.Context, groupID, categoryID uuid.UUID) error {
	rows, err := r.DeleteGroupCategory(ctx, sqlc.DeleteGroupCategoryParams{
		GroupID: groupID,
		ID:      categoryID,
	})
	if err != nil {
		return fmt.Errorf("delete category row: %w", err)
	}
	if rows == 0 {
		return apperror.Default(apperror.CodeNotFound)
	}

	return nil
}
