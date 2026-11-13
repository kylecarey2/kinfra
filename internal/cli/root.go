package cli

import (
	"fmt"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "kinfra",
		Short: "A Git to Docker Compose deployment tool",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Hello from Kinfra, the simplest deployment tool!")

			// testing configuration stuff
			cfg, err := config.ReadConfig()
			if err != nil {
				return err
			}

			app, err := config.ReadAppConfig("kinfra.yaml")
			if err != nil {
				return err
			}

			app.URL = "github.com/kylecarey2/kc-api"
			app.Owner = "kylecarey2"
			app.RepoName = "kc-api"

			err = cfg.AddConfig(app)
			if err != nil {
				return err
			}

			err = cfg.WriteConfig()
			if err != nil {
				return err
			}

			return nil
		},
	}

	root.AddCommand(&AddCommand)

	return root
}
