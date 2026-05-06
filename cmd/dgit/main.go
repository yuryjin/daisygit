package main

import (
	"fmt"
	"os"
	"sort"

	"github.com/spf13/cobra"

	"github.com/aquinas1776/daisygit/internal/hooks"
	"github.com/aquinas1776/daisygit/internal/repo"
)

func main() {
	root := &cobra.Command{
		Use:   "dgit",
		Short: "daisygit — git hook manager",
	}
	root.AddCommand(addCmd(), removeCmd(), listCmd(), showCmd())
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func newManager() (*hooks.Manager, error) {
	root, err := repo.Root()
	if err != nil {
		return nil, err
	}
	return hooks.NewManager(repo.ConfigDir(root), repo.HooksDir(root)), nil
}

func addCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add <hook> <command>",
		Short: "Add a command to a git hook",
		Example: `  dgit add pre-commit "go test ./..."
  dgit add pre-commit "go vet ./..."
  dgit add commit-msg "scripts/check-msg.sh"`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := newManager()
			if err != nil {
				return err
			}
			if err := m.Add(args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("added to %s: %s\n", args[0], args[1])
			return nil
		},
	}
}

func removeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <hook> [command]",
		Short: "Remove a hook entirely, or a single command from it",
		Example: `  dgit remove pre-commit "go vet ./..."
  dgit remove pre-commit`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := newManager()
			if err != nil {
				return err
			}
			command := ""
			if len(args) == 2 {
				command = args[1]
			}
			if err := m.Remove(args[0], command); err != nil {
				return err
			}
			if command == "" {
				fmt.Printf("removed hook: %s\n", args[0])
			} else {
				fmt.Printf("removed from %s: %s\n", args[0], command)
			}
			return nil
		},
	}
}

func listCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all configured hooks and their commands",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := newManager()
			if err != nil {
				return err
			}
			all, err := m.List()
			if err != nil {
				return err
			}
			if len(all) == 0 {
				fmt.Println("no hooks configured")
				return nil
			}
			names := make([]string, 0, len(all))
			for name := range all {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				fmt.Printf("%s:\n", name)
				for _, s := range all[name].Steps {
					fmt.Printf("  - %s\n", s.Run)
				}
			}
			return nil
		},
	}
}

func showCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <hook>",
		Short: "Show commands configured for a specific hook",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := newManager()
			if err != nil {
				return err
			}
			cfg, err := m.Show(args[0])
			if err != nil {
				return err
			}
			if len(cfg.Steps) == 0 {
				fmt.Printf("no steps configured in %s\n", args[0])
				return nil
			}
			for _, s := range cfg.Steps {
				fmt.Printf("  - %s\n", s.Run)
			}
			return nil
		},
	}
}
