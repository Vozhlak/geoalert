package main

import (
	"fmt"
	"os"

	"github.com/Vozhlak/geoalert/internal/app"
	"github.com/Vozhlak/geoalert/internal/config"
	"github.com/spf13/cobra"
)

var (
	configPath string
	version    = "dev"
	commit     = "none"
	date       = "unknown"
)

// execute — основная функция запуска
func execute() {
	rootCmd := &cobra.Command{
		Use:     "geoalert",
		Short:   "GeoAlert - location-based alerting service",
		Version: fmt.Sprintf("%s (commit: %s, date: %s)", version, commit, date),
		RunE:    run,
	}

	rootCmd.Flags().StringVarP(&configPath, "config", "c", "", "path to config file")
	rootCmd.Flags().String("log-level", "info", "log level (debug, info, warn, error)")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config load error: %w", err)
	}

	myApp, err := app.New(cfg)
	if err != nil {
		return fmt.Errorf("app create error: %w", err)
	}

	return myApp.Run()
}
