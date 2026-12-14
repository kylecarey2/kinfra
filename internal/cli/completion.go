package cli

import (
	"strings"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/spf13/cobra"
)

func completeAppNames(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	// get app names and return the matching names
	cfg, err := config.ReadConfig()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp | cobra.ShellCompDirectiveError
	}

	var names []string
	for _, app := range cfg.Apps {
		if strings.HasPrefix(app.Name, toComplete) {
			names = append(names, app.Name)
		}
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}
