package cmd

import (
	"fmt"
	"strings"

	"github.com/dvcrn/fastmail-rules-cli/curl"
	"github.com/spf13/cobra"
)

var extractCurlCmd = &cobra.Command{
	Use:   "extract-curl",
	Short: "Extract auth from a curl command",
	Long: `Extract authentication details from a curl command copied from browser devtools.

Output formats:
  json  Structured JSON with token, cookie, and headers (default)
  env   Shell export statements suitable for eval`,
	Example: `  fastmail-sieve extract-curl --file auth.curl
  fastmail-sieve extract-curl --file auth.curl --format env
  eval "$(fastmail-sieve extract-curl --file auth.curl --format env)"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		file, _ := cmd.Flags().GetString("file")
		format, _ := cmd.Flags().GetString("format")

		data, err := readInput(file)
		if err != nil {
			return fmt.Errorf("read curl input: %w", err)
		}
		extracted, err := curl.ParseCommand(string(data))
		if err != nil {
			return err
		}

		switch strings.ToLower(strings.TrimSpace(format)) {
		case "json":
			return writeJSON(extracted)
		case "env":
			curl.PrintExtractEnv(extracted)
			return nil
		default:
			return fmt.Errorf("--format must be json or env")
		}
	},
}

func init() {
	extractCurlCmd.Flags().StringP("file", "f", "-", "path to curl command file, or - for stdin")
	extractCurlCmd.Flags().String("format", "json", "output format: json or env")
}
