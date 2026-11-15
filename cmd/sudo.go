package cmd

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"

	"github.com/dvcrn/fastmail-rules-cli/curl"
	"github.com/spf13/cobra"
)

var sudoCmd = &cobra.Command{
	Use:   "sudo",
	Short: "Replay a Fastmail sudo curl and persist the refreshed session",
	Long: `Replay a browser-captured Fastmail /auth/sudo curl request.

This is useful when Fastmail rejects writes with forbidden/needsSudo. The command
replays the sudo request, merges any returned cookies into the active auth file,
and echoes the updated auth JSON.`,
	Example: `  fastmail-sieve sudo --file sudo.curl
  pbpaste | fastmail-sieve sudo`,
	RunE: func(cmd *cobra.Command, args []string) error {
		file, _ := cmd.Flags().GetString("file")
		data, err := readInput(file)
		if err != nil {
			return fmt.Errorf("read sudo curl: %w", err)
		}
		reqSpec, err := curl.ParseRequest(string(data))
		if err != nil {
			return fmt.Errorf("parse sudo curl: %w", err)
		}
		if reqSpec.URL == "" {
			return fmt.Errorf("sudo curl did not include a URL")
		}
		if reqSpec.Method == "" {
			reqSpec.Method = http.MethodPost
		}
		if !strings.Contains(reqSpec.URL, "/auth/sudo") {
			return fmt.Errorf("sudo curl must target /auth/sudo")
		}
		if reqSpec.Token == "" {
			return fmt.Errorf("sudo curl did not include an Authorization bearer token")
		}

		httpReq, err := http.NewRequestWithContext(cmd.Context(), reqSpec.Method, reqSpec.URL, bytes.NewBufferString(reqSpec.Body))
		if err != nil {
			return err
		}
		if reqSpec.Token != "" {
			httpReq.Header.Set("Authorization", "Bearer "+reqSpec.Token)
		}
		if reqSpec.Cookie != "" {
			httpReq.Header.Set("Cookie", reqSpec.Cookie)
		}
		for k, v := range reqSpec.Headers {
			if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
				continue
			}
			httpReq.Header.Set(k, v)
		}
		if httpReq.Header.Get("Accept") == "" {
			httpReq.Header.Set("Accept", "application/json")
		}
		if reqSpec.Body != "" && httpReq.Header.Get("Content-Type") == "" {
			httpReq.Header.Set("Content-Type", "application/json")
		}

		resp, err := http.DefaultClient.Do(httpReq)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("sudo request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
		}

		authPath := activeAuthFilePath()
		auth, err := readOrInitAuthFile(authPath)
		if err != nil {
			return err
		}
		auth.Token = reqSpec.Token
		auth.URL = firstNonEmpty(auth.URL, reqSpec.URL)
		auth.Headers = mergeStringMaps(auth.Headers, reqSpec.Headers)
		auth.Cookie = mergeCookieHeader(firstNonEmpty(auth.Cookie, reqSpec.Cookie), resp.Cookies())
		if auth.Cookie == "" {
			auth.Cookie = reqSpec.Cookie
		}
		if err := writeAuthFile(authPath, auth); err != nil {
			return fmt.Errorf("write auth file: %w", err)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "updated %s\n", authPath)
		return writeJSON(auth)
	},
}

func init() {
	sudoCmd.Flags().StringP("file", "f", "-", "path to sudo curl file, or - for stdin")
	rootCmd.AddCommand(sudoCmd)
}

func readOrInitAuthFile(path string) (curl.Extract, error) {
	auth, err := loadAuthFile(path)
	if err == nil {
		return auth, nil
	}
	if !strings.Contains(strings.ToLower(err.Error()), "no such file") {
		return curl.Extract{}, err
	}
	return curl.Extract{}, nil
}

func activeAuthFilePath() string {
	for _, path := range authSearchPaths() {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return defaultAuthFile
}

func mergeCookieHeader(existing string, cookies []*http.Cookie) string {
	jar := map[string]string{}
	for _, part := range strings.Split(existing, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		jar[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	for _, c := range cookies {
		if c == nil || strings.TrimSpace(c.Name) == "" {
			continue
		}
		jar[c.Name] = c.Value
	}
	keys := make([]string, 0, len(jar))
	for k := range jar {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+jar[k])
	}
	return strings.Join(parts, "; ")
}

func mergeStringMaps(base, override map[string]string) map[string]string {
	if len(base) == 0 && len(override) == 0 {
		return nil
	}
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range override {
		out[k] = v
	}
	return out
}
