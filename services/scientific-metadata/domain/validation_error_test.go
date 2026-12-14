package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/google/uuid"
)

func TestNewDatasetInputReturnsFirstFieldFailure(t *testing.T) {
	concept := ConceptInput{Name: "  test  "}
	if err := concept.Normalize(); err != nil || concept.Name != "test" {
		t.Fatalf("normalized concept = %+v, error = %v", concept, err)
	}
	concept.Name = " "
	if err := concept.Normalize(); !apperror.IsCode(err, apperror.CodeValidationFailed) {
		t.Fatalf("blank concept error = %v, want validation_failed", err)
	}

	input := DatasetInput{
		Title:       " ",
		Description: "description",
	}
	err := input.Normalize()
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %T, want *apperror.AppError", err)
	}
	if appErr.Code != apperror.CodeValidationFailed || appErr.Target != "title" {
		t.Fatalf("AppError = %+v", appErr)
	}
	if !apperror.IsCode(err, apperror.CodeValidationFailed) {
		t.Fatal("validation error has wrong application code")
	}
}

func TestDatasetInputSourceDates(t *testing.T) {
	early := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	late := early.Add(time.Hour)
	tests := []struct {
		name    string
		created *time.Time
		updated *time.Time
		invalid bool
	}{
		{name: "earlier", created: &early, updated: &late},
		{name: "equal", created: &early, updated: &early},
		{name: "later", created: &late, updated: &early, invalid: true},
		{name: "missing created", updated: &early},
		{name: "missing updated", created: &early},
		{name: "both missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := DatasetInput{
				Title:         "title",
				Description:   "description",
				SourceCreated: tt.created,
				SourceUpdated: tt.updated,
			}
			for _, draft := range []bool{false, true} {
				var err error
				target := "updated"
				if draft {
					value := DatasetDraftInput{Revision: 1, Metadata: input}
					err = value.Normalize()
					target = "metadata.updated"
				} else {
					err = input.Normalize()
				}
				if !tt.invalid {
					if err != nil {
						t.Fatalf("draft = %v: unexpected error: %v", draft, err)
					}
					continue
				}
				appErr, ok := errors.AsType[*apperror.AppError](err)
				if !ok || appErr.Code != apperror.CodeValidationFailed || appErr.Target != target {
					t.Fatalf("draft = %v: error = %v, want validation_failed target %s", draft, err, target)
				}
			}
		})
	}
}

func TestValidateUUIDListFieldTargetsFirstRepeatedValue(t *testing.T) {
	id := uuid.New()
	err := validateUUIDListField([]uuid.UUID{id, id}, "categories", "Category")
	appErr, ok := errors.AsType[*apperror.AppError](err)
	if !ok || appErr.Code != apperror.CodeValidationFailed || appErr.Target != "categories[1]" {
		t.Fatalf("error = %+v, want validation_failed target categories[1]", err)
	}
}

func TestNewGroupKeepsPersistedValidationInternal(t *testing.T) {
	group := Group{ID: uuid.New(), Name: "name"}
	err := group.Normalize()
	if appErr, ok := errors.AsType[*apperror.AppError](err); !ok || appErr.Code != apperror.CodeInternal {
		t.Fatalf("error = %v, want internal", err)
	}
	candidate := DiscoveryCandidate{
		Type: Dataset, ResourceID: uuid.New(), VersionID: uuid.New(), GroupID: uuid.New(),
		Name: "dataset", Status: Published,
	}
	if err := candidate.Normalize(); !apperror.IsCode(err, apperror.CodeInternal) {
		t.Fatalf("missing persisted concept ID error = %v, want internal", err)
	}
	organizations := []OrganizationMetadata{{ID: uuid.New(), Name: "  Provider  "}}
	if err := validateOrganizations(organizations, "provider"); err != nil {
		t.Fatalf("normalize persisted organization: %v", err)
	}
	if organizations[0].Name != "Provider" {
		t.Fatalf("persisted organization name = %q, want Provider", organizations[0].Name)
	}
}
