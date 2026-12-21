package common

import (
	"fmt"
	"net/url"
	"strings"
)

type MenuItem struct {
	Name     string     `yaml:"name"`
	Icon     string     `yaml:"icon,omitempty"`
	URL      string     `yaml:"url,omitempty"`
	Action   string     `yaml:"action,omitempty"`
	Children []MenuItem `yaml:"children,omitempty"`
}

type MainMenu []MenuItem

func (m *MainMenu) Validate() error {
	if m == nil {
		return nil
	}

	return validateMenu(*m, "components.orchestrator.main_menu")
}

func validateMenu(items []MenuItem, path string) error {
	for index, item := range items {
		itemPath := fmt.Sprintf("%s[%d]", path, index)
		if strings.TrimSpace(item.Name) == "" {
			return fmt.Errorf("%s.name is required", itemPath)
		}

		switch {
		case item.URL != "" && item.Action == "" && item.Children == nil:
			link, err := url.Parse(item.URL)
			if err != nil || strings.TrimSpace(item.URL) != item.URL || strings.Contains(item.URL, `\`) {
				return fmt.Errorf("%s.url must be an HTTP(S) URL without credentials or a relative path", itemPath)
			}

			if link.IsAbs() {
				if (link.Scheme != "https" && link.Scheme != "http") || link.Hostname() == "" || link.User != nil {
					return fmt.Errorf("%s.url must be an HTTP(S) URL without credentials", itemPath)
				}
			} else if strings.HasPrefix(item.URL, "//") || link.Path == "" {
				return fmt.Errorf("%s.url must be a relative path without an authority", itemPath)
			}

		case item.Action != "" && item.URL == "" && item.Children == nil:
			switch item.Action {
			case "feedback", "startGuidedTour", "videoguide", "shareUrl", "stats", "resetall":
			default:
				return fmt.Errorf("%s.action is not a supported menu action", itemPath)
			}

		case len(item.Children) > 0 && item.URL == "" && item.Action == "":
			if err := validateMenu(item.Children, itemPath+".children"); err != nil {
				return err
			}

		default:
			return fmt.Errorf("%s must define exactly one of url, action, or nonempty children", itemPath)
		}
	}

	return nil
}
