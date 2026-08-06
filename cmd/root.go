/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"spek/internal/version"
)

var (
	configPath string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "spek",
	Short:   "A lightweight CLI tool to check system specs, hardware metrics, and real-time temperatures",
	Version: version.VERSION,
	Long: `Spek gives you a fast, simple way to inspect your hardware specs and system metrics—like CPU, memory, disk, and temperatures—right from your terminal or via a REST API.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "/etc/speck-checker/sync.yml", "config file)")
}


