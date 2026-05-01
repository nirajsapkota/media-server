package service

import (
	"os"

	"gopkg.in/yaml.v3"
)

type MediaServerConfig struct {
	MovieDirectory  string `yaml:"movie"`
	TVShowDirectory string `yaml:"tv"`
}

type MediaServerConfigLoader struct {
	configPath string
}

func NewMediaConfigLoader(
	configPath string,
) *MediaServerConfigLoader {
	return &MediaServerConfigLoader{
		configPath: configPath,
	}
}

func (m *MediaServerConfigLoader) Load() (*MediaServerConfig, error) {
	configBytes, err := m.readConfig()
	if err != nil {
		return nil, err
	}
	return m.parseConfig(configBytes)
}

func (m *MediaServerConfigLoader) readConfig() ([]byte, error) {
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return nil, err
	}
	return data, err
}

func (m *MediaServerConfigLoader) parseConfig(
	data []byte,
) (*MediaServerConfig, error) {
	var cfg MediaServerConfig
	err := yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, err
}
