package hooks

import (
	"fmt"

	"github.com/aquinas1776/daisygit/internal/config"
)

type Manager struct {
	configDir string
	hooksDir  string
}

func NewManager(configDir, hooksDir string) *Manager {
	return &Manager{configDir: configDir, hooksDir: hooksDir}
}

func (m *Manager) Add(hookName, command string) error {
	if !ValidHooks[hookName] {
		return fmt.Errorf("unknown git hook: %q", hookName)
	}
	cfg, err := config.Load(m.configDir, hookName)
	if err != nil {
		return err
	}
	for _, s := range cfg.Steps {
		if s.Run == command {
			return fmt.Errorf("command already in %s", hookName)
		}
	}
	cfg.Steps = append(cfg.Steps, Step{Run: command})
	if err := config.Save(m.configDir, hookName, cfg); err != nil {
		return err
	}
	return Write(m.hooksDir, hookName, cfg)
}

func (m *Manager) Remove(hookName, command string) error {
	if command == "" {
		if err := config.Remove(m.configDir, hookName); err != nil {
			return err
		}
		return Delete(m.hooksDir, hookName)
	}

	cfg, err := config.Load(m.configDir, hookName)
	if err != nil {
		return err
	}

	filtered := cfg.Steps[:0]
	found := false
	for _, s := range cfg.Steps {
		if s.Run == command {
			found = true
			continue
		}
		filtered = append(filtered, s)
	}
	if !found {
		return fmt.Errorf("command not found in %s: %q", hookName, command)
	}
	cfg.Steps = filtered

	if len(cfg.Steps) == 0 {
		if err := config.Remove(m.configDir, hookName); err != nil {
			return err
		}
		return Delete(m.hooksDir, hookName)
	}
	if err := config.Save(m.configDir, hookName, cfg); err != nil {
		return err
	}
	return Write(m.hooksDir, hookName, cfg)
}

func (m *Manager) List() (map[string]*Config, error) {
	names, err := config.List(m.configDir)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*Config, len(names))
	for _, name := range names {
		cfg, err := config.Load(m.configDir, name)
		if err != nil {
			return nil, err
		}
		result[name] = cfg
	}
	return result, nil
}

func (m *Manager) Show(hookName string) (*Config, error) {
	return config.Load(m.configDir, hookName)
}
