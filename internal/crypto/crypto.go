package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/pbkdf2"
)

type CharSetVersion string

const (
	VersionOld CharSetVersion = "old"
	VersionNew CharSetVersion = "new"
)

type CryptoMode string

const (
	ModeV1 CryptoMode = "v1"
	ModeV2 CryptoMode = "v2"
)

const (
	OldChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*()_+-="
	NewChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$"

	V2PBKDF2Iterations = 210_000
	V2DerivedBytes     = 64
	V2SaltPrefix       = "epassword:v2:"
)

type EncryptOptions struct {
	Version      CharSetVersion
	PersonalSalt string
}

type EncryptResult struct {
	Password string         `json:"password"`
	Mode     CryptoMode     `json:"mode"`
	Version  CharSetVersion `json:"version"`
}

func ParseVersion(raw string) CharSetVersion {
	if raw == string(VersionNew) {
		return VersionNew
	}
	return VersionOld
}

func GetChars(version CharSetVersion) string {
	if version == VersionNew {
		return NewChars
	}
	return OldChars
}

func NormalizePersonalSalt(personalSalt string) string {
	return strings.TrimSpace(personalSalt)
}

func ResolveCryptoMode(personalSalt string) CryptoMode {
	if len(NormalizePersonalSalt(personalSalt)) > 0 {
		return ModeV2
	}
	return ModeV1
}

func BuildV2Salt(platformInput string) string {
	return V2SaltPrefix + platformInput
}

// HashBytesToPasswordV1 maps a 32-byte SHA-256 digest to a 16-character password,
// maintaining 100% backward compatibility with the original v1 algorithm.
func HashBytesToPasswordV1(hash [32]byte, version CharSetVersion) string {
	chars := GetChars(version)
	symbolCount := len(chars) - 62
	var b strings.Builder
	b.Grow(16)

	b.WriteByte(chars[int(hash[0])%26])
	b.WriteByte(chars[26+(int(hash[1])%26)])
	b.WriteByte(chars[52+(int(hash[2])%10)])
	b.WriteByte(chars[62+(int(hash[3])%symbolCount)])

	for i := 4; i < 16; i++ {
		b.WriteByte(chars[int(hash[i])%len(chars)])
	}

	return b.String()
}

// BytesToPasswordV2 maps 64 PBKDF2-HMAC-SHA512 bytes to a 16-character password
// with guaranteed character class coverage and deterministic Fisher-Yates shuffle.
func BytesToPasswordV2(derived []byte, version CharSetVersion) (string, error) {
	if len(derived) < V2DerivedBytes {
		return "", fmt.Errorf("expected at least %d derived bytes, got %d", V2DerivedBytes, len(derived))
	}

	chars := GetChars(version)
	symbolCount := len(chars) - 62
	result := make([]byte, 0, 16)

	result = append(result, chars[int(binary.BigEndian.Uint16(derived[0:2]))%26])
	result = append(result, chars[26+(int(binary.BigEndian.Uint16(derived[2:4]))%26)])
	result = append(result, chars[52+(int(binary.BigEndian.Uint16(derived[4:6]))%10)])
	result = append(result, chars[62+(int(binary.BigEndian.Uint16(derived[6:8]))%symbolCount)])

	for i := 4; i < 16; i++ {
		idx := int(binary.BigEndian.Uint16(derived[i*2:i*2+2])) % len(chars)
		result = append(result, chars[idx])
	}

	offset := 32
	for i := len(result) - 1; i > 0; i-- {
		j := int(binary.BigEndian.Uint16(derived[offset:offset+2])) % (i + 1)
		offset += 2
		result[i], result[j] = result[j], result[i]
	}

	return string(result), nil
}

func DeriveV2Bytes(platformInput, personalSalt string) []byte {
	return pbkdf2.Key(
		[]byte(personalSalt),
		[]byte(BuildV2Salt(platformInput)),
		V2PBKDF2Iterations,
		V2DerivedBytes,
		sha512.New,
	)
}

func EncryptPassword(input string, opts EncryptOptions) (EncryptResult, error) {
	version := ParseVersion(string(opts.Version))
	normalizedSalt := NormalizePersonalSalt(opts.PersonalSalt)

	if len(normalizedSalt) > 0 {
		derived := DeriveV2Bytes(input, normalizedSalt)
		password, err := BytesToPasswordV2(derived, version)
		if err != nil {
			return EncryptResult{}, err
		}
		return EncryptResult{
			Password: password,
			Mode:     ModeV2,
			Version:  version,
		}, nil
	}

	hash := sha256.Sum256([]byte(input))
	return EncryptResult{
		Password: HashBytesToPasswordV1(hash, version),
		Mode:     ModeV1,
		Version:  version,
	}, nil
}

// GenerateRandomPassword creates a CSPRNG password using rejection sampling to avoid modulo bias.
func GenerateRandomPassword(length int, version CharSetVersion) (string, error) {
	if length <= 0 {
		return "", errors.New("length must be positive")
	}

	chars := GetChars(version)
	maxValid := (256 / len(chars)) * len(chars)

	var out strings.Builder
	out.Grow(length)
	buf := make([]byte, max(length*2, 16))

	for out.Len() < length {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("csprng error: %w", err)
		}
		for _, b := range buf {
			if out.Len() >= length {
				break
			}
			if int(b) < maxValid {
				out.WriteByte(chars[int(b)%len(chars)])
			}
		}
	}

	return out.String(), nil
}
