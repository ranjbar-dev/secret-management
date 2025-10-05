package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
)

// CryptoService handles encryption and decryption
type CryptoService struct {
	key []byte
	iv  []byte
}

// NewCryptoService creates a new crypto service with the configured key and IV
func NewCryptoService() (*CryptoService, error) {
	key := []byte(EncryptionKey)
	iv := []byte(EncryptionIV)

	if len(key) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes for AES-256")
	}

	if len(iv) != 16 {
		return nil, fmt.Errorf("IV must be 16 bytes for AES")
	}

	return &CryptoService{
		key: key,
		iv:  iv,
	}, nil
}

// Encrypt encrypts plaintext using AES-256-CFB
func (cs *CryptoService) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	block, err := aes.NewCipher(cs.key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %v", err)
	}

	plaintextBytes := []byte(plaintext)
	ciphertext := make([]byte, len(plaintextBytes))

	stream := cipher.NewCFBEncrypter(block, cs.iv)
	stream.XORKeyStream(ciphertext, plaintextBytes)

	// Encode to base64 for storage
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts ciphertext using AES-256-CFB
func (cs *CryptoService) Decrypt(ciphertext string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}

	// Decode from base64
	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %v", err)
	}

	block, err := aes.NewCipher(cs.key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %v", err)
	}

	plaintext := make([]byte, len(ciphertextBytes))

	stream := cipher.NewCFBDecrypter(block, cs.iv)
	stream.XORKeyStream(plaintext, ciphertextBytes)

	return string(plaintext), nil
}

// EncryptSecret encrypts all sensitive fields in a secret
func (cs *CryptoService) EncryptSecret(secret *Secret) error {
	var err error

	if secret.Username != "" {
		secret.Username, err = cs.Encrypt(secret.Username)
		if err != nil {
			return fmt.Errorf("failed to encrypt username: %v", err)
		}
	}

	if secret.Password != "" {
		secret.Password, err = cs.Encrypt(secret.Password)
		if err != nil {
			return fmt.Errorf("failed to encrypt password: %v", err)
		}
	}

	if secret.Website != "" {
		secret.Website, err = cs.Encrypt(secret.Website)
		if err != nil {
			return fmt.Errorf("failed to encrypt website: %v", err)
		}
	}

	if secret.TOTPSecret != "" {
		secret.TOTPSecret, err = cs.Encrypt(secret.TOTPSecret)
		if err != nil {
			return fmt.Errorf("failed to encrypt TOTP secret: %v", err)
		}
	}

	if secret.Notes != "" {
		secret.Notes, err = cs.Encrypt(secret.Notes)
		if err != nil {
			return fmt.Errorf("failed to encrypt notes: %v", err)
		}
	}

	return nil
}

// DecryptSecret decrypts all sensitive fields in a secret
func (cs *CryptoService) DecryptSecret(secret *Secret) error {
	var err error

	if secret.Username != "" {
		secret.Username, err = cs.Decrypt(secret.Username)
		if err != nil {
			return fmt.Errorf("failed to decrypt username: %v", err)
		}
	}

	if secret.Password != "" {
		secret.Password, err = cs.Decrypt(secret.Password)
		if err != nil {
			return fmt.Errorf("failed to decrypt password: %v", err)
		}
	}

	if secret.Website != "" {
		secret.Website, err = cs.Decrypt(secret.Website)
		if err != nil {
			return fmt.Errorf("failed to decrypt website: %v", err)
		}
	}

	if secret.TOTPSecret != "" {
		secret.TOTPSecret, err = cs.Decrypt(secret.TOTPSecret)
		if err != nil {
			return fmt.Errorf("failed to decrypt TOTP secret: %v", err)
		}
	}

	if secret.Notes != "" {
		secret.Notes, err = cs.Decrypt(secret.Notes)
		if err != nil {
			return fmt.Errorf("failed to decrypt notes: %v", err)
		}
	}

	return nil
}
