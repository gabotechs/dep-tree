package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/gabotechs/dep-tree/internal/config"
)

func ConfigCmd(_ func(targetFiles ...string) (*config.Config, error)) *cobra.Command {
	return &cobra.Command{
		Use:     "config",
		Short:   "Generates a starter .dep-tree.yml formal architecture spec if one does not already exist",
		Args:    cobra.ExactArgs(0),
		Aliases: []string{"init"},
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, path := range config.DefaultConfigPaths {
				if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
					if err != nil {
						return err
					}
					return fmt.Errorf("cannot generate config file, as one already exists in %s", path)
				}
			}
			return os.WriteFile(config.DefaultConfigPaths[0], []byte(config.SampleConfig), 0o600)
		},
	}
}
