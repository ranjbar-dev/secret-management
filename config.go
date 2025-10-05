package main

// Encryption configuration
// WARNING: In production, these should be stored securely (environment variables, key management service, etc.)
// For this example, we're using hardcoded values as requested

const (
	// AES-256 requires a 32-byte key
	EncryptionKey = "Lo4Hj4QR8UvBkSZhVLRIzJO9eZQNZQ==" // 32 bytes

	// AES IV (Initialization Vector) - 16 bytes for AES
	EncryptionIV = "kd50NyxXbXuGORU=" // 16 bytes

	// Database configuration
	DatabasePath = "secrets.db"
)
