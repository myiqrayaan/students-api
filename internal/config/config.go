package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Address string `yaml:"address" env:"address"`
}

type Config struct {
	Env         string `yaml:"env" env:"env"`
	StoragePath string `yaml:"storage_path" env:"storage_path"`
	HttpServer  `yaml:"http_server" env:"http_server"`
}

func MustLoad() *Config {
	var configPath string

	configPath = os.Getenv("CONFIG_PATH")
	if configPath == "" {
		flags := flag.String("config", "config/config.yaml", "Config path")
		flag.Parse()

		configPath = *flags
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("Error in finding correct path: %s", &err)
	}
	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("%s", err.Error())
	}

	return &cfg
}
