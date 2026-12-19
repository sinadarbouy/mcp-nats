package common

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/sinadarbouy/mcp-nats/internal/logger"
)

const (
	// DefaultWatchTimeout is how long kv_watch and object_watch collect updates
	// before the NATS CLI process is stopped and the captured output is returned.
	DefaultWatchTimeout = 5 * time.Second
	// MaxWatchTimeout is the upper bound for a single watch tool call.
	MaxWatchTimeout = 60 * time.Second
	// natsWaitDelay is how long to wait for pipes to close after the process is killed.
	natsWaitDelay = 2 * time.Second
)

// NATSCreds represents NATS credentials for an account
type NATSCreds struct {
	AccountName string
	Creds       string // base64 encoded credentials
}

// NATSAuthStrategy defines the interface for different authentication strategies
type NATSAuthStrategy interface {
	BuildArgs(baseURL string) []string
	GetAccountName() string
	Cleanup() error
}

// AnonymousAuthStrategy implements anonymous authentication
type AnonymousAuthStrategy struct {
	accountName string
}

func NewAnonymousAuthStrategy() *AnonymousAuthStrategy {
	return &AnonymousAuthStrategy{
		accountName: "anonymous",
	}
}

func (a *AnonymousAuthStrategy) BuildArgs(baseURL string) []string {
	return appendTLSArgs([]string{"-s", baseURL})
}

func (a *AnonymousAuthStrategy) GetAccountName() string {
	return a.accountName
}

func (a *AnonymousAuthStrategy) Cleanup() error {
	return nil // No cleanup needed for anonymous auth
}

// UserPassAuthStrategy implements user/password authentication
type UserPassAuthStrategy struct {
	user        string
	password    string
	accountName string
}

// NewUserPassAuthStrategy creates a new UserPassAuthStrategy instance
func NewUserPassAuthStrategy(user, password string) *UserPassAuthStrategy {
	return &UserPassAuthStrategy{
		user:        user,
		password:    password,
		accountName: fmt.Sprintf("userpass_%s", user),
	}
}

// BuildArgs builds the arguments for the NATS CLI command
func (u *UserPassAuthStrategy) BuildArgs(baseURL string) []string {
	return appendTLSArgs([]string{"-s", baseURL, "--user", u.user, "--password", u.password})
}

// GetAccountName returns the account name for this authentication strategy
func (u *UserPassAuthStrategy) GetAccountName() string {
	return u.accountName
}

// Cleanup cleans up any resources used by this authentication strategy
func (u *UserPassAuthStrategy) Cleanup() error {
	return nil // No cleanup needed for user/pass auth
}

// CredentialsAuthStrategy implements credentials-based authentication
type CredentialsAuthStrategy struct {
	creds       NATSCreds
	credsFile   string
	accountName string
}

// NewCredentialsAuthStrategy creates a new CredentialsAuthStrategy instance
func NewCredentialsAuthStrategy(creds NATSCreds) (*CredentialsAuthStrategy, error) {
	// Create temporary directory for credentials if it doesn't exist
	tmpDir := filepath.Join(os.TempDir(), "nats-creds")
	if err := os.MkdirAll(tmpDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %v", err)
	}

	// Create temporary file for credentials
	credsFile := filepath.Join(tmpDir, fmt.Sprintf("%s.creds", creds.AccountName))

	// Decode and write base64 credentials to file
	credsData, err := base64.StdEncoding.DecodeString(creds.Creds)
	if err != nil {
		return nil, fmt.Errorf("failed to decode credentials: %v", err)
	}

	if err := os.WriteFile(credsFile, credsData, 0600); err != nil {
		return nil, fmt.Errorf("failed to write credentials file: %v", err)
	}

	logger.Debug("Created NATS credentials file",
		"account", creds.AccountName,
		"file", credsFile,
	)

	return &CredentialsAuthStrategy{
		creds:       creds,
		credsFile:   credsFile,
		accountName: creds.AccountName,
	}, nil
}

// BuildArgs builds the arguments for the NATS CLI command
func (c *CredentialsAuthStrategy) BuildArgs(baseURL string) []string {
	return appendTLSArgs([]string{"-s", baseURL, "--creds", c.credsFile})
}

// NKeyAuthStrategy implements NKey file authentication.
type NKeyAuthStrategy struct {
	nkeyFile    string
	accountName string
}

// NewNKeyAuthStrategy creates a new NKeyAuthStrategy instance.
func NewNKeyAuthStrategy(nkeyFile string) *NKeyAuthStrategy {
	return &NKeyAuthStrategy{
		nkeyFile:    nkeyFile,
		accountName: "nkey",
	}
}

func (n *NKeyAuthStrategy) BuildArgs(baseURL string) []string {
	return appendTLSArgs([]string{"-s", baseURL, "--nkey", n.nkeyFile})
}

func (n *NKeyAuthStrategy) GetAccountName() string {
	return n.accountName
}

func (n *NKeyAuthStrategy) Cleanup() error {
	return nil
}

