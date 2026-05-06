package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/aquinas1776/daisygit/internal/hooks"
)

func path(configDir, hookName string) string {
	return filepath.Join(configDir, hookName+".yaml")
}

// Load reads .daisygit/<hookName>.yaml. Returns empty Config if file doesn't exist.
func Load(configDir, hookName string) (*hooks.Config, error) {
	data, err := os.ReadFile(path(configDir, hookName))
	if os.IsNotExist(err) {
		return &hooks.Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg hooks.Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save writes cfg to .daisygit/<hookName>.yaml, creating the directory if needed.
func Save(configDir, hookName string, cfg *hooks.Config) error {
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path(configDir, hookName), data, 0644)
}

// Remove deletes .daisygit/<hookName>.yaml. No-op if already absent.
func Remove(configDir, hookName string) error {
	err := os.Remove(path(configDir, hookName))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// List returns hook names that have a config file in configDir.
func List(configDir string) ([]string, error) {
	entries, err := os.ReadDir(configDir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".yaml" {
			names = append(names, e.Name()[:len(e.Name())-5])
		}
	}
	return names, nil
}
