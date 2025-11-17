package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen        string        `yaml:"listen"`
	ProbeInterval time.Duration `yaml:"probe_interval"`
	ProbeMethod   string        `yaml:"probe_method"`
	ProbeTimeout  time.Duration `yaml:"probe_timeout"`
	Targets       []Target      `yaml:"targets"`
}

type Target struct {
	Host string `yaml:"host"`
	Name string `yaml:"name"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.Listen == "" {
		c.Listen = ":9100"
	}

	if c.ProbeInterval == 0 {
		c.ProbeInterval = 30 * time.Second
	}

	if c.ProbeTimeout == 0 {
		c.ProbeTimeout = 5 * time.Second
	}

	if c.ProbeMethod == "" {
		c.ProbeMethod = "icmp"
	}

	validMethods := map[string]bool{
		"icmp": true,
		"udp":  true,
		"auto": true,
	}

	if !validMethods[c.ProbeMethod] {
		return fmt.Errorf("invalid probe_method: %s (must be icmp, udp, or auto)", c.ProbeMethod)
	}

	if len(c.Targets) == 0 {
		return fmt.Errorf("no targets configured")
	}

	for i, target := range c.Targets {
		if target.Host == "" {
			return fmt.Errorf("target %d: host is required", i)
		}
		if target.Name == "" {
			c.Targets[i].Name = target.Host
		}
	}

	return nil
}

