package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/argon2"
)

const (
	// NonceSize is the size of the nonce in bytes (12 bytes for GCM)
	NonceSize = 12
	// KeySize is the size of the AES-256 key in bytes
	KeySize = 32
	// Salt is a fixed salt for key derivation
	Salt = "cloudlink-crypto-salt-v1"
)

// Cipher manages encryption and decryption operations
type Cipher struct {
	key []byte
}

// New creates a new Cipher instance by deriving the key from API_TOKEN
func New() (*Cipher, error) {
	apiToken := os.Getenv("API_TOKEN")
	if apiToken == "" {
		return nil, fmt.Errorf("API_TOKEN environment variable not set")
	}

	// Derive key using Argon2id
	key := argon2.IDKey(
		[]byte(apiToken),
		[]byte(Salt),
		3,       // time cost
		64*1024, // memory cost (64 MB)
		4,       // parallelism
		KeySize, // key length
	)

	return &Cipher{key: key}, nil
}

// Encrypt encrypts plaintext and returns ciphertext with nonce prepended
// Format: [nonce (12 bytes)][ciphertext]
func (c *Cipher) Encrypt(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Generate random nonce
	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Encrypt plaintext
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	// Prepend nonce to ciphertext
	result := make([]byte, len(nonce)+len(ciphertext))
	copy(result, nonce)
	copy(result[len(nonce):], ciphertext)

	return result, nil
}

// Decrypt decrypts ciphertext (with nonce prepended) and returns plaintext
// Expected format: [nonce (12 bytes)][ciphertext]
func (c *Cipher) Decrypt(data []byte) ([]byte, error) {
	if len(data) < NonceSize {
		return nil, fmt.Errorf("ciphertext too short: expected at least %d bytes, got %d", NonceSize, len(data))
	}

	block, err := aes.NewCipher(c.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	// Extract nonce and ciphertext
	nonce := data[:NonceSize]
	ciphertext := data[NonceSize:]

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decryption failed: %w", err)
	}

	return plaintext, nil
}
