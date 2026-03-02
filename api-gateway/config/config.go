package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type AppConfiguration struct {
	App struct {
		Env     string `yaml:"env"`
		Port    int    `yaml:"-"`
		Timeout struct {
			Default time.Duration `yaml:"default"`
			Minimal time.Duration `yaml:"minimal"`
			Buffer  time.Duration `yaml:"buffer"`
		} `yaml:"timeout"`
	} `yaml:"app"`
	Clients struct {
		MenuClient struct {
			Host string `yaml:"host"`
			Port int    `yaml:"-"`
		} `yaml:"menu_client"`
		OrderClient struct {
			Host string `yaml:"host"`
			Port int    `yaml:"-"`
		} `yaml:"order_client"`
	} `yaml:"clients"`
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

	cfg.App.Port, err = strconv.Atoi(os.Getenv("API_GATEWAY_PORT"))
	if err != nil || cfg.App.Port == 0 {
		return nil, fmt.Errorf("API_GATEWAY_PORT is not set in env vars")
	}

	cfg.Clients.MenuClient.Port, err = strconv.Atoi(os.Getenv("MENU_CLIENT_PORT"))
	if err != nil || cfg.Clients.MenuClient.Port == 0 {
		return nil, fmt.Errorf("MENU_CLIENT_PORT is not set in env vars")
	}

	cfg.Clients.OrderClient.Port, err = strconv.Atoi(os.Getenv("ORDER_CLIENT_PORT"))
	if err != nil || cfg.Clients.OrderClient.Port == 0 {
		return nil, fmt.Errorf("ORDER_CLIENT_PORT is not set in env vars")
	}

	return &cfg, nil
}
