package config

import (
	"path/filepath"
	"testing"
)

func TestSaltPersistenceRoundTrip(t *testing.T) {
	saltPath := filepath.Join(t.TempDir(), "epassword", "salt")

	if _, ok, err := LoadSavedSaltFrom(saltPath); err != nil || ok {
		t.Fatalf("expected missing salt file, got ok=%v err=%v", ok, err)
	}

	if err := SaveSaltTo(saltPath, "  my-salt  "); err != nil {
		t.Fatalf("SaveSaltTo failed: %v", err)
	}

	got, ok, err := LoadSavedSaltFrom(saltPath)
	if err != nil || !ok || got != "my-salt" {
		t.Fatalf("LoadSavedSaltFrom = (%q, %v, %v), want (\"my-salt\", true, nil)", got, ok, err)
	}

	removed, err := ClearSaltAt(saltPath)
	if err != nil || !removed {
		t.Fatalf("ClearSaltAt = (%v, %v), want (true, nil)", removed, err)
	}

	removedAgain, err := ClearSaltAt(saltPath)
	if err != nil || removedAgain {
		t.Fatalf("second ClearSaltAt = (%v, %v), want (false, nil)", removedAgain, err)
	}
}
