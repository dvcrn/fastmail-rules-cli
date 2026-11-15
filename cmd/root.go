package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dvcrn/fastmail-rules-cli/curl"
	"github.com/dvcrn/fastmail-rules-cli/jmap"
	"github.com/spf13/cobra"
)

const legacyProjectAuthFile = ".auth.json"

var defaultAuthFile = computeDefaultAuthFile()

var (
	flagToken       string
	flagCookie      string
	flagCurl        string
	flagCurlFile    string
	flagHeadersJSON string
)

var rootCmd = &cobra.Command{
	Use:   "fastmail-sieve",
	Short: "Manage Fastmail sieve scripts and rules via JMAP",
	Long: `A CLI tool for managing Fastmail sieve scripts and mail rules.

Rules and Sieve usually require browser-session auth, not a normal API token.
A curl command from your browser devtools is often enough; use login, --curl-file, or extract-curl.
The login command writes .auth.json by default, and other commands auto-load it if present.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	cmd, err := rootCmd.ExecuteC()
	if err != nil {
		fmt.Fprintln(os.Stderr, explainCLIError(err, cmd))
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagToken, "token", "", "bearer token (env: FASTMAIL_TOKEN)")
	rootCmd.PersistentFlags().StringVar(&flagCookie, "cookie", "", "cookie header (env: FASTMAIL_COOKIE)")
	rootCmd.PersistentFlags().StringVar(&flagCurl, "curl", "", "extract auth from a curl command (env: FASTMAIL_CURL)")
	rootCmd.PersistentFlags().StringVar(&flagCurlFile, "curl-file", "", "read a curl command from a file (env: FASTMAIL_CURL_FILE)")
	rootCmd.PersistentFlags().StringVar(&flagHeadersJSON, "headers-json", "", "extra headers as JSON (env: FASTMAIL_EXTRA_HEADERS)")

	rootCmd.AddCommand(rulesCmd)
	rootCmd.AddCommand(sieveCmd)
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(extractCurlCmd)
}

type authConfig struct {
	Token        string
	Cookie       string
	ExtraHeaders map[string]string
}

func newClient(cmd *cobra.Command) (*jmap.Client, error) {
	auth, err := resolveAuth()
	if err != nil {
		return nil, err
	}
	return jmap.NewClient(cmd.Context(), auth.Token, auth.Cookie, auth.ExtraHeaders)
}

func resolveAuth() (authConfig, error) {
	var fileAuth curl.Extract
	for _, path := range authSearchPaths() {
		if _, err := os.Stat(path); err == nil {
			loaded, err := loadAuthFile(path)
			if err != nil {
				return authConfig{}, fmt.Errorf("read %s: %w", path, err)
			}
			fileAuth = loaded
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			return authConfig{}, fmt.Errorf("stat %s: %w", path, err)
		}
	}

	overrideHeaders, err := loadStringMapJSON(jmap.FirstNonEmpty(flagHeadersJSON, os.Getenv("FASTMAIL_EXTRA_HEADERS")))
	if err != nil {
		return authConfig{}, fmt.Errorf("parse FASTMAIL_EXTRA_HEADERS: %w", err)
	}

	curlText := strings.TrimSpace(jmap.FirstNonEmpty(flagCurl, os.Getenv("FASTMAIL_CURL")))
	if curlText == "" {
		curlPath := strings.TrimSpace(jmap.FirstNonEmpty(flagCurlFile, os.Getenv("FASTMAIL_CURL_FILE")))
		if curlPath != "" {
			data, err := os.ReadFile(curlPath)
			if err != nil {
				return authConfig{}, fmt.Errorf("read curl file: %w", err)
			}
			curlText = string(data)
		}
	}

	var extracted curl.Extract
	if curlText != "" {
		extracted, err = curl.ParseCommand(curlText)
		if err != nil {
			return authConfig{}, err
		}
	}

	extraHeaders := jmap.MergeStringMaps(fileAuth.Headers, extracted.Headers)
	extraHeaders = jmap.MergeStringMaps(extraHeaders, overrideHeaders)

	token := strings.TrimSpace(jmap.FirstNonEmpty(flagToken, os.Getenv("FASTMAIL_TOKEN"), extracted.Token, fileAuth.Token))
	cookie := strings.TrimSpace(jmap.FirstNonEmpty(flagCookie, os.Getenv("FASTMAIL_COOKIE"), extracted.Cookie, fileAuth.Cookie))
	if token == "" {
		return authConfig{}, fmt.Errorf("FASTMAIL_TOKEN is required (or provide --curl/--curl-file/FASTMAIL_CURL or run login to create %s)", defaultAuthFile)
	}

	return authConfig{
		Token:        token,
		Cookie:       cookie,
		ExtraHeaders: extraHeaders,
	}, nil
}

func loadStringMapJSON(raw string) (map[string]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var out map[string]string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func explainCLIError(err error, cmd *cobra.Command) string {
	msg := "Error: " + err.Error()
	if err == nil {
		return ""
	}
	if strings.Contains(strings.ToLower(err.Error()), "needssudo") {
		return msg + "\n\nHint: Fastmail is rejecting this write as forbidden/needsSudo. This usually means the web session requires a fresh privileged re-auth for sensitive changes. Open Fastmail in your browser, re-auth if prompted, capture a fresh curl from a rules/sieve network request, then run:\n  fastmail-sieve login --file fresh-auth.curl"
	}
	if !isForbiddenError(err) {
		return msg
	}

	path := ""
	if cmd != nil {
		path = cmd.CommandPath()
	}
	if !isMutatingCommand(path) {
		return msg
	}

	return msg + "\n\nHint: Fastmail browser auth for write operations is often short-lived even when reads still work. Refresh it with a fresh curl from the Fastmail web app, then run:\n  fastmail-sieve login --file fresh-auth.curl\n\nThe CLI auto-loads auth from " + defaultAuthFile + " and also supports a local .auth.json override."
}

func computeDefaultAuthFile() string {
	configDir, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(configDir) == "" {
		return legacyProjectAuthFile
	}
	return filepath.Join(configDir, "fastmail-sieve", "auth.json")
}

func authSearchPaths() []string {
	paths := []string{legacyProjectAuthFile}
	if defaultAuthFile != legacyProjectAuthFile {
		paths = append(paths, defaultAuthFile)
	}
	return paths
}

func isForbiddenError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "forbidden")
}

func isMutatingCommand(path string) bool {
	path = strings.ToLower(strings.TrimSpace(path))
	switch path {
	case "fastmail-sieve rules add",
		"fastmail-sieve rules create",
		"fastmail-sieve rules update",
		"fastmail-sieve rules rename",
		"fastmail-sieve rules enable",
		"fastmail-sieve rules disable",
		"fastmail-sieve rules delete",
		"fastmail-sieve sieve update",
		"fastmail-sieve sieve edit":
		return true
	default:
		return false
	}
}
