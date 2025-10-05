package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

// AuthService handles authentication
type AuthService struct {
	db *Database
}

// NewAuthService creates a new authentication service
func NewAuthService(db *Database) *AuthService {
	return &AuthService{db: db}
}

// Authenticate handles the authentication flow
func (as *AuthService) Authenticate() error {
	hasUser, err := as.db.HasUser()
	if err != nil {
		return fmt.Errorf("failed to check user existence: %v", err)
	}

	if !hasUser {
		return as.setupPassword()
	}

	return as.login()
}

// setupPassword prompts the user to set up their password for the first time
func (as *AuthService) setupPassword() error {
	fmt.Println("Welcome! No password is set. Let's create one.")
	fmt.Println()

	password, err := as.promptPassword("Enter new password: ")
	if err != nil {
		return err
	}

	if len(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters long")
	}

	confirmPassword, err := as.promptPassword("Confirm password: ")
	if err != nil {
		return err
	}

	if password != confirmPassword {
		return fmt.Errorf("passwords do not match")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %v", err)
	}

	if err := as.db.CreateUser(string(hash)); err != nil {
		return fmt.Errorf("failed to save password: %v", err)
	}

	fmt.Println("\nPassword set successfully!")
	fmt.Println()
	return nil
}

// login prompts the user to enter their password
func (as *AuthService) login() error {
	fmt.Println("Please authenticate to continue.")

	maxAttempts := 3
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		password, err := as.promptPassword("Enter password: ")
		if err != nil {
			return err
		}

		hash, err := as.db.GetPasswordHash()
		if err != nil {
			return fmt.Errorf("failed to retrieve password: %v", err)
		}

		err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
		if err == nil {
			fmt.Println("\nAuthentication successful!")
			fmt.Println()
			return nil
		}

		if attempt < maxAttempts {
			fmt.Printf("\nIncorrect password. %d attempt(s) remaining.\n", maxAttempts-attempt)
		}
	}

	return fmt.Errorf("authentication failed: maximum attempts exceeded")
}

// promptPassword prompts for a password without echoing it to the terminal
func (as *AuthService) promptPassword(prompt string) (string, error) {
	fmt.Print(prompt)

	// Try to use terminal for password input (works on Unix and Windows)
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		// Fallback to regular input if terminal is not available
		reader := bufio.NewReader(os.Stdin)
		password, err := reader.ReadString('\n')
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(password), nil
	}

	fmt.Println() // Print newline after password input
	return string(bytePassword), nil
}

// ChangePassword allows the user to change their password
func (as *AuthService) ChangePassword() error {
	currentPassword, err := as.promptPassword("Enter current password: ")
	if err != nil {
		return err
	}

	hash, err := as.db.GetPasswordHash()
	if err != nil {
		return fmt.Errorf("failed to retrieve password: %v", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(currentPassword))
	if err != nil {
		return fmt.Errorf("incorrect current password")
	}

	newPassword, err := as.promptPassword("Enter new password: ")
	if err != nil {
		return err
	}

	if len(newPassword) < 6 {
		return fmt.Errorf("password must be at least 6 characters long")
	}

	confirmPassword, err := as.promptPassword("Confirm new password: ")
	if err != nil {
		return err
	}

	if newPassword != confirmPassword {
		return fmt.Errorf("passwords do not match")
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %v", err)
	}

	if err := as.db.UpdatePasswordHash(string(newHash)); err != nil {
		return fmt.Errorf("failed to update password: %v", err)
	}

	fmt.Println("\nPassword changed successfully!")
	return nil
}
