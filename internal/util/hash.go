package util

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type hashPasswordOptions struct {
	memoryCost  uint32
	iterations  uint32
	parallelism uint8
	keyLength   uint32
	saltLength  uint32
}

var (
	ErrInvalidHash         = errors.New("the encoded hash is not in the correct format")
	ErrIncompatibleVersion = errors.New("incompatible version of argon2")
)

func newHashPasswordOptions(opts ...func(*hashPasswordOptions)) *hashPasswordOptions {
	options := &hashPasswordOptions{
		memoryCost:  64 * 1024,
		iterations:  3,
		parallelism: 2,
		keyLength:   32,
		saltLength:  16,
	}
	for _, opt := range opts {
		opt(options)
	}
	return options
}

func HashPasswordWithMemoryCost(memoryCost uint32) func(*hashPasswordOptions) {
	return func(options *hashPasswordOptions) {
		options.memoryCost = memoryCost
	}
}
func HashPasswordWithParallelism(parallelism uint8) func(*hashPasswordOptions) {
	return func(options *hashPasswordOptions) {
		options.parallelism = parallelism
	}
}
func HashPasswordWithKeyLength(keyLength uint32) func(*hashPasswordOptions) {
	return func(options *hashPasswordOptions) {
		options.keyLength = keyLength
	}
}
func HashPasswordWithSaltLength(saltLength uint32) func(*hashPasswordOptions) {
	return func(options *hashPasswordOptions) {
		options.saltLength = saltLength
	}
}
func HashPasswordWithIterations(iterations uint32) func(*hashPasswordOptions) {
	return func(options *hashPasswordOptions) {
		options.iterations = iterations
	}
}

func HashPassword(password string, opts ...func(*hashPasswordOptions)) (encodedHash string, err error) {
	p := newHashPasswordOptions(opts...)
	// Generate a cryptographically secure random salt.
	salt := GenerateRandomBytes(p.saltLength)

	// Pass the plaintext password, salt and parameters to the argon2.IDKey
	// function. This will generate a hash of the password using the Argon2id
	// variant.
	hash := argon2.IDKey([]byte(password), salt, p.iterations, p.memoryCost, p.parallelism, p.keyLength)

	// Base64 encode the salt and hashed password.
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// Return a string using the standard encoded hash representation.
	encodedHash = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, p.memoryCost, p.iterations, p.parallelism, b64Salt, b64Hash)

	return encodedHash, nil
}

func VerifyPassword(password, encodedHash string) (match bool, err error) {
	// Extract the parameters, salt and derived key from the encoded password
	// hash.
	p, salt, hash, err := decodeHash(encodedHash)
	if err != nil {
		return false, err
	}

	// Derive the key from the other password using the same parameters.
	otherHash := argon2.IDKey([]byte(password), salt, p.iterations, p.memoryCost, p.parallelism, p.keyLength)

	// Check that the contents of the hashed passwords are identical. Note
	// that we are using the subtle.ConstantTimeCompare() function for this
	// to help prevent timing attacks.
	if subtle.ConstantTimeCompare(hash, otherHash) == 1 {
		return true, nil
	}
	return false, nil
}

func decodeHash(encodedHash string) (p *hashPasswordOptions, salt, hash []byte, err error) {
	vals := strings.Split(encodedHash, "$")
	if len(vals) != 6 {
		return nil, nil, nil, ErrInvalidHash
	}

	var version int
	_, err = fmt.Sscanf(vals[2], "v=%d", &version)
	if err != nil {
		return nil, nil, nil, err
	}
	if version != argon2.Version {
		return nil, nil, nil, ErrIncompatibleVersion
	}

	p = &hashPasswordOptions{}
	_, err = fmt.Sscanf(vals[3], "m=%d,t=%d,p=%d", &p.memoryCost, &p.iterations, &p.parallelism)
	if err != nil {
		return nil, nil, nil, err
	}

	salt, err = base64.RawStdEncoding.Strict().DecodeString(vals[4])
	if err != nil {
		return nil, nil, nil, err
	}
	p.saltLength = uint32(len(salt))

	hash, err = base64.RawStdEncoding.Strict().DecodeString(vals[5])
	if err != nil {
		return nil, nil, nil, err
	}
	p.keyLength = uint32(len(hash))

	return p, salt, hash, nil
}

func ShaHash(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
