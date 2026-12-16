// Package k8s contains the cobra cmd implementation for the k8s management
package k8s

import (
	"fmt"
	"os"

	"github.com/EPOS-ERIC/epos-platform/cli/common"
	"github.com/EPOS-ERIC/epos-platform/cli/display"
	"github.com/EPOS-ERIC/epos-platform/cli/pkg/k8s"
	"github.com/EPOS-ERIC/epos-platform/cli/pkg/k8s/config"

	"github.com/spf13/cobra"
)

var deployRecoverOnFailure bool

var DeployCmd = &cobra.Command{
	Use:   "deploy <env-name>",
	Short: "Deploy a new environment.",
	Long:  "Deploy a new environment. Uses the default configuration unless --config is set",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		cfg, err := loadConfigIfProvided(configFilePath)
		if err != nil {
			display.Error("%v", err)
			os.Exit(1)
		}

		if cfg == nil {
			cfg = config.GetDefaultConfig()
		}

		cfg.Name = name

		env, err := k8s.Deploy(k8s.DeployOpts{
			Context: context,
			Timeout: timeout,
			Config:  cfg,
		})
		if err != nil {
			common.PromptRecovery(err, deployRecoverOnFailure)
			os.Exit(1)
		}

		URLs, err := env.BuildEnvURLs()
		if err != nil {
			display.Error("Failed to build environment URLs: %v", err)
			os.Exit(1)
		}

		display.URLs(URLs.GUIURL, URLs.APIDocsURL, fmt.Sprintf("epos-cli k8s deploy %s", name), URLs.BackofficeURL, URLs.GrafanaURL)
	},
}

func init() {
	DeployCmd.Flags().BoolVar(&deployRecoverOnFailure, "recover-on-failure", false, "Automatically uninstall failed deployment")
	addContextFlag(DeployCmd)
	DeployCmd.Flags().StringVar(&configFilePath, "config", "", "Path to YAML configuration file")
	DeployCmd.Flags().DurationVar(&timeout, "timeout", 0, "Operation timeout (default: 5m)")
}
