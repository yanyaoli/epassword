package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func SaltFilePath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return "", fmt.Errorf("unable to determine config directory: %w", err)
	}
	return filepath.Join(base, "epassword", "salt"), nil
}

func LoadSavedSaltFrom(path string) (string, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("failed to read salt file %s: %w", path, err)
	}

	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return "", false, nil
	}
	return trimmed, true, nil
}

func LoadSavedSalt() (string, bool, error) {
	path, err := SaltFilePath()
	if err != nil {
		return "", false, err
	}
	return LoadSavedSaltFrom(path)
}

func SaveSaltTo(path, salt string) error {
	trimmed := strings.TrimSpace(salt)
	if trimmed == "" {
		_, err := ClearSaltAt(path)
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("failed to create config directory %s: %w", dir, err)
	}

	if err := os.WriteFile(path, []byte(trimmed), 0o600); err != nil {
		return fmt.Errorf("failed to write salt file %s: %w", path, err)
	}

	if runtime.GOOS != "windows" {
		_ = os.Chmod(path, 0o600)
	}
	return nil
}

func SaveSalt(salt string) (string, error) {
	path, err := SaltFilePath()
	if err != nil {
		return "", err
	}
	if err := SaveSaltTo(path, salt); err != nil {
		return "", err
	}
	return path, nil
}

func ClearSaltAt(path string) (bool, error) {
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("failed to remove salt file %s: %w", path, err)
	}
	return true, nil
}

func ClearSalt() (bool, error) {
	path, err := SaltFilePath()
	if err != nil {
		return false, err
	}
	return ClearSaltAt(path)
}
