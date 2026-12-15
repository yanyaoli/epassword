//go:build !js

package uiapp

import (
	"strings"

	"github.com/yanyaoli/epassword/internal/config"
)

type nativeStorage struct{}

func defaultStorage() Storage {
	return nativeStorage{}
}

func (nativeStorage) LoadSalt() string {
	salt, ok, err := config.LoadSavedSalt()
	if err != nil || !ok {
		return ""
	}
	return salt
}

func (nativeStorage) SaveSalt(salt string) {
	if strings.TrimSpace(salt) == "" {
		_, _ = config.ClearSalt()
		return
	}
	_, _ = config.SaveSalt(salt)
}

func (nativeStorage) InitialRoute() string {
	return ""
}
