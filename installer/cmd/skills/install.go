package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/paulohgodinho/skills/installer/src/install"
	"github.com/paulohgodinho/skills/installer/src/skill"
	"github.com/paulohgodinho/skills/installer/src/tui"
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Interactively select and install skills",
	Args:  cobra.NoArgs,
	RunE:  runInstall,
}

func init() {
	rootCmd.AddCommand(installCmd)
}

func runInstall(cmd *cobra.Command, args []string) error {
	skills, err := skill.Discover()
	if err != nil {
		return fmt.Errorf("discovering skills: %w", err)
	}
	if len(skills) == 0 {
		return fmt.Errorf("no skills found")
	}

	selected, dest, err := tui.RunSelect(skills)
	if err != nil {
		if errors.Is(err, tui.ErrAborted) {
			return nil
		}
		return fmt.Errorf("selection UI: %w", err)
	}

	result := install.Run(install.Config{
		Skills:      selected,
		Destination: dest,
		Output:      os.Stdout,
	})

	return result.Err()
}
