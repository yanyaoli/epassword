package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIV1AndV2AndSaltCommands(t *testing.T) {
	saltPath := filepath.Join(t.TempDir(), "epassword", "salt")
	deps := func(out, errBuf *bytes.Buffer) cliDeps {
		return cliDeps{
			saltPath: saltPath,
			copyClip: func(string) error { return nil },
			stdout:   out,
			stderr:   errBuf,
		}
	}

	// Default v1 output
	var out, errBuf bytes.Buffer
	if code := run([]string{"github", "-q", "--no-copy"}, deps(&out, &errBuf)); code != 0 {
		t.Fatalf("unexpected exit %d: %s", code, errBuf.String())
	}
	if got := strings.TrimSpace(out.String()); got != "Ku6$_5(La8M6m0kG" {
		t.Fatalf("v1 github = %q, want Ku6$_5(La8M6m0kG", got)
	}

	// Set personal salt via subcommand
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"salt", "set", "my-secret-pepper-phrase"}, deps(&out, &errBuf)); code != 0 {
		t.Fatalf("salt set failed: %d %s", code, errBuf.String())
	}

	// Now uses saved v2 salt automatically
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"github", "-q"}, deps(&out, &errBuf)); code != 0 {
		t.Fatalf("v2 github failed: %d %s", code, errBuf.String())
	}
	if got := strings.TrimSpace(out.String()); got != "T($qv8XpIh!AntWs" {
		t.Fatalf("v2 github = %q, want T($qv8XpIh!AntWs", got)
	}

	// Force --v1 ignores saved salt
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"github", "--v1", "--new", "-q", "--no-copy"}, deps(&out, &errBuf)); code != 0 {
		t.Fatalf("forced v1 failed: %d %s", code, errBuf.String())
	}
	if got := strings.TrimSpace(out.String()); got != "Ku6@Q5YV48q66G4Q" {
		t.Fatalf("forced v1 new github = %q, want Ku6@Q5YV48q66G4Q", got)
	}

	// Saved v2 salt with --new
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"github", "--new", "-q", "--no-copy"}, deps(&out, &errBuf)); code != 0 {
		t.Fatalf("v2 new failed: %d %s", code, errBuf.String())
	}
	if got := strings.TrimSpace(out.String()); got != "L4@4383nIt2AnZa0" {
		t.Fatalf("v2 new github = %q, want L4@4383nIt2AnZa0", got)
	}

	// Clear salt restores v1
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"salt", "clear"}, deps(&out, &errBuf)); code != 0 {
		t.Fatalf("salt clear failed: %d %s", code, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"github", "-q", "--no-copy"}, deps(&out, &errBuf)); code != 0 {
		t.Fatalf("post-clear v1 failed: %d %s", code, errBuf.String())
	}
	if got := strings.TrimSpace(out.String()); got != "Ku6$_5(La8M6m0kG" {
		t.Fatalf("post-clear github = %q, want Ku6$_5(La8M6m0kG", got)
	}
}
