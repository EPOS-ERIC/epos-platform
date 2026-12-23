package chat

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/docs"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"go.yaml.in/yaml/v3"
)

//go:embed draft_instructions.md
var draftInstructions string

// makeDraftPrompts builds one system prompt per resource type from the shared
// editing instructions and the draft request schema and its references in the OpenAPI spec.
func makeDraftPrompts() (map[domain.ResourceType]string, error) {
	var spec struct {
		Components struct {
			Schemas map[string]any `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(docs.GetSpec(), &spec); err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("decode draft schemas from OpenAPI: %w", err))
	}

	prompts := make(map[domain.ResourceType]string, 3)
	for resourceType, root := range map[domain.ResourceType]string{
		domain.ResourceTypeDataset:             "ReplaceDatasetDraftRequest",
		domain.ResourceTypeSoftwareApplication: "ReplaceSoftwareApplicationDraftRequest",
		domain.ResourceTypeSoftwareSourceCode:  "ReplaceSoftwareSourceCodeDraftRequest",
	} {
		schemas := make(map[string]any)
		if err := collectSchema(root, spec.Components.Schemas, schemas); err != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("build prompt for %s: %w", resourceType, err))
		}

		subset := map[string]any{"components": map[string]any{"schemas": schemas}}
		encoded, err := yaml.Marshal(subset)
		if err != nil {
			return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode draft schemas for %s: %w", resourceType, err))
		}

		prompts[resourceType] = draftInstructions + "\nRoot schema: " + root + "\n\n" + string(encoded)
	}

	return prompts, nil
}

func collectSchema(name string, all, selected map[string]any) error {
	if _, ok := selected[name]; ok {
		return nil
	}
	schema, ok := all[name]
	if !ok {
		return fmt.Errorf("missing OpenAPI schema %q", name)
	}
	selected[name] = schema
	return collectSchemaReferences(schema, all, selected)
}

func collectSchemaReferences(value any, all, selected map[string]any) error {
	switch value := value.(type) {
	case map[string]any:
		if ref, ok := value["$ref"].(string); ok {
			name, ok := strings.CutPrefix(ref, "#/components/schemas/")
			if !ok {
				return fmt.Errorf("unsupported OpenAPI schema reference %q", ref)
			}
			if err := collectSchema(name, all, selected); err != nil {
				return err
			}
		}
		for _, child := range value {
			if err := collectSchemaReferences(child, all, selected); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range value {
			if err := collectSchemaReferences(child, all, selected); err != nil {
				return err
			}
		}
	}
	return nil
}
