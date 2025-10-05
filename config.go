package main

import _ "embed"

//go:embed encryption.key
var EncryptionKey string

//go:embed encryption.iv
var EncryptionIV string

const (

	// Database configuration
	DatabasePath = "secrets.db"
)
