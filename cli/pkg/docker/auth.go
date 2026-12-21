package docker

import (
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
)

// ManagedAAIToken requests an access token using the configured managed AAI admin account.
func (env *Env) ManagedAAIToken() (string, error) {
	if !env.Components.AAIService.Enabled {
		return "", fmt.Errorf("managed AAI is not enabled")
	}

	return common.RequestManagedToken(env.AAIAuthRootURL(), env.Components.AAIService.Email, env.Components.AAIService.Password)
}
