package config

import (
	"log"

	"github.com/spf13/viper"
)

var config Config
var debug bool

// staticConfig is constructor of static config
func staticConfig(configPath string) *viper.Viper {
	// Init viper
	cfg := viper.New()

	// Set config path
	cfg.SetConfigType("yaml")
	cfg.SetConfigFile(configPath)

	// Read the config file
	if err := cfg.ReadInConfig(); err != nil {
		log.Fatal("Failed to read config", err)
	}

	// Unmarshal config
	if err := cfg.Unmarshal(&config); err != nil {
		log.Fatal("Failed to unmarshal config", err)
	}

	return cfg
}

// Load loads static config
func Load(configPath string, debugState bool) {
	debug = debugState
	staticConfig(configPath)
}

// Get returns static config
func Get() Config {
	return config
}

// Debug returns debug status
func Debug() bool {
	return debug
}
