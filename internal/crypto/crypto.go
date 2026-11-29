package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

const (
	// Magic is the 4-byte file header identifying MemoraDB v1 encrypted payloads.
	Magic = "MDB1"
	// KeySize is the AES-256 key size in bytes.
	KeySize = 32
	// SaltSize is the PBKDF2 salt size in bytes.
	SaltSize = 32
	// NonceSize is the AES-GCM standard 96-bit nonce size in bytes.
	NonceSize = 12
	// DefaultKDFIterations is the default PBKDF2-HMAC-SHA256 iteration count.
	DefaultKDFIterations = 600_000
	// MinKDFIterations is the minimum allowed PBKDF2 iteration count.
	MinKDFIterations = 1_000
)

var (
	ErrInvalidKey        = errors.New("invalid encryption key size")
	ErrInvalidCiphertext = errors.New("invalid or corrupted ciphertext")
)

// GenerateRandomBytes returns n cryptographically secure random bytes.
func GenerateRandomBytes(n int) ([]byte, error) {
	if n <= 0 {
		return nil, fmt.Errorf("invalid random byte length: %d", n)
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return nil, fmt.Errorf("failed to read random bytes: %w", err)
	}
	return b, nil
}

// DeriveKey derives a 32-byte AES-256 key from a password and salt using PBKDF2-HMAC-SHA256.
func DeriveKey(password string, salt []byte, iterations int) ([]byte, error) {
	if iterations < MinKDFIterations {
		return nil, fmt.Errorf("kdf iterations %d below minimum %d", iterations, MinKDFIterations)
	}
	if len(salt) == 0 {
		return nil, errors.New("salt cannot be empty")
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, KeySize)
	if err != nil {
		return nil, fmt.Errorf("key derivation failed: %w", err)
	}
	return key, nil
}

func aadFor(purpose string) []byte {
	return []byte(Magic + ":" + purpose)
}

// Encrypt encrypts plaintext using AES-256-GCM with a fresh random nonce and purpose-bound AAD.
// Output format: Magic (4B) || Nonce (12B) || Ciphertext+Tag.
func Encrypt(key, plaintext []byte, purpose string) ([]byte, error) {
	if len(key) != KeySize {
		return nil, ErrInvalidKey
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes cipher init: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gcm init: %w", err)
	}

	nonce, err := GenerateRandomBytes(NonceSize)
	if err != nil {
		return nil, err
	}

	headerLen := len(Magic) + NonceSize
	out := make([]byte, headerLen, headerLen+len(plaintext)+gcm.Overhead())
	copy(out, Magic)
	copy(out[len(Magic):], nonce)

	out = gcm.Seal(out, nonce, plaintext, aadFor(purpose))
	return out, nil
}

// Decrypt verifies the Magic header and decrypts AES-256-GCM data with purpose-bound AAD.
func Decrypt(key, data []byte, purpose string) ([]byte, error) {
	if len(key) != KeySize {
		return nil, ErrInvalidKey
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes cipher init: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("gcm init: %w", err)
	}

	minLen := len(Magic) + NonceSize + gcm.Overhead()
	if len(data) < minLen {
		return nil, ErrInvalidCiphertext
	}
	if string(data[:len(Magic)]) != Magic {
		return nil, ErrInvalidCiphertext
	}

	nonce := data[len(Magic) : len(Magic)+NonceSize]
	ciphertext := data[len(Magic)+NonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, aadFor(purpose))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCiphertext, err)
	}
	return plaintext, nil
}

// ComputeMAC computes an HMAC-SHA256 tag for a purpose-scoped value.
func ComputeMAC(key []byte, purpose, value string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(purpose))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return mac.Sum(nil)
}

// VerifyMAC checks a MAC tag in constant time.
func VerifyMAC(key, mac []byte, purpose, value string) bool {
	expected := ComputeMAC(key, purpose, value)
	return hmac.Equal(mac, expected)
}

// StoreFileID returns a deterministic 32-character hex identifier for a store name,
// hiding the store name on disk and avoiding path traversal or filesystem case issues.
func StoreFileID(key []byte, storeName string) string {
	sum := ComputeMAC(key, "store-id", storeName)
	return hex.EncodeToString(sum[:16])
}

// ZeroBytes overwrites sensitive byte slices in memory.
func ZeroBytes(b []byte) {
	clear(b)
}
