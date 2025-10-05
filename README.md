# Secrets Manager CLI

A secure command-line application for managing your passwords, 2FA secrets, and other sensitive information.

## Features

- 🔐 **Secure Authentication**: Master password protection with bcrypt hashing
- 🔒 **AES-256 Encryption**: All secrets are encrypted before storage
- 💾 **SQLite Database**: Local storage with encrypted data
- 🎯 **Interactive CLI**: Beautiful colorful interface with tables
- 🔑 **2FA Support**: Generate TOTP codes from stored secrets
- 📝 **Multiple Secret Types**: Store passwords, TOTP secrets, notes, and more
- ⌨️ **Tab Autocomplete**: Quick command and secret name completion
- 🎨 **Colorful Output**: Easy-to-read colored terminal output
- ✅ **Unique Name Validation**: Prevents duplicate secret names

## Installation

### Configuration

create `encryption.iv` and `encryption.key` files in the root directory.

```bash
echo "16 byte secret here" > encryption.iv
echo "32 byte secret here" > encryption.key
```

### Quick Build

```bash
go build -o secrets-manager.exe
```

### Build with Icon (Windows)
```bash
build.bat
```

This will embed a custom icon if `icon.ico` exists in the project directory.

## First Run

On first run, you'll be prompted to set up a master password:

```
Welcome! No password is set. Let's create one.

Enter new password: ******
Confirm password: ******

Password set successfully!
```

## Usage

Run the application:

```bash
./secrets-manager.exe
# or on Windows
secrets-manager.exe
```

### Available Commands

#### Secret Management

- **`add`** - Add a new secret (interactive)
  ```
  secrets> add
  ```
  You'll be prompted to enter:
  - Name (unique identifier)
  - Type (password/totp/note)
  - Username (optional)
  - Password (optional)
  - Website (optional)
  - TOTP Secret (optional)
  - Notes (optional)

- **`list`** - List all secrets
  ```
  secrets> list
  ```

- **`get <name>`** - Get details of a specific secret
  ```
  secrets> get github
  ```

- **`delete <name>`** - Delete a secret
  ```
  secrets> delete old-account
  ```

- **`generate-totp <name>`** - Generate a TOTP code from a stored secret
  ```
  secrets> generate-totp google-2fa
  ```

#### System Commands

- **`help`** - Show all available commands
- **`history`** - Show command history
- **`clear`** - Clear the screen
- **`change-password`** - Change your master password
- **`exit`** or **`quit`** - Exit the application

## Example Workflow

```bash
# Start the application
./secrets-manager.exe

# Authenticate
Enter password: ******

# Add a new password
secrets> add
Name: github
Type: password
Username: myusername
Password: mysecurepassword
Website: https://github.com
TOTP Secret: 
Notes: My GitHub account
✓ Secret added successfully!

# List all secrets
secrets> list
Name                 Type            Created
-----------------------------------------------------------------
github               password        2025-10-05 16:45:23
Total: 1 secret(s)

# Get secret details
secrets> get github
=== Secret Details ===
Name:        github
Type:        password
Username:    myusername
Password:    mysecurepassword
Website:     https://github.com
Notes:       My GitHub account
Created:     2025-10-05 16:45:23

# Add a 2FA secret
secrets> add
Name: google-2fa
Type: totp
TOTP Secret: JBSWY3DPEHPK3PXP
✓ Secret added successfully!

# Generate TOTP code
secrets> generate-totp google-2fa
TOTP Code for 'google-2fa': 123456
(Valid for 30 seconds)

# Exit
secrets> exit
Goodbye!
```

## Security Notes

⚠️ **Important Security Considerations:**

1. **Encryption Keys**: The encryption key and IV are stored in `config.go`. In production, these should be:
   - Stored in environment variables
   - Generated uniquely per installation
   - Managed through a secure key management service

2. **Master Password**: 
   - Choose a strong master password (at least 12 characters)
   - Never share your master password
   - Use a unique password not used elsewhere

3. **Database File**: 
   - The `secrets.db` file contains your encrypted secrets
   - Keep backups in a secure location
   - Never commit this file to version control

4. **TOTP Secrets**: 
   - Store the base32-encoded secret key (not the QR code)
   - These are typically provided during 2FA setup

## Configuration

Edit `config.go` to customize:

```go
const (
    EncryptionKey = "your-32-byte-encryption-key!!" // 32 bytes for AES-256
    EncryptionIV  = "your-16-byte-iv!"              // 16 bytes for AES
    DatabasePath  = "secrets.db"                     // Database file path
)
```

## File Structure

```
.
├── main.go          # Main application and CLI logic
├── config.go        # Configuration (encryption keys, database path)
├── database.go      # SQLite database operations
├── crypto.go        # AES encryption/decryption
├── auth.go          # Authentication and password management
├── secrets.db       # SQLite database (created on first run)
└── README.md        # This file
```

## Dependencies

- `github.com/mattn/go-sqlite3` - SQLite driver
- `golang.org/x/crypto/bcrypt` - Password hashing
- `golang.org/x/term` - Secure password input
- `github.com/pquerna/otp` - TOTP generation
- `github.com/fatih/color` - Colorful terminal output
- `github.com/olekukonko/tablewriter` - Beautiful table formatting
- `github.com/c-bata/go-prompt` - Tab autocomplete functionality
- `github.com/akavel/rsrc` - Icon embedding (build-time only)

## License

This is a personal secrets management tool. Use at your own risk.

## Tips

- Use descriptive names for your secrets
- Regularly backup your `secrets.db` file
- Change your master password periodically
- Keep the application and its database in a secure location
- Consider using full disk encryption on your system
