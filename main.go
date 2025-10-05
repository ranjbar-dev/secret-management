package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/c-bata/go-prompt"
	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/pquerna/otp/totp"
)

// Command represents a command that can be executed
type Command struct {
	Name        string
	Description string
	Handler     func(args []string) error
}

// CLI represents the interactive command line interface
type CLI struct {
	commands    map[string]Command
	history     []string
	running     bool
	db          *Database
	crypto      *CryptoService
	auth        *AuthService
	secretNames []string // Cache for autocomplete
}

// NewCLI creates a new CLI instance
func NewCLI(db *Database, crypto *CryptoService, auth *AuthService) *CLI {
	cli := &CLI{
		commands:    make(map[string]Command),
		history:     make([]string, 0),
		running:     true,
		db:          db,
		crypto:      crypto,
		auth:        auth,
		secretNames: make([]string, 0),
	}

	// Register built-in commands
	cli.registerBuiltInCommands()

	// Load secret names for autocomplete
	cli.refreshSecretNames()

	return cli
}

// refreshSecretNames updates the cache of secret names for autocomplete
func (c *CLI) refreshSecretNames() {
	names, err := c.db.GetSecretNames()
	if err == nil {
		c.secretNames = names
	}
}

// registerBuiltInCommands registers the default commands
func (c *CLI) registerBuiltInCommands() {

	c.commands["exit"] = Command{
		Name:        "exit",
		Description: "Exit the interactive shell",
		Handler:     c.exitCommand,
	}

	c.commands["clear"] = Command{
		Name:        "clear",
		Description: "Clear the screen",
		Handler:     c.clearCommand,
	}

	c.commands["add"] = Command{
		Name:        "add",
		Description: "Add a new secret (interactive)",
		Handler:     c.addSecretCommand,
	}

	c.commands["get"] = Command{
		Name:        "get",
		Description: "Get a secret by name: get <name>",
		Handler:     c.getSecretCommand,
	}

	c.commands["list"] = Command{
		Name:        "list",
		Description: "List all secrets",
		Handler:     c.listSecretsCommand,
	}

	c.commands["delete"] = Command{
		Name:        "delete",
		Description: "Delete a secret: delete <name>",
		Handler:     c.deleteSecretCommand,
	}

	c.commands["change-password"] = Command{
		Name:        "change-password",
		Description: "Change your master password",
		Handler:     c.changePasswordCommand,
	}

	c.commands["history"] = Command{
		Name:        "history",
		Description: "Show command history",
		Handler:     c.historyCommand,
	}

	c.commands["help"] = Command{
		Name:        "help",
		Description: "Show available commands",
		Handler:     c.helpCommand,
	}
}

// Run starts the interactive CLI loop with autocomplete
func (c *CLI) Run() {
	// Print colorful banner
	cyan := color.New(color.FgCyan, color.Bold)
	green := color.New(color.FgGreen)

	cyan.Println("\n╔════════════════════════════════════════╗")
	cyan.Println("║     🔐 Secrets Manager CLI 🔐         ║")
	cyan.Println("╚════════════════════════════════════════╝")
	green.Println("\nType 'help' for available commands, 'exit' to quit.")
	fmt.Println()

	// Use go-prompt for autocomplete
	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix("secrets> "),
		prompt.OptionTitle("Secrets Manager"),
		prompt.OptionPrefixTextColor(prompt.Green),
		prompt.OptionPreviewSuggestionTextColor(prompt.Blue),
		prompt.OptionSelectedSuggestionBGColor(prompt.LightGray),
		prompt.OptionSuggestionBGColor(prompt.DarkGray),
	)

	p.Run()
}

// executor handles command execution for go-prompt
func (c *CLI) executor(input string) {
	input = strings.TrimSpace(input)

	if input == "" {
		return
	}

	// Add to history
	c.history = append(c.history, input)

	// Parse command and arguments
	parts := strings.Fields(input)
	commandName := parts[0]
	args := parts[1:]

	// Execute command
	if err := c.executeCommand(commandName, args); err != nil {
		red := color.New(color.FgRed, color.Bold)
		red.Printf("❌ Error: %v\n", err)
	}

	// Check if we should exit
	if !c.running {
		os.Exit(0)
	}
}

// completer provides autocomplete suggestions
func (c *CLI) completer(d prompt.Document) []prompt.Suggest {
	// Get the text before cursor
	text := d.TextBeforeCursor()
	parts := strings.Fields(text)

	// If no input yet, suggest commands
	if len(parts) == 0 {
		return c.getCommandSuggestions("")
	}

	// If only one word, suggest commands
	if len(parts) == 1 && !strings.HasSuffix(text, " ") {
		return c.getCommandSuggestions(parts[0])
	}

	// If command is entered, suggest secret names for relevant commands
	if len(parts) >= 1 {
		cmd := parts[0]
		if cmd == "get" || cmd == "delete" || cmd == "generate-totp" {
			searchTerm := ""
			if len(parts) > 1 {
				searchTerm = parts[len(parts)-1]
			}
			return c.getSecretNameSuggestions(searchTerm)
		}
	}

	return []prompt.Suggest{}
}

