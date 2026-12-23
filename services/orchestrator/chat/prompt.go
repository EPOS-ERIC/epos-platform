package chat

import (
	_ "embed"
	"fmt"
	"strings"
	"text/template"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/docs"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	"go.yaml.in/yaml/v3"
)

//go:embed backoffice_prompt.md
var backofficePromptTemplate string

//go:embed backoffice_docs.md
var backofficeDocs string

//go:generate go run ./internal/generate_docs

type backofficePrompts struct {
	drafts  map[domain.ResourceType]string
	version string
}

func makeBackofficePrompts() (backofficePrompts, error) {
	promptTemplate, err := template.New("backoffice_prompt.md").Parse(backofficePromptTemplate)
	if err != nil {
		return backofficePrompts{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("parse Backoffice prompt template: %w", err))
	}

	version, err := renderBackofficePrompt(promptTemplate, "", "")
	if err != nil {
		return backofficePrompts{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("render stored version prompt: %w", err))
	}

	var spec struct {
		Components struct {
			Schemas map[string]any `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(docs.GetSpec(), &spec); err != nil {
		return backofficePrompts{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("decode draft schemas from OpenAPI: %w", err))
	}

	drafts := make(map[domain.ResourceType]string, 3)
	for resourceType, root := range map[domain.ResourceType]string{
		domain.ResourceTypeDataset:             "ReplaceDatasetDraftRequest",
		domain.ResourceTypeSoftwareApplication: "ReplaceSoftwareApplicationDraftRequest",
		domain.ResourceTypeSoftwareSourceCode:  "ReplaceSoftwareSourceCodeDraftRequest",
	} {
		schemas := make(map[string]any)
		if err := collectSchema(root, spec.Components.Schemas, schemas); err != nil {
			return backofficePrompts{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("build prompt for %s: %w", resourceType, err))
		}

		subset := map[string]any{"components": map[string]any{"schemas": schemas}}
		encoded, err := yaml.Marshal(subset)
		if err != nil {
			return backofficePrompts{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("encode draft schemas for %s: %w", resourceType, err))
		}

		prompt, err := renderBackofficePrompt(promptTemplate, root, string(encoded))
		if err != nil {
			return backofficePrompts{}, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("render draft prompt for %s: %w", resourceType, err))
		}

		drafts[resourceType] = prompt
	}

	return backofficePrompts{drafts: drafts, version: version}, nil
}

func renderBackofficePrompt(tmpl *template.Template, rootSchema, schemaYAML string) (string, error) {
	var prompt strings.Builder
	if err := tmpl.Execute(&prompt, struct {
		BackofficeDocs string
		RootSchema     string
		SchemaYAML     string
	}{
		BackofficeDocs: backofficeDocs,
		RootSchema:     rootSchema,
		SchemaYAML:     schemaYAML,
	}); err != nil {
		return "", err
	}

	return prompt.String(), nil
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
