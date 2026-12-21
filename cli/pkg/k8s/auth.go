package k8s

import (
	"fmt"
	"net/url"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
)

// ManagedAAIToken requests a token from the managed AAI service.
func (env *Env) ManagedAAIToken() (string, error) {
	if !env.Components.AAIService.Enabled {
		return "", fmt.Errorf("managed AAI is not enabled")
	}

	base := (&url.URL{Scheme: env.Protocol, Host: env.Domain}).String()

	var err error
	if env.URLPrefixNamespace {
		base, err = url.JoinPath(base, env.Name)
		if err != nil {
			return "", fmt.Errorf("build AAI URL: %w", err)
		}
	}

	base, err = url.JoinPath(base, "aai")
	if err != nil {
		return "", fmt.Errorf("build AAI URL: %w", err)
	}

	admin := env.Components.AAIService

	return common.RequestManagedToken(base, admin.Email, admin.Password)
}