func appendTLSArgs(args []string) []string {
	cert := strings.TrimSpace(os.Getenv("NATS_CERT"))
	key := strings.TrimSpace(os.Getenv("NATS_KEY"))
	if cert != "" && key != "" {
		args = append(args, "--tlscert", cert, "--tlskey", key)
	}
	if ca := strings.TrimSpace(os.Getenv("NATS_CA")); ca != "" {
		args = append(args, "--tlsca", ca)
	}
	if tlsFirstEnabled() {
		args = append(args, "--tlsfirst")
	}
	return args
}

func tlsFirstEnabled() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv("NATS_TLS_FIRST")))
	return v == "1" || v == "true" || v == "yes"
}

// GetAccountName returns the account name for this authentication strategy
func (c *CredentialsAuthStrategy) GetAccountName() string {
	return c.accountName
}

// Cleanup cleans up any resources used by this authentication strategy
func (c *CredentialsAuthStrategy) Cleanup() error {
	if c.credsFile != "" {
		logger.Debug("Cleaning up NATS credentials file",
			"account", c.accountName,
			"file", c.credsFile,
		)
		return os.Remove(c.credsFile)
	}
	return nil
}

// NATSExecutor provides common NATS command execution functionality
type NATSExecutor struct {
	URL      string
	Strategy NATSAuthStrategy
}

// NewNATSExecutor creates a new NATSExecutor instance with credentials
func NewNATSExecutor(url string, creds NATSCreds) (*NATSExecutor, error) {
	strategy, err := NewCredentialsAuthStrategy(creds)
	if err != nil {
		return nil, err
	}

	return &NATSExecutor{
		URL:      url,
		Strategy: strategy,
	}, nil
}

// NewAnonymousNATSExecutor creates a new NATSExecutor instance for anonymous connections
func NewAnonymousNATSExecutor(url string) *NATSExecutor {
	return &NATSExecutor{
		URL:      url,
		Strategy: NewAnonymousAuthStrategy(),
	}
}

// NewUserPassNATSExecutor creates a new NATSExecutor instance with user/password authentication
func NewUserPassNATSExecutor(url, user, password string) *NATSExecutor {
	return &NATSExecutor{
		URL:      url,
		Strategy: NewUserPassAuthStrategy(user, password),
	}
}

// ParseWatchTimeout parses an optional watch duration. Empty input uses
// DefaultWatchTimeout. Values must be positive and no greater than MaxWatchTimeout.
func ParseWatchTimeout(raw string) (time.Duration, error) {
	if strings.TrimSpace(raw) == "" {
		return DefaultWatchTimeout, nil
	}

	timeout, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid watch timeout %q: %w", raw, err)
	}
	if timeout <= 0 {
		return 0, fmt.Errorf("watch timeout must be positive")
	}
	if timeout > MaxWatchTimeout {
		return 0, fmt.Errorf("watch timeout %s exceeds maximum %s", timeout, MaxWatchTimeout)
	}
	return timeout, nil
}

// ExecuteCommand executes a NATS CLI command with the configured authentication
func (e *NATSExecutor) ExecuteCommand(args ...string) (string, error) {
	return e.ExecuteCommandWithStdin("", args...)
}

// ExecuteCommandWithStdin executes a NATS CLI command and supplies stdin for this call only.
func (e *NATSExecutor) ExecuteCommandWithStdin(stdin string, args ...string) (string, error) {
	output, err := e.runNATS(context.Background(), stdin, args...)
	if err != nil {
		return "", err
	}
	return output, nil
}

// ExecuteWatch runs a long-lived NATS CLI watch command until timeout or ctx is
// cancelled, then returns the output collected so far. A timeout is treated as a
// successful snapshot rather than a command failure.
func (e *NATSExecutor) ExecuteWatch(ctx context.Context, timeout time.Duration, args ...string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		return "", fmt.Errorf("watch timeout must be positive")
	}
	if timeout > MaxWatchTimeout {
		return "", fmt.Errorf("watch timeout %s exceeds maximum %s", timeout, MaxWatchTimeout)
	}

	watchCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	output, err := e.runNATS(watchCtx, "", args...)
	if err == nil {
		return output, nil
	}
	if ctx.Err() != nil {
		return "", fmt.Errorf("watch cancelled: %w", ctx.Err())
	}
	if errors.Is(watchCtx.Err(), context.DeadlineExceeded) {
		if strings.TrimSpace(output) == "" {
			return fmt.Sprintf("No updates observed within %s", timeout), nil
		}
		return output, nil
	}
	return output, err
}

// ExecuteTimeout runs a NATS CLI command until it exits or timeout is reached.
// Unlike ExecuteWatch, a deadline is returned as an error.
func (e *NATSExecutor) ExecuteTimeout(ctx context.Context, timeout time.Duration, args ...string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		return "", fmt.Errorf("timeout must be positive")
	}
	if timeout > MaxWatchTimeout {
		return "", fmt.Errorf("timeout %s exceeds maximum %s", timeout, MaxWatchTimeout)
	}

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	output, err := e.runNATS(runCtx, "", args...)
	if err == nil {
		return output, nil
	}
	if ctx.Err() != nil {
		return "", fmt.Errorf("command cancelled: %w", ctx.Err())
	}
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return output, fmt.Errorf("command timed out after %s", timeout)
	}
	return output, err
}

