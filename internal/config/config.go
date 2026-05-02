package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig  `yaml:"server"`
	Profiles []ProfileConfig `yaml:"profiles"`
}

type ServerConfig struct {
	Port        int    `yaml:"port"`
	MetricsPath string `yaml:"metrics_path"`
}

type ProfileConfig struct {
	Name          string        `yaml:"name"`
	Description   string        `yaml:"description"`
	Command       string        `yaml:"command"`
	Args          []string      `yaml:"args"`
	MetricName    string        `yaml:"metric_name"`
	MetricType    string        `yaml:"metric_type"`
	Timeout       string        `yaml:"timeout"`
	OutputParsing OutputParsing `yaml:"output_parsing"`
	Labels        map[string]string `yaml:"labels"`
}

type OutputParsing struct {
	Type  string `yaml:"type"` // regex, exit_code, raw
	Regex string `yaml:"regex"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Default values
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 9119
	}
	if cfg.Server.MetricsPath == "" {
		cfg.Server.MetricsPath = "/metrics"
	}

	return &cfg, nil
}
