package cmd

import (
	"errors"
	"fmt"

	"github.com/gabotechs/dep-tree/internal/config"
	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/spf13/cobra"

	"github.com/gabotechs/dep-tree/internal/check"
)

func CheckCmd(cfgF func(targetFiles ...string) (*config.Config, error)) *cobra.Command {
	return &cobra.Command{
		Use:     "check",
		Short:   "Deterministically assert your codebase against the formal architecture spec in .dep-tree.yml",
		GroupID: checkGroupId,
		Args:    cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := cfgF()
			if err != nil {
				return err
			}
			if cfg.Source == "default" {
				return errors.New("when using the `check` subcommand, a .dep-tree.yml file must be provided, you can create one sample .dep-tree.yml file executing `dep-tree config` in your terminal")
			}

			if len(cfg.Check.Entrypoints) == 0 {
				return fmt.Errorf(`config file "%s" has no entrypoints`, cfg.FilePath)
			}
			entrypoints, err := filesFromArgs(cfg.Check.Entrypoints, cfg.Path)
			if err != nil {
				return err
			}
			lang, err := inferLang(entrypoints, cfg)
			if err != nil {
				return err
			}
			cfg.Check.Entrypoints = entrypoints
			parser := language.NewParser(lang)
			applyConfigToParser(parser, cfg)

			warnings, err := check.Check[*language.FileInfo](
				parser,
				&cfg.Check,
				graph.NewStdErrCallbacks[*language.FileInfo](relPathDisplay),
			)
			if len(warnings) > 0 {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Warnings:")
				for _, w := range warnings {
					_, _ = fmt.Fprintln(cmd.ErrOrStderr(), w)
				}
			}
			return err
		},
	}
}
