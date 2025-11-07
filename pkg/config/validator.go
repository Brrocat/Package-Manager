package config

import (
	"Package-Manager/pkg/types"
	"errors"
	"fmt"
	"strings"
)

func ValidatePacketConfig(config *types.PacketConfig) error {
	if config.Name == "" {
		return errors.New("packet name is required")
	}
	if config.Ver == "" {
		return errors.New("packet version is required")
	}
	if len(config.Targets) == 0 {
		return fmt.Errorf("at least one target is required")
	}

	for _, target := range config.Targets {
		if target.Path == "" {
			return errors.New("target path be empty")
		}
	}
	return nil
}

func ValidatePackagesConfig(config *types.PackagesConfig) error {
	if len(config.Packages) == 0 {
		return errors.New("at least one package is required")
	}

	for _, pkg := range config.Packages {
		if pkg.Name == "" {
			return errors.New("package name cannot be empty")
		}
	}

	return nil
}

func ValidateVersion(version string) bool {
	// Простая проверка версий
	return len(version) > 0 && !strings.Contains(version, ".")
}
