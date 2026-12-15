package crypto

import (
	"regexp"
	"strings"
	"testing"
)

func TestLegacyOldCompatibilityVectors(t *testing.T) {
	const salt = "my-secret-pepper-phrase"

	cases := []struct {
		input  string
		wantV1 string
		wantV2 string
	}{
		{"123", "Kx4^g%vF$y_bL&Dg", "v83vESI9c@Nqf&(3"},
		{"hello", "Si7%TYLOmE7qth-G", "H+BhIgPrPWS-0A$x"},
		{"github", "Ku6$_5(La8M6m0kG", "T($qv8XpIh!AntWs"},
		{"微信", "Zy8!-^F0YdpNVhOR", "5!b&Dvm(c-Aw5JKl"},
		{"alipay-prod", "Gu2!E6c6JN&INo(*", "=#1A9UPwW@V%cMEQ"},
	}

	for _, tc := range cases {
		resV1, err := EncryptPassword(tc.input, EncryptOptions{Version: VersionOld, PersonalSalt: "   "})
		if err != nil {
			t.Fatalf("v1 encrypt(%q) failed: %v", tc.input, err)
		}
		if resV1.Mode != ModeV1 || resV1.Password != tc.wantV1 {
			t.Fatalf("v1(%q) = (%s, %s), want (%s, %s)", tc.input, resV1.Mode, resV1.Password, ModeV1, tc.wantV1)
		}

		resV2, err := EncryptPassword(tc.input, EncryptOptions{Version: VersionOld, PersonalSalt: salt})
		if err != nil {
			t.Fatalf("v2 encrypt(%q) failed: %v", tc.input, err)
		}
		if resV2.Mode != ModeV2 || resV2.Password != tc.wantV2 {
			t.Fatalf("v2(%q) = (%s, %s), want (%s, %s)", tc.input, resV2.Mode, resV2.Password, ModeV2, tc.wantV2)
		}
	}
}

func TestNewCommonSymbolsVersion(t *testing.T) {
	const complexSymbols = "%^&*()_+-="

	for _, sample := range []string{"123", "hello", "github", "微信", "alipay-prod"} {
		v1a, err := EncryptPassword(sample, EncryptOptions{Version: VersionNew})
		if err != nil {
			t.Fatal(err)
		}
		v1b, err := EncryptPassword(sample, EncryptOptions{Version: VersionNew})
		if err != nil {
			t.Fatal(err)
		}
		if v1a.Password != v1b.Password || len(v1a.Password) != 16 {
			t.Fatalf("v1 new(%q) invalid: %q vs %q", sample, v1a.Password, v1b.Password)
		}
		if strings.ContainsAny(v1a.Password, complexSymbols) {
			t.Fatalf("v1 new(%q) contains complex symbol: %q", sample, v1a.Password)
		}
		for _, pat := range []string{`[A-Z]`, `[a-z]`, `[0-9]`, `[!@#$]`} {
			if !regexp.MustCompile(pat).MatchString(v1a.Password) {
				t.Fatalf("v1 new(%q) = %q missing %s", sample, v1a.Password, pat)
			}
		}

		v2, err := EncryptPassword(sample, EncryptOptions{Version: VersionNew, PersonalSalt: "my-secret-pepper-phrase"})
		if err != nil {
			t.Fatal(err)
		}
		if v2.Mode != ModeV2 || len(v2.Password) != 16 {
			t.Fatalf("v2 new(%q) invalid: %+v", sample, v2)
		}
		if strings.ContainsAny(v2.Password, complexSymbols) {
			t.Fatalf("v2 new(%q) contains complex symbol: %q", sample, v2.Password)
		}
		for _, pat := range []string{`[A-Z]`, `[a-z]`, `[0-9]`, `[!@#$]`} {
			if !regexp.MustCompile(pat).MatchString(v2.Password) {
				t.Fatalf("v2 new(%q) = %q missing %s", sample, v2.Password, pat)
			}
		}
	}
}

func TestV2CharacterClassesAndDeterminism(t *testing.T) {
	res1, err := EncryptPassword("github", EncryptOptions{Version: VersionOld, PersonalSalt: "my-secret-pepper-phrase"})
	if err != nil {
		t.Fatal(err)
	}
	res2, err := EncryptPassword("github", EncryptOptions{Version: VersionOld, PersonalSalt: "my-secret-pepper-phrase"})
	if err != nil {
		t.Fatal(err)
	}
	if res1.Password != res2.Password {
		t.Fatalf("expected deterministic output, got %q != %q", res1.Password, res2.Password)
	}
	if len(res1.Password) != 16 {
		t.Fatalf("expected 16 chars, got %d", len(res1.Password))
	}

	for _, pat := range []string{`[A-Z]`, `[a-z]`, `[0-9]`, `[!@#$%^&*()_+\-=]` } {
		if !regexp.MustCompile(pat).MatchString(res1.Password) {
			t.Fatalf("password %q missing pattern %s", res1.Password, pat)
		}
	}
}

func TestGenerateRandomPassword(t *testing.T) {
	pOld, err := GenerateRandomPassword(16, VersionOld)
	if err != nil {
		t.Fatal(err)
	}
	if len(pOld) != 16 {
		t.Fatalf("expected length 16, got %d", len(pOld))
	}
	for _, ch := range pOld {
		if !strings.ContainsRune(OldChars, ch) {
			t.Fatalf("unexpected char %q in old charset", ch)
		}
	}

	pNew, err := GenerateRandomPassword(12, VersionNew)
	if err != nil {
		t.Fatal(err)
	}
	if len(pNew) != 12 {
		t.Fatalf("expected length 12, got %d", len(pNew))
	}
	for _, ch := range pNew {
		if !strings.ContainsRune(NewChars, ch) {
			t.Fatalf("unexpected char %q in new charset", ch)
		}
	}
}
