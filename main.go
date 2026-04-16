package main

import (
	"log"
	"syscall"

	"git.ghink.net/ghink/PurgeCDNCache/internal/config"
	"git.ghink.net/ghink/PurgeCDNCache/internal/logger"
	"git.ghink.net/ghink/PurgeCDNCache/internal/meta"
	"git.ghink.net/ghink/PurgeCDNCache/internal/platform"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     meta.Name,
	Version: meta.VersionText,
}

var configPath string
var debug bool

func InitArgs() {
	rootCmd.Flags().StringVarP(
		&configPath, "config", "c", "config.yaml", "Custom configuration file",
	)
	rootCmd.Flags().BoolVarP(&debug, "debug", "d", false, "Enable debug mode")
}

func main() {
	// Init args
	InitArgs()

	// Run main program
	if err := rootCmd.Execute(); err != nil {
		log.Fatal("failed parse args", err)
	}

	// Load static config
	config.Load(configPath, debug)

	// Init logger
	logger.InitLogger()
	defer func() { _ = logger.L.Sync() }()

	// Init SDKs
	platform.InitPlatforms()

	// Run tasks
	if ok := platform.Purge(); !ok {
		logger.L.Warn("some purge failed")
		syscall.Exit(1)
	}

	logger.L.Info("all purge success")
}
