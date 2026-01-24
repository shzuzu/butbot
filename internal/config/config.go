package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type APIKeys struct {
	API string `yaml:"API"`
}

func ReadConfig() *APIKeys {
	var cfg APIKeys

	err := cleanenv.ReadConfig("config.yaml", &cfg)
	if err != nil {
		log.Fatalf("Config err: %v", err)
	}

	return &cfg
}
