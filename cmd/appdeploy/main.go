package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "appdeploy",
		Short: "Deploy application to Kubernetes",
	}

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
