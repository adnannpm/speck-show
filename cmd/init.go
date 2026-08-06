/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"spek/internal/defaults"

	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Set up default configuration files and directories",
	Long:  `Sets up the default config files and directories needed for Spek to run smoothly.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configDir := filepath.Dir(configPath)
		if configDir == "/etc/speck-checker" {
			// Initialize with default configuration\
			configDir = "/etc/ojtguardian/plugins/speck-checker"
		}

		fmt.Printf("Initializing configuration...")

		if err := createDir(configDir, "Config"); err != nil {
			return fmt.Errorf("Failed to initialize config directory: %w", err)
		}

		if err := writeFile(filepath.Join(configDir, "sync.yml"), "sync.yml", defaults.SyncFile); err != nil {
			return fmt.Errorf("Failed to initialize sync file: %w", err)
		}

		fmt.Println("Initializing completed successfully")

		return nil
	},
}

func createDir(path, name string) error {
	if info, err := os.Stat(path); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%s path exists but is not a directory: %s", name, path)
		}
		fmt.Printf("%s directory already exists", name)
		return nil
	}

	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("failed to create %s directory %s: %w", name, path, err)
	}

	fmt.Printf("%s directory created", name)

	return nil
}

func writeFile(path, name, content string) error {
	if _, err := os.Stat(path); err == nil {
		fmt.Printf("%s already exists", name)

		return nil
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to create %s %s: %w", name, path, err)
	}

	fmt.Printf("%s created", name)

	return nil
}

func init() {
	rootCmd.AddCommand(initCmd)
}
