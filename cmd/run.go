/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>

*/
package cmd

import (
	"fmt"
	"spek/internal/api"

	"github.com/spf13/cobra"
)

var (
	enableAPI 	bool
	apiBind		string
	apiPort		string
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var apiServer *api.Server
		if enableAPI {
			fmt.Printf("Starting API server on %s:%s\n", apiBind, apiPort)
			apiServer = api.NewServer(api.ServerConfig{
				Bind: apiBind,
				Port: apiPort,
			})

			if err := apiServer.Start(); err != nil {
				cmd.PrintErrf("Error starting API server: %v\n", err)
			}
		}else{
			fmt.Println("API server disabled. Use --api to enable.")
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(runCmd)

	runCmd.Flags().BoolVar(&enableAPI, "api", false, "Enable API server")
	runCmd.Flags().StringVar(&apiPort, "api-port", "5005", "API server port")
	runCmd.Flags().StringVar(&apiBind, "api-bind", "127.0.0.1", "API server bind address")
}
