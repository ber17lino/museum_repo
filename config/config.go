package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	CatalogDatabase  DatabaseConfig    `yaml:"catalog_database"`
	MovementDatabase DatabaseConfig    `yaml:"movement_database"`
	Redis            RedisConfig       `yaml:"redis"`
	Kafka            KafkaConfig       `yaml:"kafka"`
	CatalogService   CatalogClientConf `yaml:"catalog_service"`
	CatalogSettings  CatalogSettings   `yaml:"catalog_settings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type KafkaConfig struct {
	Host                 string `yaml:"host"`
	Port                 int    `yaml:"port"`
	LocationChangedTopic string `yaml:"location_changed_topic"`
}

type CatalogClientConf struct {
	GRPCAddr string `yaml:"grpc_addr"`
}

type CatalogSettings struct {
	MinNameLen int `yaml:"min_name_len"`
	MaxNameLen int `yaml:"max_name_len"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}

	return &cfg, nil
}
