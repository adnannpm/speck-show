/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"spek/internal"
	"github.com/spf13/cobra"
)

// speckCmd represents the speck command
var speckCmd = &cobra.Command{
	Use:   "speck",
	Short: "Display detailed system information from the command line",
	Long: `SystemInfo is a lightweight and fast command-line application
written in Go for displaying detailed hardware and operating system
information.

It provides quick access to CPU, memory, storage, operating system,
network, and other system details directly from your terminal without
requiring additional graphical software.`,
	Run: func(cmd *cobra.Command, args []string) {
		internal.Spek()
	},
}

func init() {
	rootCmd.AddCommand(speckCmd)
}