// getCommandSuggestions returns command suggestions
func (c *CLI) getCommandSuggestions(prefix string) []prompt.Suggest {
	suggestions := []prompt.Suggest{}
	for _, cmd := range c.commands {
		suggestions = append(suggestions, prompt.Suggest{
			Text:        cmd.Name,
			Description: cmd.Description,
		})
	}
	return prompt.FilterHasPrefix(suggestions, prefix, true)
}

// getSecretNameSuggestions returns secret name suggestions
func (c *CLI) getSecretNameSuggestions(prefix string) []prompt.Suggest {
	suggestions := []prompt.Suggest{}
	for _, name := range c.secretNames {
		suggestions = append(suggestions, prompt.Suggest{
			Text:        name,
			Description: "Secret",
		})
	}
	return prompt.FilterHasPrefix(suggestions, prefix, true)
}

// executeCommand executes a command by name with given arguments
func (c *CLI) executeCommand(name string, args []string) error {
	command, exists := c.commands[name]
	if !exists {
		return fmt.Errorf("unknown command: %s. Type 'help' for available commands", name)
	}

	return command.Handler(args)
}

// Command handlers
func (c *CLI) helpCommand(args []string) error {
	cyan := color.New(color.FgCyan, color.Bold)
	yellow := color.New(color.FgYellow)

	cyan.Println("\n📚 Available Commands:")
	fmt.Println()

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Command", "Description"})
	table.SetBorder(true)
	table.SetRowLine(false)
	table.SetHeaderLine(true)
	table.SetCenterSeparator("|")
	table.SetColumnSeparator("|")
	table.SetRowSeparator("-")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	for _, cmd := range c.commands {
		table.Append([]string{cmd.Name, cmd.Description})
	}

	table.Render()

	yellow.Println("\n💡 Tip: Use TAB for autocomplete on commands and secret names!")
	return nil
}

func (c *CLI) exitCommand(args []string) error {
	green := color.New(color.FgGreen, color.Bold)
	green.Println("\n👋 Goodbye! Stay secure!")
	c.running = false
	return nil
}

func (c *CLI) clearCommand(args []string) error {
	// Clear screen by printing many newlines
	for i := 0; i < 50; i++ {
		fmt.Println()
	}
	return nil
}

func (c *CLI) historyCommand(args []string) error {
	fmt.Println("Command history:")
	for i, cmd := range c.history {
		fmt.Printf("  %d: %s\n", i+1, cmd)
	}
	return nil
}

// Secret management command handlers
func (c *CLI) addSecretCommand(args []string) error {
	reader := bufio.NewReader(os.Stdin)
	secret := &Secret{}

	fmt.Println("\n=== Add New Secret ===")

	// Name
	fmt.Print("Name (unique identifier): ")
	name, _ := reader.ReadString('\n')
	secret.Name = strings.TrimSpace(name)

	if secret.Name == "" {
		return fmt.Errorf("name is required")
	}

	// Type
	fmt.Print("Type (password/totp/note): ")
	secretType, _ := reader.ReadString('\n')
	secret.Type = strings.TrimSpace(secretType)

	// Username
	fmt.Print("Username (optional): ")
	username, _ := reader.ReadString('\n')
	secret.Username = strings.TrimSpace(username)

	// Password
	fmt.Print("Password (optional): ")
	password, _ := reader.ReadString('\n')
	secret.Password = strings.TrimSpace(password)

	// Website
	fmt.Print("Website (optional): ")
	website, _ := reader.ReadString('\n')
	secret.Website = strings.TrimSpace(website)

	// TOTP Secret
	fmt.Print("TOTP Secret (optional): ")
	totpSecret, _ := reader.ReadString('\n')
	secret.TOTPSecret = strings.TrimSpace(totpSecret)

	// Notes
	fmt.Print("Notes (optional): ")
	notes, _ := reader.ReadString('\n')
	secret.Notes = strings.TrimSpace(notes)

	// Encrypt the secret
	if err := c.crypto.EncryptSecret(secret); err != nil {
		return fmt.Errorf("failed to encrypt secret: %v", err)
	}

	// Save to database
	if err := c.db.AddSecret(secret); err != nil {
		return fmt.Errorf("failed to save secret: %v", err)
	}

	// Refresh secret names for autocomplete
	c.refreshSecretNames()

	green := color.New(color.FgGreen, color.Bold)
	green.Println("\n✅ Secret added successfully!")
	return nil
}

