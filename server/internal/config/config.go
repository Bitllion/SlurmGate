package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Database  DatabaseConfig  `yaml:"database"`
	JWT       JWTConfig       `yaml:"jwt"`
	Slurm     SlurmConfig     `yaml:"slurm"`
	File      FileConfig      `yaml:"file"`
	Terminal  TerminalConfig  `yaml:"terminal"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
	Collector CollectorConfig `yaml:"collector"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	Charset  string `yaml:"charset"`
}

type JWTConfig struct {
	Secret        string `yaml:"secret"`
	AccessExpire  string `yaml:"access_expire"`
	RefreshExpire string `yaml:"refresh_expire"`
}

type SlurmConfig struct {
	BinPath string `yaml:"bin_path"`
}

type FileConfig struct {
	Root string `yaml:"root"`
}

type TerminalConfig struct {
	LocalMode bool   `yaml:"local_mode"`
	SSHHost   string `yaml:"ssh_host"`
}

type RateLimitConfig struct {
	Login  int `yaml:"login"`
	Normal int `yaml:"normal"`
}

type CollectorConfig struct {
	Interval int `yaml:"interval"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
