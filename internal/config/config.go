package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config -настройки линтера
type Config struct {
	Rules RulesConfig `yaml:"rules"`
}

type RulesConfig struct {
	Lowercase SwitchRule      `yaml:"lowercase"`
	English   SwitchRule      `yaml:"english"`
	SpecChars SwitchRule      `yaml:"specchars"`
	Sensitive SensitiveConfig `yaml:"sensitive"`
}

// SwitchRule - простое правило которое можно включить/выключить
type SwitchRule struct {
	Enabled bool `yaml:"enabled"`
}

// SensitiveConfig - расширенная конфигурация для sensitive правила
type SensitiveConfig struct {
	Enabled       bool     `yaml:"enabled"`
	ExtraKeywords []string `yaml:"extra_keywords"`
}

// Default возвращает конфиг по умолчанию — все правила включены
func Default() Config {
	return Config{
		Rules: RulesConfig{
			Lowercase: SwitchRule{Enabled: true},
			English:   SwitchRule{Enabled: true},
			SpecChars: SwitchRule{Enabled: true},
			Sensitive: SensitiveConfig{
				Enabled:       true,
				ExtraKeywords: []string{},
			},
		},
	}
}

// Load читает .loglint.yml из текущей директории, если файл не найден - возвращает дефолтный конфиг без ошибки.
func Load() (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(".loglint.yml")
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
