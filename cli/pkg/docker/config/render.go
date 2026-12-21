package config

import (
	"bytes"
	"embed"
	"fmt"
	"strings"
	"text/template"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
	"gopkg.in/yaml.v3"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

// Render renders docker-compose and .env templates from the current configuration.
func (e *EnvConfig) Render() (map[string]string, error) {
	tmpl, err := template.New("").Funcs(template.FuncMap{
		"menuYAML": func(menu *common.MainMenu) (string, error) {
			data, err := yaml.Marshal(map[string]*common.MainMenu{"main_menu": menu})
			if err != nil {
				return "", err
			}
			return strings.NewReplacer("\n", "\n      ", "$", "$$").Replace(strings.TrimSuffix(string(data), "\n")), nil
		},
		"yamlString": func(value string) string {
			return fmt.Sprintf("%q", strings.ReplaceAll(value, "$", "$$"))
		},
		"env": func(value string) string {
			return "'" + strings.ReplaceAll(value, "'", "\\'") + "'"
		},
	}).ParseFS(templateFS, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("error parsing template: %w", err)
	}

	results := map[string]string{}
	var compose bytes.Buffer
	var env bytes.Buffer

	err = tmpl.ExecuteTemplate(&compose, "docker-compose.yaml.tmpl", e)
	if err != nil {
		return nil, fmt.Errorf("error executing template: %w", err)
	}

	err = tmpl.ExecuteTemplate(&env, ".env.tmpl", e)
	if err != nil {
		return nil, fmt.Errorf("error executing template: %w", err)
	}

	results["docker-compose.yaml"] = compose.String()
	results[".env"] = env.String()

	return results, nil
}
