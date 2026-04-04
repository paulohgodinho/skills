package main

import (
	"fmt"

	"github.com/paulohgodinho/skills/installer/src/skill"
	"github.com/spf13/cobra"
)

var skillCmd = &cobra.Command{
	Use:   "skill",
	Short: "Manage skills",
}

var skillListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available skills",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		skills, err := skill.Discover()
		if err != nil {
			return err
		}
		for _, s := range skills {
			fmt.Fprintf(cmd.OutOrStdout(), "%s / %s\n", s.Category, s.Name)
		}
		return nil
	},
}

func init() {
	skillCmd.AddCommand(skillListCmd)
	rootCmd.AddCommand(skillCmd)
}
