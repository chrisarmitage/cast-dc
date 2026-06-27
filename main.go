package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chrisarmitage/cast-dc/scaffold"
	"github.com/spf13/cobra"
)

//go:embed templates/*
var templateFS embed.FS

var rootCmd = &cobra.Command{
	Use:   "cast-dc <project-name>",
	Short: "Scaffold a new project with a devcontainer",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]
		cfg := scaffold.Config{
			ProjectName: projectName,
		}

		targetDir := filepath.Join(".", projectName)
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return err
		}

		fmt.Printf("Scaffolding project %q\n", projectName)

		return scaffold.Run(templateFS, targetDir, cfg)
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}