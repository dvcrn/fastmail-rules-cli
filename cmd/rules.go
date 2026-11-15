package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/dvcrn/fastmail-rules-cli/jmap"
	"github.com/spf13/cobra"
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "Manage mail rules",
	Long:  "List, inspect, create, and edit Fastmail mail rules.",
}

var rulesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List mail rules",
	RunE: func(cmd *cobra.Command, args []string) error {
		jsonOut, _ := cmd.Flags().GetBool("json")

		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		rules, err := client.ListRules(cmd.Context())
		if err != nil {
			return err
		}
		if jsonOut {
			return writeJSON(rules)
		}

		mailboxMap, _ := mailboxNameMap(cmd)
		printRulesTable(rules, mailboxMap)
		return nil
	},
}

var rulesGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Show one mail rule",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("id")
		jsonOut, _ := cmd.Flags().GetBool("json")
		id = strings.TrimSpace(id)
		if id == "" {
			return fmt.Errorf("--id is required")
		}

		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		rules, err := client.ListRules(cmd.Context())
		if err != nil {
			return err
		}
		rule, ok := findRuleByID(rules, id)
		if !ok {
			return fmt.Errorf("rule %s not found", id)
		}
		if jsonOut {
			return writeJSON(rule)
		}

		mailboxMap, _ := mailboxNameMap(cmd)
		printRule(rule, mailboxMap)
		return nil
	},
}

var rulesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a mail rule from flags",
	Long: `Create a rule from common flags instead of raw JSON.

Examples:
  fastmail-sieve rules create --name "Newsletters" --from news@example.com --mark-read
  fastmail-sieve rules create --name "Alerts" --query 'from:alerts@example.com' --move-to Inbox/Alerts --stop`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		rule, err := ruleFromFlags(cmd)
		if err != nil {
			return err
		}
		id, err := client.AddRule(cmd.Context(), rule)
		if err != nil {
			return err
		}
		fmt.Println(id)
		return nil
	},
}

var rulesAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new mail rule from JSON",
	Long:  "Add a new mail rule from a JSON file or stdin.",
	RunE: func(cmd *cobra.Command, args []string) error {
		file, _ := cmd.Flags().GetString("file")

		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		rule, err := readJSON[jmap.Rule](file)
		if err != nil {
			return err
		}
		if err := normalizeRuleMailboxIDs(cmd, &rule); err != nil {
			return err
		}
		id, err := client.AddRule(cmd.Context(), rule)
		if err != nil {
			return err
		}
		fmt.Println(id)
		return nil
	},
}

var rulesUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing mail rule from JSON",
	Long:  "Update a mail rule by ID from a JSON patch file or stdin.",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("id")
		file, _ := cmd.Flags().GetString("file")

		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		patch, err := readJSON[jmap.RulePatch](file)
		if err != nil {
			return err
		}
		if err := normalizeRulePatchMailboxIDs(cmd, &patch); err != nil {
			return err
		}
		if id == "" {
			id = patch.RuleID()
		}
		if id == "" {
			return fmt.Errorf("--id is required (or include an id field in the JSON payload)")
		}
		if err := client.UpdateRule(cmd.Context(), id, patch); err != nil {
			return err
		}
		fmt.Println("rule updated")
		return nil
	},
}

var rulesRenameCmd = &cobra.Command{
	Use:   "rename",
	Short: "Rename a mail rule",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("id")
		name, _ := cmd.Flags().GetString("name")

		id = strings.TrimSpace(id)
		if id == "" {
			return fmt.Errorf("--id is required")
		}
		if name == "" {
			return fmt.Errorf("--name is required")
		}

		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		patch := jmap.RulePatch{Name: jmap.Optional[string]{Set: true, Value: name}}
		if err := client.UpdateRule(cmd.Context(), id, patch); err != nil {
			return err
		}
		fmt.Println("rule renamed")
		return nil
	},
}

var rulesEnableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable a mail rule",
	RunE: func(cmd *cobra.Command, args []string) error {
		return setRuleEnabled(cmd, true)
	},
}

var rulesDisableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable a mail rule",
	RunE: func(cmd *cobra.Command, args []string) error {
		return setRuleEnabled(cmd, false)
	},
}

var rulesDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a mail rule",
	RunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("id")
		id = strings.TrimSpace(id)
		if id == "" {
			return fmt.Errorf("--id is required")
		}
		client, err := newClient(cmd)
		if err != nil {
			return err
		}
		if err := client.DeleteRule(cmd.Context(), id); err != nil {
			return err
		}
		fmt.Println("rule deleted")
		return nil
	},
}

