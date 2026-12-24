package chat

import (
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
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
	turn    *template.Template
}

// ResourceChatContext identifies the signed-in user and the current resource's owning group.
type ResourceChatContext struct {
	UserGivenName  string
	UserFamilyName string
	UserEmail      string
	GroupID        string
	GroupName      string
}

func makeBackofficePrompts() (backofficePrompts, error) {
	promptTemplate, err := template.New("backoffice_prompt.md").Funcs(template.FuncMap{
		"json": func(value any) (string, error) {
			encoded, err := json.Marshal(value)
			return string(encoded), err
		},
	}).Parse(backofficePromptTemplate)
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

	return backofficePrompts{
		drafts:  drafts,
		version: version,
		turn:    promptTemplate,
	}, nil
}

func renderBackofficePrompt(tmpl *template.Template, rootSchema, schemaYAML string) (string, error) {
	var prompt strings.Builder
	if err := tmpl.ExecuteTemplate(&prompt, "system", struct {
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

// conversation combines the pre-rendered system instructions, history, and current turn.
func (p backofficePrompts) conversation(system, message string, history []Message, resource jsontext.Value, chatContext ResourceChatContext) ([]modelMessage, error) {
	if strings.TrimSpace(message) == "" {
		return nil, apperror.Field("message", "Chat message is required.", nil)
	}

	messages := make([]modelMessage, 0, len(history)+2)
	messages = append(messages, modelMessage{Role: "system", Content: system})
	for i, turn := range history {
		if turn.Role != "user" && turn.Role != "assistant" {
			return nil, apperror.Field(fmt.Sprintf("history[%d].role", i), "Role must be user or assistant.", nil)
		}

		messages = append(messages, modelMessage{Role: turn.Role, Content: turn.Content})
	}

	var currentTurn strings.Builder
	if err := p.turn.ExecuteTemplate(&currentTurn, "currentTurn", struct {
		Context  ResourceChatContext
		Resource jsontext.Value
		Message  string
	}{
		Context:  chatContext,
		Resource: resource,
		Message:  message,
	}); err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "", fmt.Errorf("render Backoffice current turn: %w", err))
	}

	return append(messages, modelMessage{Role: "user", Content: currentTurn.String()}), nil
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
