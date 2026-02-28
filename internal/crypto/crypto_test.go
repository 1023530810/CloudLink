package crypto

import (
	"bytes"
	"os"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	os.Setenv("API_TOKEN", "test-token-12345")
	defer os.Unsetenv("API_TOKEN")

	cipher, err := New()
	if err != nil {
		t.Fatalf("Failed to create cipher: %v", err)
	}

	plaintext := []byte("Hello, CloudLink! This is a secret message.")

	ciphertext, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	if len(ciphertext) <= NonceSize {
		t.Fatalf("Ciphertext too short: expected > %d bytes, got %d", NonceSize, len(ciphertext))
	}

	decrypted, err := cipher.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decryption failed: %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Fatalf("Decrypted text does not match original.\nExpected: %s\nGot: %s", plaintext, decrypted)
	}
}

func TestEncryptRandomNonce(t *testing.T) {
	os.Setenv("API_TOKEN", "test-token-12345")
	defer os.Unsetenv("API_TOKEN")

	cipher, err := New()
	if err != nil {
		t.Fatalf("Failed to create cipher: %v", err)
	}

	plaintext := []byte("Same plaintext")

	ciphertext1, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("First encryption failed: %v", err)
	}

	ciphertext2, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Second encryption failed: %v", err)
	}

	if string(ciphertext1) == string(ciphertext2) {
		t.Fatal("Same plaintext produced identical ciphertexts - nonce is not random")
	}

	decrypted1, err := cipher.Decrypt(ciphertext1)
	if err != nil {
		t.Fatalf("Decryption of first ciphertext failed: %v", err)
	}

	decrypted2, err := cipher.Decrypt(ciphertext2)
	if err != nil {
		t.Fatalf("Decryption of second ciphertext failed: %v", err)
	}

	if string(decrypted1) != string(plaintext) || string(decrypted2) != string(plaintext) {
		t.Fatal("Decrypted texts do not match original plaintext")
	}
}

func TestDecryptInvalidData(t *testing.T) {
	os.Setenv("API_TOKEN", "test-token-12345")
	defer os.Unsetenv("API_TOKEN")

	cipher, err := New()
	if err != nil {
		t.Fatalf("Failed to create cipher: %v", err)
	}

	// Too short data
	_, err = cipher.Decrypt([]byte("short"))
	if err == nil {
		t.Fatal("Expected error when decrypting short data, but got none")
	}

	// Corrupted ciphertext
	validCiphertext, err := cipher.Encrypt([]byte("test"))
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	if len(validCiphertext) > NonceSize+1 {
		corrupted := make([]byte, len(validCiphertext))
		copy(corrupted, validCiphertext)
		corrupted[len(corrupted)-1] ^= 0xFF
		_, err = cipher.Decrypt(corrupted)
		if err == nil {
			t.Fatal("Expected error when decrypting corrupted data, but got none")
		}
	}

	// Empty data
	_, err = cipher.Decrypt([]byte{})
	if err == nil {
		t.Fatal("Expected error when decrypting empty data")
	}
}

func TestMissingAPIToken(t *testing.T) {
	os.Unsetenv("API_TOKEN")

	_, err := New()
	if err == nil {
		t.Fatal("Expected error when API_TOKEN is not set, but got none")
	}
}

func TestEmptyPlaintext(t *testing.T) {
	os.Setenv("API_TOKEN", "test-token-12345")
	defer os.Unsetenv("API_TOKEN")

	cipher, err := New()
	if err != nil {
		t.Fatalf("Failed to create cipher: %v", err)
	}

	plaintext := []byte("")
	ciphertext, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption of empty plaintext failed: %v", err)
	}

	decrypted, err := cipher.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decryption failed: %v", err)
	}

	if len(decrypted) != 0 {
		t.Fatalf("Expected empty plaintext, got %d bytes", len(decrypted))
	}
}

func TestKeyDerivationConsistency(t *testing.T) {
	os.Setenv("API_TOKEN", "test-token-consistency")
	defer os.Unsetenv("API_TOKEN")

	cipher1, err := New()
	if err != nil {
		t.Fatalf("Failed to create first cipher: %v", err)
	}

	cipher2, err := New()
	if err != nil {
		t.Fatalf("Failed to create second cipher: %v", err)
	}

	// Same token should derive same key
	if !bytes.Equal(cipher1.key, cipher2.key) {
		t.Fatal("Same API token produced different keys")
	}

	// Encrypt with cipher1, decrypt with cipher2
	plaintext := []byte("cross-cipher test data")
	ciphertext, err := cipher1.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	decrypted, err := cipher2.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Cross-cipher decryption failed: %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Fatalf("Cross-cipher decrypted text mismatch.\nExpected: %s\nGot: %s", plaintext, decrypted)
	}
}

func TestDifferentTokensDifferentKeys(t *testing.T) {
	os.Setenv("API_TOKEN", "token-aaa")
	c1, err := New()
	if err != nil {
		t.Fatalf("Failed to create cipher1: %v", err)
	}

	os.Setenv("API_TOKEN", "token-bbb")
	defer os.Unsetenv("API_TOKEN")
	c2, err := New()
	if err != nil {
		t.Fatalf("Failed to create cipher2: %v", err)
	}

	if bytes.Equal(c1.key, c2.key) {
		t.Fatal("Different tokens produced same key")
	}

	// Encrypt with c1, should fail to decrypt with c2
	ct, err := c1.Encrypt([]byte("secret"))
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	_, err = c2.Decrypt(ct)
	if err == nil {
		t.Fatal("Expected decryption to fail with different key")
	}
}

func TestLargePlaintext(t *testing.T) {
	os.Setenv("API_TOKEN", "test-token-large")
	defer os.Unsetenv("API_TOKEN")

	cipher, err := New()
	if err != nil {
		t.Fatalf("Failed to create cipher: %v", err)
	}

	// 1MB plaintext
	plaintext := make([]byte, 1024*1024)
	for i := range plaintext {
		plaintext[i] = byte(i % 256)
	}

	ciphertext, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption of large plaintext failed: %v", err)
	}

	decrypted, err := cipher.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decryption of large plaintext failed: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Fatal("Large plaintext round-trip failed")
	}
}