func init() {
	rulesListCmd.Flags().Bool("json", false, "print raw JSON")

	rulesGetCmd.Flags().String("id", "", "rule ID")
	rulesGetCmd.Flags().Bool("json", false, "print raw JSON")
	_ = rulesGetCmd.MarkFlagRequired("id")

	rulesCreateCmd.Flags().String("name", "", "rule name")
	rulesCreateCmd.Flags().String("query", "", "search query string (advanced)")
	rulesCreateCmd.Flags().String("from", "", "match sender")
	rulesCreateCmd.Flags().String("to", "", "match recipient")
	rulesCreateCmd.Flags().String("subject", "", "match subject text")
	rulesCreateCmd.Flags().String("move-to", "", "destination mailbox name or id")
	rulesCreateCmd.Flags().Bool("mark-read", false, "mark matching mail as read")
	rulesCreateCmd.Flags().Bool("stop", false, "stop processing later rules")
	rulesCreateCmd.Flags().Bool("skip-inbox", false, "skip the inbox")
	rulesCreateCmd.Flags().Bool("discard", false, "discard matching mail")
	rulesCreateCmd.Flags().Bool("mark-spam", false, "mark matching mail as spam")
	rulesCreateCmd.Flags().StringSlice("redirect-to", nil, "forward matching mail to these addresses")
	rulesCreateCmd.Flags().Bool("disabled", false, "create the rule disabled")

	rulesAddCmd.Flags().StringP("file", "f", "-", "path to input JSON file, or - for stdin")

	rulesUpdateCmd.Flags().String("id", "", "rule ID to update")
	rulesUpdateCmd.Flags().StringP("file", "f", "-", "path to input JSON file, or - for stdin")

	for _, c := range []*cobra.Command{rulesRenameCmd, rulesEnableCmd, rulesDisableCmd, rulesDeleteCmd} {
		c.Flags().String("id", "", "rule ID")
		_ = c.MarkFlagRequired("id")
	}
	rulesRenameCmd.Flags().String("name", "", "new rule name")
	_ = rulesRenameCmd.MarkFlagRequired("name")

	rulesCmd.AddCommand(
		rulesListCmd,
		rulesGetCmd,
		rulesCreateCmd,
		rulesAddCmd,
		rulesUpdateCmd,
		rulesRenameCmd,
		rulesEnableCmd,
		rulesDisableCmd,
		rulesDeleteCmd,
	)
}

func setRuleEnabled(cmd *cobra.Command, enabled bool) error {
	id, _ := cmd.Flags().GetString("id")
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("--id is required")
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	patch := jmap.RulePatch{IsEnabled: jmap.Optional[bool]{Set: true, Value: enabled}}
	if err := client.UpdateRule(cmd.Context(), id, patch); err != nil {
		return err
	}
	if enabled {
		fmt.Println("rule enabled")
	} else {
		fmt.Println("rule disabled")
	}
	return nil
}

func ruleFromFlags(cmd *cobra.Command) (jmap.Rule, error) {
	name, _ := cmd.Flags().GetString("name")
	query, _ := cmd.Flags().GetString("query")
	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	subject, _ := cmd.Flags().GetString("subject")
	moveTo, _ := cmd.Flags().GetString("move-to")
	markRead, _ := cmd.Flags().GetBool("mark-read")
	stop, _ := cmd.Flags().GetBool("stop")
	skipInbox, _ := cmd.Flags().GetBool("skip-inbox")
	discard, _ := cmd.Flags().GetBool("discard")
	markSpam, _ := cmd.Flags().GetBool("mark-spam")
	redirectTo, _ := cmd.Flags().GetStringSlice("redirect-to")
	disabled, _ := cmd.Flags().GetBool("disabled")

	if query != "" && (from != "" || to != "" || subject != "") {
		return jmap.Rule{}, fmt.Errorf("--query cannot be combined with --from/--to/--subject")
	}
	if query == "" && from == "" && to == "" && subject == "" {
		return jmap.Rule{}, fmt.Errorf("provide at least one matcher: --query, --from, --to, or --subject")
	}

	var search *string
	var filter json.RawMessage
	if query != "" {
		search = &query
	} else {
		searchText, filterJSON, err := buildRuleMatch(from, to, subject)
		if err != nil {
			return jmap.Rule{}, err
		}
		search = &searchText
		filter = filterJSON
	}

	var fileIn *string
	if strings.TrimSpace(moveTo) != "" {
		id, err := resolveMailboxID(cmd, moveTo)
		if err != nil {
			return jmap.Rule{}, err
		}
		fileIn = &id
	}

	var redirectRaw json.RawMessage
	if len(redirectTo) > 0 {
		b, err := json.Marshal(redirectTo)
		if err != nil {
			return jmap.Rule{}, err
		}
		redirectRaw = b
	}

	return jmap.Rule{
		Name:             name,
		Conditions:       nil,
		SkipInbox:        skipInbox,
		Search:           search,
		Combinator:       "all",
		RedirectTo:       redirectRaw,
		Stop:             stop,
		IsEnabled:        !disabled,
		SortOrder:        0,
		MarkRead:         markRead,
		Filter:           filter,
		ShowNotification: false,
		MarkFlagged:      false,
		Discard:          discard,
		FileIn:           fileIn,
		MarkSpam:         markSpam,
	}, nil
}

