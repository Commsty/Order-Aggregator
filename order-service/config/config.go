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
	Postgres *PostgresConfiguration `yaml:"postgres"`
	Redis    *RedisConfiguration    `yaml:"redis"`
	Clients  struct {
		MenuClient struct {
			Host string `yaml:"host"`
			Port int    `yaml:"-"`
		} `yaml:"menu_client"`
	} `yaml:"clients"`
}

type PostgresConfiguration struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"-"`
	Name     string `yaml:"name"`
	User     string `yaml:"user"`
	Password string `yaml:"-"`
	SSLMode  string `yaml:"ssl_mode"`
}

type RedisConfiguration struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"-"`
	DB       int    `yaml:"db"`
	Password string `yaml:"-"`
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

	cfg.App.Port, err = strconv.Atoi(os.Getenv("ORDER_SERVICE_PORT"))
	if err != nil || cfg.App.Port == 0 {
		return nil, fmt.Errorf("ORDER_SERVICE_PORT is not set in env vars")
	}

	cfg.Postgres.Password = os.Getenv("DB_PASSWORD")
	if cfg.Postgres.Password == "" {
		return nil, fmt.Errorf("DB_PASSWORD is not set in env vars")
	}
	cfg.Postgres.Port, err = strconv.Atoi(os.Getenv("DB_PRIVATE_PORT"))
	if err != nil || cfg.Postgres.Port == 0 {
		return nil, fmt.Errorf("DB_PRIVATE_PORT is not set in env vars")
	}

	cfg.Redis.Password = os.Getenv("REDIS_PASSWORD")
	if cfg.Redis.Password == "" {
		return nil, fmt.Errorf("REDIS_PASSWORD is not set in env vars")
	}
	cfg.Redis.Port, err = strconv.Atoi(os.Getenv("REDIS_PORT"))
	if err != nil || cfg.Redis.Port == 0 {
		return nil, fmt.Errorf("REDIS_PORT is not set in env vars")
	}

	cfg.Clients.MenuClient.Port, err = strconv.Atoi(os.Getenv("MENU_CLIENT_PORT"))
	if err != nil || cfg.Clients.MenuClient.Port == 0 {
		return nil, fmt.Errorf("MENU_CLIENT_PORT is not set in env vars")
	}

	return &cfg, nil
}
