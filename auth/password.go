package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	Memory      = 64 * 1024 // 64 MiB
	Time        = 3
	Parallelism = 2
	SaltLength  = 16
	KeyLength   = 32
)

// HashPassword generates an Argon2ID hash for the given password
func HashPassword(password string) (string, error) {
	salt := make([]byte, SaltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, Time, Memory, Parallelism, KeyLength)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, Memory, Time, Parallelism, b64Salt, b64Hash)

	return encoded, nil
}

// ComparePassword verifies if a password matches the stored hash
func ComparePassword(encodedHash, password string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	// Expecting: ["", "argon2id", "v=19", "m=...,t=...,p=...", "<salt>", "<hash>"]
	if len(parts) != 6 {
		return false, errors.New("invalid encoded hash format")
	}

	var version int
	_, err := fmt.Sscanf(parts[2], "v=%d", &version)
	if err != nil {
		return false, err
	}
	if version != argon2.Version {
		return false, errors.New("incompatible argon2 version")
	}

	// parse params
	var memory uint32
	var time uint32
	var parallelism uint8
	paramParts := strings.Split(parts[3], ",")
	for _, kv := range paramParts {
		if strings.HasPrefix(kv, "m=") {
			v, _ := strconv.ParseUint(strings.TrimPrefix(kv, "m="), 10, 32)
			memory = uint32(v)
		} else if strings.HasPrefix(kv, "t=") {
			v, _ := strconv.ParseUint(strings.TrimPrefix(kv, "t="), 10, 32)
			time = uint32(v)
		} else if strings.HasPrefix(kv, "p=") {
			v, _ := strconv.ParseUint(strings.TrimPrefix(kv, "p="), 10, 8)
			parallelism = uint8(v)
		}
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	// derive key with the same parameters
	derived := argon2.IDKey([]byte(password), salt, time, memory, parallelism, uint32(len(hash)))

	// constant time compare
	if subtle.ConstantTimeCompare(hash, derived) == 1 {
		return true, nil
	}
	return false, nil
}