func buildRuleMatch(from, to, subject string) (string, json.RawMessage, error) {
	var searchParts []string
	var conds []map[string]string
	if from != "" {
		searchParts = append(searchParts, "from:"+from)
		conds = append(conds, map[string]string{"from": from})
	}
	if to != "" {
		searchParts = append(searchParts, "to:"+to)
		conds = append(conds, map[string]string{"to": to})
	}
	if subject != "" {
		searchParts = append(searchParts, fmt.Sprintf("subject:%q", subject))
		conds = append(conds, map[string]string{"subject": subject})
	}
	search := strings.Join(searchParts, " ")
	if len(conds) == 0 {
		return search, nil, nil
	}
	var payload any
	if len(conds) == 1 {
		payload = conds[0]
	} else {
		payload = map[string]any{"operator": "AND", "conditions": conds}
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", nil, err
	}
	return search, b, nil
}

func mailboxNameMap(cmd *cobra.Command) (map[string]string, error) {
	client, err := newClient(cmd)
	if err != nil {
		return nil, err
	}
	mailboxes, err := client.ListMailboxes(cmd.Context())
	if err != nil {
		return nil, err
	}
	return buildMailboxPathMap(mailboxes), nil
}

func buildMailboxPathMap(mailboxes []jmap.Mailbox) map[string]string {
	byID := make(map[string]jmap.Mailbox, len(mailboxes))
	for _, m := range mailboxes {
		byID[m.ID] = m
	}

	out := make(map[string]string, len(mailboxes))
	var pathFor func(id string) string
	pathFor = func(id string) string {
		if path, ok := out[id]; ok {
			return path
		}
		m, ok := byID[id]
		if !ok {
			return ""
		}
		path := m.Name
		if m.ParentID != nil && *m.ParentID != "" {
			parent := pathFor(*m.ParentID)
			if parent != "" {
				path = parent + "/" + m.Name
			}
		}
		out[id] = path
		return path
	}

	for _, m := range mailboxes {
		pathFor(m.ID)
	}
	return out
}

func resolveMailboxID(cmd *cobra.Command, nameOrID string) (string, error) {
	nameOrID = strings.TrimSpace(nameOrID)
	mailboxMap, err := mailboxNameMap(cmd)
	if err != nil {
		return "", err
	}
	return resolveMailboxIDFromMap(mailboxMap, nameOrID)
}

func resolveMailboxIDFromMap(mailboxMap map[string]string, nameOrID string) (string, error) {
	nameOrID = strings.TrimSpace(nameOrID)
	if _, ok := mailboxMap[nameOrID]; ok {
		return nameOrID, nil
	}

	fullPathMatches := make([]string, 0)
	leafMatches := make([]string, 0)
	for id, path := range mailboxMap {
		if strings.EqualFold(path, nameOrID) {
			fullPathMatches = append(fullPathMatches, id)
		}

		leaf := path
		if idx := strings.LastIndex(path, "/"); idx >= 0 {
			leaf = path[idx+1:]
		}
		if strings.EqualFold(leaf, nameOrID) {
			leafMatches = append(leafMatches, id)
		}
	}

	if len(fullPathMatches) == 1 {
		return fullPathMatches[0], nil
	}
	if len(fullPathMatches) > 1 {
		sort.Strings(fullPathMatches)
		return "", fmt.Errorf("mailbox path %q is ambiguous", nameOrID)
	}

	if len(leafMatches) == 1 {
		return leafMatches[0], nil
	}
	if len(leafMatches) > 1 {
		sort.Strings(leafMatches)
		return "", fmt.Errorf("mailbox name %q is ambiguous; use the full mailbox path", nameOrID)
	}

	return "", fmt.Errorf("mailbox %q not found", nameOrID)
}

