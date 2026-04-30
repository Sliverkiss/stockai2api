package config

import (
	"os"
	"strings"
)

type Config struct {
	Port    string
	APIKeys []string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8267"
	}
	keysStr := os.Getenv("API_KEYS")
	var keys []string
	if keysStr != "" {
		for _, k := range strings.Split(keysStr, ",") {
			if k = strings.TrimSpace(k); k != "" {
				keys = append(keys, k)
			}
		}
	}
	return &Config{Port: port, APIKeys: keys}
}

func (c *Config) ValidateAPIKey(key string) bool {
	if len(c.APIKeys) == 0 {
		return true
	}
	for _, k := range c.APIKeys {
		if k == key {
			return true
		}
	}
	return false
}