func (c *CLI) getSecretCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: get <name>")
	}

	name := strings.Join(args, " ")

	secret, err := c.db.GetSecret(name)
	if err != nil {
		return err
	}

	// Decrypt the secret
	if err := c.crypto.DecryptSecret(secret); err != nil {
		return fmt.Errorf("failed to decrypt secret: %v", err)
	}

	cyan := color.New(color.FgCyan, color.Bold)

	cyan.Println("\n🔓 Secret Details")
	fmt.Println()

	// Create table for secret details
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Field", "Value"})
	table.SetBorder(true)
	table.SetRowLine(true)
	table.SetAutoWrapText(false)
	table.SetHeaderLine(true)
	table.SetCenterSeparator("|")
	table.SetColumnSeparator("|")
	table.SetRowSeparator("-")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	table.Append([]string{"Name", secret.Name})
	table.Append([]string{"Type", secret.Type})
	if secret.Username != "" {
		table.Append([]string{"Username", secret.Username})
	}
	if secret.Password != "" {
		table.Append([]string{"Password", secret.Password})
	}
	if secret.Website != "" {
		table.Append([]string{"Website", secret.Website})
	}
	if secret.TOTPSecret != "" {
		table.Append([]string{"TOTP Secret", secret.TOTPSecret})
	}
	if secret.Notes != "" {
		table.Append([]string{"Notes", secret.Notes})
	}
	table.Append([]string{"Created", secret.CreatedAt})
	table.Append([]string{"Updated", secret.UpdatedAt})

	table.Render()

	return nil
}

func (c *CLI) listSecretsCommand(args []string) error {
	secrets, err := c.db.ListSecrets()
	if err != nil {
		return fmt.Errorf("failed to list secrets: %v", err)
	}

	if len(secrets) == 0 {
		yellow := color.New(color.FgYellow)
		yellow.Println("\n📭 No secrets found. Use 'add' to create your first secret!")
		return nil
	}

	cyan := color.New(color.FgCyan, color.Bold)
	green := color.New(color.FgGreen, color.Bold)

	cyan.Println("\n📋 Your Secrets")
	fmt.Println()

	// Create table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"#", "Name", "Type", "Created"})
	table.SetBorder(true)
	table.SetRowLine(false)
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetHeaderLine(true)
	table.SetCenterSeparator("|")
	table.SetColumnSeparator("|")
	table.SetRowSeparator("-")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)

	for i, secret := range secrets {
		table.Append([]string{
			fmt.Sprintf("%d", i+1),
			secret.Name,
			secret.Type,
			secret.CreatedAt,
		})
	}

	table.Render()

	green.Printf("\n✨ Total: %d secret(s)\n", len(secrets))
	return nil
}

func (c *CLI) deleteSecretCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: delete <name>")
	}

	name := strings.Join(args, " ")

	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("Are you sure you want to delete '%s'? (yes/no): ", name)
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm != "yes" && confirm != "y" {
		fmt.Println("Deletion cancelled.")
		return nil
	}

	if err := c.db.DeleteSecret(name); err != nil {
		return err
	}

	// Refresh secret names for autocomplete
	c.refreshSecretNames()

	green := color.New(color.FgGreen, color.Bold)
	green.Println("✅ Secret deleted successfully!")
	return nil
}

func (c *CLI) generateTOTPCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: generate-totp <name>")
	}

	name := strings.Join(args, " ")

	secret, err := c.db.GetSecret(name)
	if err != nil {
		return err
	}

	// Decrypt the secret
	if err := c.crypto.DecryptSecret(secret); err != nil {
		return fmt.Errorf("failed to decrypt secret: %v", err)
	}

	if secret.TOTPSecret == "" {
		return fmt.Errorf("no TOTP secret found for '%s'", name)
	}

	// Generate TOTP code
	code, err := totp.GenerateCode(secret.TOTPSecret, time.Now())
	if err != nil {
		return fmt.Errorf("failed to generate TOTP code: %v", err)
	}

	cyan := color.New(color.FgCyan, color.Bold)
	green := color.New(color.FgGreen, color.Bold)
	yellow := color.New(color.FgYellow)

	cyan.Printf("\n🔑 TOTP Code for '%s'\n\n", name)
	green.Printf("   Code: %s\n\n", code)
	yellow.Println("⏱️  Valid for 30 seconds")

	return nil
}

func (c *CLI) changePasswordCommand(args []string) error {
	return c.auth.ChangePassword()
}

// RegisterCommand allows adding custom commands
func (c *CLI) RegisterCommand(name, description string, handler func(args []string) error) {
	c.commands[name] = Command{
		Name:        name,
		Description: description,
		Handler:     handler,
	}
}

func main() {
	// Initialize database
	db, err := NewDatabase(DatabasePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Initialize crypto service
	crypto, err := NewCryptoService()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize crypto service: %v\n", err)
		os.Exit(1)
	}

	// Initialize auth service
	auth := NewAuthService(db)

	// Authenticate user
	if err := auth.Authenticate(); err != nil {
		fmt.Fprintf(os.Stderr, "Authentication failed: %v\n", err)
		os.Exit(1)
	}

	// Create and run CLI
	cli := NewCLI(db, crypto, auth)
	cli.Run()
}