func normalizeRuleMailboxIDs(cmd *cobra.Command, rule *jmap.Rule) error {
	if rule == nil || rule.FileIn == nil || strings.TrimSpace(*rule.FileIn) == "" {
		return nil
	}
	id, err := resolveMailboxID(cmd, *rule.FileIn)
	if err != nil {
		return err
	}
	rule.FileIn = &id
	return nil
}

func normalizeRulePatchMailboxIDs(cmd *cobra.Command, patch *jmap.RulePatch) error {
	if patch == nil || !patch.FileIn.Set || patch.FileIn.Null || strings.TrimSpace(patch.FileIn.Value) == "" {
		return nil
	}
	id, err := resolveMailboxID(cmd, patch.FileIn.Value)
	if err != nil {
		return err
	}
	patch.FileIn.Value = id
	return nil
}

func findRuleByID(rules []jmap.Rule, id string) (jmap.Rule, bool) {
	for _, rule := range rules {
		if rule.ID == id {
			return rule, true
		}
	}
	return jmap.Rule{}, false
}

func printRulesTable(rules []jmap.Rule, mailboxMap map[string]string) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tON\tNAME\tMATCH\tACTIONS")
	for _, rule := range rules {
		name := strings.TrimSpace(rule.Name)
		if name == "" {
			name = "(unnamed)"
		}
		on := "no"
		if rule.IsEnabled {
			on = "yes"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			rule.ID,
			on,
			truncate(name, 28),
			truncate(summarizeRuleMatch(rule), 44),
			truncate(summarizeRuleActions(rule, mailboxMap), 44),
		)
	}
	_ = w.Flush()
}

func printRule(rule jmap.Rule, mailboxMap map[string]string) {
	fmt.Printf("ID:        %s\n", rule.ID)
	fmt.Printf("Name:      %s\n", defaultRuleName(rule))
	fmt.Printf("Enabled:   %t\n", rule.IsEnabled)
	fmt.Printf("Match:     %s\n", summarizeRuleMatch(rule))
	fmt.Printf("Actions:   %s\n", summarizeRuleActions(rule, mailboxMap))
	if rule.Search != nil {
		fmt.Printf("Search:    %s\n", *rule.Search)
	}
	if raw := compactJSON(rule.Filter); raw != "" && raw != "null" {
		fmt.Printf("Filter:    %s\n", raw)
	}
	if raw := compactJSON(rule.RedirectTo); raw != "" && raw != "null" {
		fmt.Printf("Redirect:  %s\n", raw)
	}
	fmt.Printf("Created:   %s\n", rule.Created)
	fmt.Printf("Updated:   %s\n", rule.Updated)
}

func summarizeRuleMatch(rule jmap.Rule) string {
	if rule.Search != nil && strings.TrimSpace(*rule.Search) != "" {
		return *rule.Search
	}
	if len(rule.Conditions) > 0 {
		parts := make([]string, 0, len(rule.Conditions))
		for _, c := range rule.Conditions {
			parts = append(parts, fmt.Sprintf("%s %s %s", c.LookIn, c.LookHow, c.LookFor))
		}
		return strings.Join(parts, "; ")
	}
	raw := compactJSON(rule.Filter)
	if raw != "" && raw != "null" {
		return raw
	}
	return "(no match)"
}

func summarizeRuleActions(rule jmap.Rule, mailboxMap map[string]string) string {
	parts := make([]string, 0, 8)
	if rule.MarkRead {
		parts = append(parts, "mark-read")
	}
	if rule.SkipInbox {
		parts = append(parts, "skip-inbox")
	}
	if rule.Stop {
		parts = append(parts, "stop")
	}
	if rule.Discard {
		parts = append(parts, "discard")
	}
	if rule.MarkSpam {
		parts = append(parts, "mark-spam")
	}
	if rule.FileIn != nil && *rule.FileIn != "" {
		name := mailboxMap[*rule.FileIn]
		if name == "" {
			name = *rule.FileIn
		}
		parts = append(parts, "move="+name)
	}
	if raw := compactJSON(rule.RedirectTo); raw != "" && raw != "null" {
		parts = append(parts, "redirect="+raw)
	}
	if len(parts) == 0 {
		return "keep"
	}
	return strings.Join(parts, ", ")
}

func compactJSON(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	buf := &bytes.Buffer{}
	if err := json.Compact(buf, raw); err == nil {
		return buf.String()
	}
	return string(raw)
}

func defaultRuleName(rule jmap.Rule) string {
	name := strings.TrimSpace(rule.Name)
	if name == "" {
		return "(unnamed)"
	}
	return name
}

func truncate(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	if max <= 1 {
		return s[:max]
	}
	return s[:max-1] + "…"
}