func (e *NATSExecutor) runNATS(ctx context.Context, stdin string, args ...string) (string, error) {
	baseArgs := e.Strategy.BuildArgs(e.URL)
	args = append(baseArgs, args...)
	command := redactNATSArgs(args)

	logger.Debug("Executing NATS command",
		"account", e.Strategy.GetAccountName(),
		"command", command,
	)

	cmd := exec.CommandContext(ctx, "nats", args...)
	configureNATSCommand(cmd)

	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return string(output), fmt.Errorf("NATS command failed: %v, output: %s", err, string(output))
		}
		if successfulReplyCompletion(args, string(output)) {
			return string(output), nil
		}
		logger.Error("NATS command failed",
			"error", err,
			"output", string(output),
			"account", e.Strategy.GetAccountName(),
			"command", command,
		)
		return string(output), fmt.Errorf("NATS command failed: %v, output: %s", err, string(output))
	}

	return string(output), nil
}

func successfulReplyCompletion(args []string, output string) bool {
	if !isNATSReplyCommand(args) {
		return false
	}
	return ReplyCompleted(output)
}

func isNATSReplyCommand(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == "reply" {
			return true
		}
	}
	return false
}

// ReplyCompleted reports whether nats reply output shows that a request was answered.
func ReplyCompleted(output string) bool {
	return strings.Contains(output, "Received on subject")
}

func redactNATSArgs(args []string) string {
	redacted := append([]string(nil), args...)
	for i := 0; i < len(redacted)-1; i++ {
		if redacted[i] == "--password" {
			redacted[i+1] = "***"
		}
	}
	for i, arg := range redacted {
		if arg != "request" && arg != "reply" {
			continue
		}
		for j := i + 1; j < len(redacted); j++ {
			if redacted[j] == "--" && j+2 < len(redacted) {
				redacted[j+2] = "***"
				break
			}
		}
		break
	}
	return strings.Join(redacted, " ")
}

// Cleanup removes the temporary credentials file
func (e *NATSExecutor) Cleanup() error {
	return e.Strategy.Cleanup()
}

// GetAccountName returns the account name for this executor
func (e *NATSExecutor) GetAccountName() string {
	return e.Strategy.GetAccountName()
}

// GetCredsFromEnv gets all NATS credentials from environment variables
// Environment variables should be in the format NATS_<ACCOUNT>_CRED
func GetCredsFromEnv() (map[string]NATSCreds, error) {
	creds := make(map[string]NATSCreds)

	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]

		if strings.HasPrefix(key, "NATS_") && strings.HasSuffix(key, "_CREDS") {
			accountName := strings.TrimSuffix(strings.TrimPrefix(key, "NATS_"), "_CREDS")

			credValue := parts[1]

			logger.Debug("Found NATS credentials in environment",
				"account", accountName,
			)

			creds[accountName] = NATSCreds{
				AccountName: accountName,
				Creds:       credValue,
			}
		}
	}

	return creds, nil
}

// GetUserPassFromEnv gets NATS user/password from environment variables
func GetUserPassFromEnv() (string, string) {
	user := os.Getenv("NATS_USER")
	password := os.Getenv("NATS_PASSWORD")
	return user, password
}

// GetNKeyFromEnv returns the NKey file path from NATS_NKEY.
func GetNKeyFromEnv() string {
	return strings.TrimSpace(os.Getenv("NATS_NKEY"))
}

// GetAuthStrategy determines the current authentication strategy
func GetAuthStrategy() string {
	// Check for no-authentication flag
	if os.Getenv("NATS_NO_AUTHENTICATION") == "true" {
		return "anonymous"
	}

	// Check for user/password authentication
	user, password := GetUserPassFromEnv()
	if user != "" && password != "" {
		return "userpass"
	}

	if GetNKeyFromEnv() != "" {
		return "nkey"
	}

	// Default to credentials-based authentication
	return "credentials"
}

// IsAccountNameRequired determines if account_name is required based on auth strategy
func IsAccountNameRequired() bool {
	strategy := GetAuthStrategy()
	// Only credentials-based authentication requires account_name
	return strategy == "credentials"
}

// DetermineAccountName determines the account name to use based on authentication strategy and request parameters
func DetermineAccountName(requestArgs map[string]interface{}) (string, error) {
	if IsAccountNameRequired() {
		// For credentials-based auth, account_name is required from request
		accountNameVal, ok := requestArgs["account_name"].(string)
		if !ok {
			return "", fmt.Errorf("missing account_name")
		}
		return accountNameVal, nil
	} else {
		// For non-credentials auth, use strategy's account name
		strategy := GetAuthStrategy()
		switch strategy {
		case "anonymous":
			return "anonymous", nil
		case "userpass":
			user, _ := GetUserPassFromEnv()
			return fmt.Sprintf("userpass_%s", user), nil
		case "nkey":
			return "nkey", nil
		default:
			return "default", nil
		}
	}
}
