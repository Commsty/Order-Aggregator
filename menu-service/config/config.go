package config

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

type AppConfiguration struct {
	App struct {
		Env  string `yaml:"env"`
		Port int    `yaml:"-"`
	} `yaml:"app"`
	Postgres struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"-"`
		Name     string `yaml:"name"`
		User     string `yaml:"user"`
		Password string `yaml:"-"`
		SSLMode  string `yaml:"ssl_mode"`
	} `yaml:"postgres"`
	S3 struct {
		Protocol    string `yaml:"protocol"`
		Region      string `yaml:"region"`
		PrivateHost string `yaml:"private_host"`
		PrivatePort int    `yaml:"-"`
		PublicHost  string `yaml:"public_host"`
		PublicPort  int    `yaml:"-"`
		User        string `yaml:"user"`
		Password    string `yaml:"-"`
	} `yaml:"s3"`
}

func MustLoad() *AppConfiguration {

	cfg, err := loadConfig()
	if err != nil {
		panic(err)
	}

	return cfg
}

func loadConfig() (*AppConfiguration, error) {
	configPath := os.Getenv("CONFIG_PATH")

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg AppConfiguration
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	cfg.App.Port, err = strconv.Atoi(os.Getenv("MENU_SERVICE_PUBLIC_PORT"))
	if err != nil || cfg.App.Port == 0 {
		return nil, fmt.Errorf("MENU_SERVICE_PUBLIC_PORT is not set in env vars")
	}

	cfg.Postgres.Password = os.Getenv("DB_PASSWORD")
	if cfg.Postgres.Password == "" {
		return nil, fmt.Errorf("DB_PASSWORD is not set in env vars")
	}
	cfg.Postgres.Port, err = strconv.Atoi(os.Getenv("DB_PRIVATE_PORT"))
	if err != nil || cfg.Postgres.Port == 0 {
		return nil, fmt.Errorf("DB_PRIVATE_PORT is not set in env vars")
	}

	cfg.S3.Password = os.Getenv("BINARY_PASSWORD")
	if cfg.S3.Password == "" {
		return nil, fmt.Errorf("BINARY_PASSWORD is not set in env vars")
	}
	cfg.S3.PrivatePort, err = strconv.Atoi(os.Getenv("BINARY_DOWNLOAD_PORT"))
	if err != nil || cfg.S3.PrivatePort == 0 {
		return nil, fmt.Errorf("BINARY_DOWNLOAD_PORT is not set in env vars")
	}
	cfg.S3.PublicPort = cfg.S3.PrivatePort

	return &cfg, nil
}
