package cmd

import (
	"fmt"

	"github.com/dvcrn/fastmail-rules-cli/curl"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Extract auth from a curl command and save it to disk",
	Long: `Parse a browser/devtools curl command, extract the auth token, cookie, and headers,
write them to the default auth file, and echo the extracted auth as JSON.

By default this writes to ` + defaultAuthFile + `.
A local .auth.json file still works as an override if present.`,
	Example: `  fastmail-sieve login --file auth.curl
  pbpaste | fastmail-sieve login
  fastmail-sieve login --file auth.curl --output ` + defaultAuthFile + ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		file, _ := cmd.Flags().GetString("file")
		output, _ := cmd.Flags().GetString("output")

		data, err := readInput(file)
		if err != nil {
			return fmt.Errorf("read curl input: %w", err)
		}
		extracted, err := curl.ParseCommand(string(data))
		if err != nil {
			return fmt.Errorf("login: %w", err)
		}
		if extracted.Token == "" {
			return fmt.Errorf("login: curl input did not contain an Authorization bearer token")
		}
		if err := writeAuthFile(output, extracted); err != nil {
			return fmt.Errorf("write auth file: %w", err)
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "wrote %s\n", output)
		return writeJSON(extracted)
	},
}

func init() {
	loginCmd.Flags().StringP("file", "f", "-", "path to curl command file, or - for stdin")
	loginCmd.Flags().StringP("output", "o", defaultAuthFile, "path to auth json file to write")
}
