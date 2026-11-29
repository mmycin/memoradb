package crypto

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key, err := GenerateRandomBytes(KeySize)
	if err != nil {
		t.Fatalf("GenerateRandomBytes failed: %v", err)
	}

	plaintext := []byte(`{"github.com/go-chi/chi":"https://github.com/go-chi/chi"}`)
	ct, err := Encrypt(key, plaintext, "store")
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	if string(ct[:len(Magic)]) != Magic {
		t.Fatalf("expected magic %q, got %q", Magic, string(ct[:len(Magic)]))
	}

	got, err := Decrypt(key, ct, "store")
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("expected %q, got %q", plaintext, got)
	}
}

func TestDecryptRejectsWrongKeyPurposeAndTampering(t *testing.T) {
	key, _ := GenerateRandomBytes(KeySize)
	wrongKey, _ := GenerateRandomBytes(KeySize)
	plaintext := []byte("secret-value")

	ct, err := Encrypt(key, plaintext, "store")
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	if _, err := Decrypt(wrongKey, ct, "store"); err == nil {
		t.Fatal("expected error with wrong key")
	}
	if _, err := Decrypt(key, ct, "snapshot"); err == nil {
		t.Fatal("expected error with wrong purpose AAD")
	}

	tampered := append([]byte(nil), ct...)
	tampered[len(tampered)-1] ^= 0x01
	if _, err := Decrypt(key, tampered, "store"); err == nil {
		t.Fatal("expected error with tampered ciphertext")
	}
}

func TestEncryptUniqueNonces(t *testing.T) {
	key, _ := GenerateRandomBytes(KeySize)
	plaintext := []byte("same-plaintext")

	ct1, err := Encrypt(key, plaintext, "store")
	if err != nil {
		t.Fatalf("Encrypt 1 failed: %v", err)
	}
	ct2, err := Encrypt(key, plaintext, "store")
	if err != nil {
		t.Fatalf("Encrypt 2 failed: %v", err)
	}
	if bytes.Equal(ct1, ct2) {
		t.Fatal("expected unique ciphertexts due to random nonces")
	}
}

func TestDeriveKeyAndMACAndStoreFileID(t *testing.T) {
	salt, err := GenerateRandomBytes(SaltSize)
	if err != nil {
		t.Fatalf("GenerateRandomBytes failed: %v", err)
	}

	k1, err := DeriveKey("my-secret-pass", salt, MinKDFIterations)
	if err != nil {
		t.Fatalf("DeriveKey failed: %v", err)
	}
	k2, err := DeriveKey("my-secret-pass", salt, MinKDFIterations)
	if err != nil {
		t.Fatalf("DeriveKey failed: %v", err)
	}
	if !bytes.Equal(k1, k2) {
		t.Fatal("expected deterministic key derivation for same password and salt")
	}

	mac := ComputeMAC(k1, "username", "alice")
	if !VerifyMAC(k1, mac, "username", "alice") {
		t.Fatal("expected MAC verification to succeed")
	}
	if VerifyMAC(k1, mac, "username", "bob") {
		t.Fatal("expected MAC verification to fail for different value")
	}

	id1 := StoreFileID(k1, "go-packages")
	id2 := StoreFileID(k1, "go-packages")
	id3 := StoreFileID(k1, "other-store")
	if len(id1) != 32 || id1 != id2 || id1 == id3 {
		t.Fatalf("unexpected StoreFileID behavior: id1=%s id2=%s id3=%s", id1, id2, id3)
	}

	ZeroBytes(k1)
	for _, b := range k1 {
		if b != 0 {
			t.Fatal("expected ZeroBytes to clear slice")
		}
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "data.bin")
	payload := []byte("hello atomic world")

	if err := WriteFileAtomic(path, payload, 0o600); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("expected %q, got %q", payload, got)
	}
}
