package cmd

import (
	"fmt"
	"strings"

	"github.com/dvcrn/fastmail-rules-cli/jmap"
	"github.com/spf13/cobra"
)

var sieveCmd = &cobra.Command{
	Use:   "sieve",
	Short: "Manage sieve scripts",
	Long:  "Get and update Fastmail sieve scripts.",
}

var sieveGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get the current sieve script",
	Long: `Get the current sieve script. By default prints the assembled script.
Use --json to get the raw sieve block JSON, or --part to get a single section.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		jsonOut, _ := cmd.Flags().GetBool("json")
		part, _ := cmd.Flags().GetString("part")

		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		block, err := client.GetSieve(cmd.Context())
		if err != nil {
			return err
		}

		if part != "" {
			field, err := jmap.SieveFieldForPart(part)
			if err != nil {
				return err
			}
			val := jmap.SievePartValue(*block, field)
			fmt.Print(val)
			if !strings.HasSuffix(val, "\n") {
				fmt.Println()
			}
			return nil
		}

		if jsonOut {
			return writeJSON(block)
		}

		assembled := block.Assemble()
		fmt.Print(assembled)
		if !strings.HasSuffix(assembled, "\n") {
			fmt.Println()
		}
		return nil
	},
}

var sieveUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update the sieve script",
	Long: `Update the sieve script. Provide either:
  --json to read a JSON patch object, or
  --part PART to update a single section from raw sieve text.

The full assembled script is validated before saving.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		jsonIn, _ := cmd.Flags().GetBool("json")
		part, _ := cmd.Flags().GetString("part")
		file, _ := cmd.Flags().GetString("file")

		if jsonIn == (part != "") {
			return fmt.Errorf("choose exactly one of --json or --part")
		}

		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		current, err := client.GetSieve(cmd.Context())
		if err != nil {
			return err
		}

		var patch map[string]any
		if jsonIn {
			patch, err = readJSON[map[string]any](file)
			if err != nil {
				return err
			}
		} else {
			field, err := jmap.SieveFieldForPart(part)
			if err != nil {
				return err
			}
			data, err := readInput(file)
			if err != nil {
				return err
			}
			patch = map[string]any{field: string(data)}
		}

		return applySievePatch(cmd, client, current, patch)
	},
}

var sieveEditCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit a sieve part in your editor",
	Long:  "Open a sieve part in $EDITOR (or $VISUAL), validate it, and save it back.",
	RunE: func(cmd *cobra.Command, args []string) error {
		part, _ := cmd.Flags().GetString("part")
		field, err := jmap.SieveFieldForPart(part)
		if err != nil {
			return err
		}

		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		current, err := client.GetSieve(cmd.Context())
		if err != nil {
			return err
		}

		initial := []byte(jmap.SievePartValue(*current, field))
		updated, changed, err := editFileInEditor(initial, ".sieve")
		if err != nil {
			return err
		}
		if !changed {
			fmt.Println("no changes")
			return nil
		}
		return applySievePatch(cmd, client, current, map[string]any{field: string(updated)})
	},
}

func init() {
	sieveGetCmd.Flags().Bool("json", false, "print the raw sieve block JSON")
	sieveGetCmd.Flags().String("part", "", "print a single part: require|start|blocked|middle|rules|end")

	sieveUpdateCmd.Flags().Bool("json", false, "read a JSON patch object instead of raw sieve text")
	sieveUpdateCmd.Flags().String("part", "", "part to update: require|start|blocked|middle|rules|end")
	sieveUpdateCmd.Flags().StringP("file", "f", "-", "path to input file, or - for stdin")

	sieveEditCmd.Flags().String("part", "rules", "part to edit: require|start|blocked|middle|rules|end")

	sieveCmd.AddCommand(sieveGetCmd, sieveUpdateCmd, sieveEditCmd)
}

func applySievePatch(cmd *cobra.Command, client *jmap.Client, current *jmap.SieveBlock, patch map[string]any) error {
	next, cleanPatch, err := jmap.ApplySievePatch(*current, patch)
	if err != nil {
		return err
	}
	if err := client.ValidateSieve(cmd.Context(), next.Assemble()); err != nil {
		return err
	}
	if err := client.UpdateSieve(cmd.Context(), current.ID, cleanPatch); err != nil {
		return err
	}
	fmt.Println("sieve updated")
	return nil
}
