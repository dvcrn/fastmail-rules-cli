package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dvcrn/fastmail-rules-cli/curl"
)

func readInput(path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(path)
}

func readJSON[T any](path string) (T, error) {
	var out T
	data, err := readInput(path)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return out, err
	}
	return out, nil
}

func writeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func loadAuthFile(path string) (curl.Extract, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return curl.Extract{}, err
	}
	var out curl.Extract
	if err := json.Unmarshal(data, &out); err != nil {
		return curl.Extract{}, err
	}
	return out, nil
}

func writeAuthFile(path string, auth curl.Extract) error {
	data, err := json.MarshalIndent(auth, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o600)
}

func editFileInEditor(initial []byte, suffix string) ([]byte, bool, error) {
	f, err := os.CreateTemp("", "fastmail-sieve-*"+suffix)
	if err != nil {
		return nil, false, err
	}
	path := f.Name()
	defer os.Remove(path)
	if _, err := f.Write(initial); err != nil {
		f.Close()
		return nil, false, err
	}
	if err := f.Close(); err != nil {
		return nil, false, err
	}

	editor := strings.TrimSpace(firstNonEmpty(os.Getenv("VISUAL"), os.Getenv("EDITOR")))
	if editor == "" {
		editor = "vi"
	}
	cmd := exec.Command("sh", "-c", editor+" "+curl.ShellQuote(path))
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, false, fmt.Errorf("launch editor: %w", err)
	}

	updated, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	return updated, !bytes.Equal(initial, updated), nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
