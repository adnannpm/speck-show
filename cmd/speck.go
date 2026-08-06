/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"spek/internal/checker"

	"github.com/spf13/cobra"
)

// speckCmd represents the speck command
var speckCmd = &cobra.Command{
	Use:   "speck",
	Short: "Print a quick snapshot of your system specs and temperatures",
	Long:  `Prints a quick overview of your system hardware—CPU, RAM, disk, OS, and live temperatures—directly in your terminal.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := checker.Spek()
		if err != nil {
			return fmt.Errorf("failed to gather system specs: %w", err)
		}

		fmt.Println("=== System Specifications ===")
		fmt.Printf("OS             : %s\n", data.OS)
		fmt.Printf("Hostname       : %s\n", data.Hostname)
		fmt.Printf("Kernel         : %s\n", data.Kernel)
		fmt.Printf("Uptime         : %s\n", data.Uptime)
		fmt.Printf("Shell          : %s\n", data.Shell)
		fmt.Println()
		fmt.Println("=== CPU & Temperatures ===")
		fmt.Printf("CPU            : %s\n", data.CPU)
		fmt.Printf("Cores          : %d Physical / %d Logical\n", data.PhysicalCores, data.LogicalCores)
		fmt.Printf("CPU Usage      : %.1f%%\n", data.CPUUsage)
		if data.CPUTemperature > 0 {
			fmt.Printf("CPU Temp       : %.1f°C\n", data.CPUTemperature)
		} else {
			fmt.Println("CPU Temp       : N/A")
		}
		if len(data.Temperatures) > 0 {
			fmt.Println("Sensors        :")
			for _, t := range data.Temperatures {
				fmt.Printf("  - %-25s: %.1f°C\n", t.SensorKey, t.Temperature)
			}
		}
		fmt.Println()
		fmt.Println("=== Memory & Storage ===")
		fmt.Printf("RAM Usage      : %.2f GB / %.2f GB (%.1f%%)\n", data.RAMUsedGB, data.RAMTotalGB, data.RAMPercent)
		fmt.Printf("Swap Usage     : %.2f GB / %.2f GB (%.1f%%)\n", data.SwapUsedGB, data.SwapTotalGB, data.SwapPercent)
		fmt.Printf("Disk Usage (/) : %.2f GB / %.2f GB (%.1f%%)\n", data.DiskUsedGB, data.DiskTotalGB, data.DiskPercent)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(speckCmd)
}
