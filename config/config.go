package config

import (
	"log"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"


)

var Config = koanf.New(".")

var Database DatabaseConfig

// DatabaseConfig holds the configuration for the database
type DatabaseConfig struct {
	Host     string `koanf:"host"`
	Port     string `koanf:"port"`
	DBName   string `koanf:"dbname"`
	SSLMode  string `koanf:"sslmode"`
	Username string `koanf:"DB_USERNAME"`
	Password string `koanf:"DB_PASSWORD"`
}


func LoadConfig() {
	err := Config.Load(file.Provider("./config/config.yaml"), yaml.Parser())
	if err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	if err := Config.Unmarshal("database", &Database); err != nil {
		log.Fatalf("error unmarshalling database config: %v", err)
	}
}



