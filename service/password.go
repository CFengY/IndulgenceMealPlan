package service

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// The version-1 format has one fixed work factor. Never let a database value
// dictate memory allocation or iteration count.
const (
	passwordMemory     = 19 * 1024 // KiB
	passwordIterations = 2
	passwordThreads    = 1
	saltSize           = 16
	keySize            = 32
)

var (
	ErrAuthUnavailable    = errors.New("账号服务暂时不可用，请稍后重试")
	errInvalidCredentials = errors.New("无效的用户名或密码")
	passwordPrefix        = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, passwordMemory, passwordIterations, passwordThreads)
	passwordEncoding      = base64.RawStdEncoding.Strict()
	// Bound concurrent memory use on the shared server. Do not queue requests indefinitely.
	passwordSlots = make(chan struct{}, 4)
)

func derivePasswordKey(password string, salt []byte) ([]byte, error) {
	select {
	case passwordSlots <- struct{}{}:
		defer func() { <-passwordSlots }()
	default:
		return nil, ErrAuthUnavailable
	}
	return argon2.IDKey([]byte(password), salt, passwordIterations, passwordMemory, passwordThreads, keySize), nil
}

// HashPassword produces the version-1 Argon2id encoding for sign-up and migration.
func HashPassword(password string) (string, error) {
	var salt [saltSize]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return "", ErrAuthUnavailable
	}
	key, err := derivePasswordKey(password, salt[:])
	if err != nil {
		return "", err
	}
	return passwordPrefix + passwordEncoding.EncodeToString(salt[:]) + "$" + passwordEncoding.EncodeToString(key), nil
}

func verifyPassword(encoded, password string) error {
	payload, ok := strings.CutPrefix(encoded, passwordPrefix)
	if !ok {
		return errInvalidCredentials
	}
	saltText, keyText, ok := strings.Cut(payload, "$")
	if !ok || len(saltText) != passwordEncoding.EncodedLen(saltSize) || len(keyText) != passwordEncoding.EncodedLen(keySize) {
		return errInvalidCredentials
	}
	salt, err := passwordEncoding.DecodeString(saltText)
	if err != nil || len(salt) != saltSize {
		return errInvalidCredentials
	}
	expected, err := passwordEncoding.DecodeString(keyText)
	if err != nil || len(expected) != keySize {
		return errInvalidCredentials
	}
	actual, err := derivePasswordKey(password, salt)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(expected, actual) != 1 {
		return errInvalidCredentials
	}
	return nil
}
