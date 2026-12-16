package docker

import (
	"fmt"
	"log"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
	"github.com/EPOS-ERIC/epos-platform/cli/db"
	"github.com/EPOS-ERIC/epos-platform/cli/display"
	"github.com/EPOS-ERIC/epos-platform/cli/pkg/docker/config"
	"github.com/EPOS-ERIC/epos-platform/cli/validate"
)

// DeployOpts defines inputs for Deploy.
type DeployOpts struct {
	// Pull images before deploying
	PullImages bool
	// Environment configuration (required)
	Config *config.EnvConfig
}

// Deploy creates and starts a Docker-based EPOS environment and persists it in the local store.
func Deploy(opts DeployOpts) (*Env, error) {
	if err := opts.Validate(); err != nil {
		return nil, fmt.Errorf("invalid deploy parameters: %w", err)
	}

	display.Debug("ensuring ports are free")

	if err := opts.Config.EnsurePortsFree(); err != nil {
		return nil, fmt.Errorf("failed to ensure ports are free: %w", err)
	}

	display.Step("Deploying environment: %s", opts.Config.Name)

	if !opts.PullImages {
		updates, err := opts.Config.CheckForUpdates()
		if err != nil {
			log.Printf("error checking for updates: %v", err)
		}
		display.ImageUpdatesAvailable(updates, opts.Config.Name)
	}

	handleFailure := func(msg string, mainErr error) (*Env, error) {
		err := fmt.Errorf(msg, mainErr)
		return nil, &common.RecoveryError{
			Err:    err,
			Action: "Delete failed deployment",
			Run: func() error {
				if err := downStack(opts.Config, false); err != nil {
					return err
				}
				return db.DeleteDocker(opts.Config.Name)
			},
		}
	}

	display.Debug("preparing images before stack deployment")

	if err := syncEnvImages(opts.Config, opts.PullImages); err != nil {
		display.Error("Preparing Docker images failed: %v", err)
		return nil, fmt.Errorf("preparing docker images failed: %w", err)
	}

	// save the config before deploying so that we can delete the env if it fails the deploy later
	env, err := upsertEnvConfig(opts.Config)
	if err != nil {
		return nil, fmt.Errorf("failed to persist environment config: %w", err)
	}

	err = deployStack(true, opts.Config)
	if err != nil {
		display.Error("Deploy failed: %v", err)
		return handleFailure("deploy failed: %w", err)
	}

	display.Debug("stack deployed: %s", opts.Config.Name)

	urls, err := opts.Config.BuildEnvURLs()
	if err != nil {
		display.Error("error building urls: %v", err)
		return handleFailure("error building urls: %w", err)
	}

	display.Debug("urls: %+v", urls)

	display.Done("Created environment: %s", opts.Config.Name)

	return env, nil
}

// Validate checks DeployOpts and resolves any required preconditions before deployment.
func (d *DeployOpts) Validate() error {
	display.Debug("pullImages: %v", d.PullImages)

	if d.Config == nil {
		return fmt.Errorf("config is required")
	}

	if err := d.Config.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	if err := validate.Name(d.Config.Name); err != nil {
		return fmt.Errorf("invalid name for environment: %w", err)
	}

	if err := EnsureEnvironmentDoesNotExist(d.Config.Name); err != nil {
		return fmt.Errorf("an environment with the name '%s' already exists: %w", d.Config.Name, err)
	}

	return nil
}
