package jmap

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func (c *Client) GetSieve(ctx context.Context) (*SieveBlock, error) {
	resp, err := c.DoJMAP(ctx, [][]any{{
		"SieveBlocks/get",
		map[string]any{"accountId": c.AccountID, "ids": []string{"singleton"}},
		"0",
	}})
	if err != nil {
		return nil, err
	}

	var out SieveBlocksGetResponse
	if err := decodeMethod(resp, 0, "SieveBlocks/get", &out); err != nil {
		return nil, err
	}
	if len(out.List) == 0 {
		return nil, errors.New("no sieve block returned")
	}
	return &out.List[0], nil
}

func (c *Client) ValidateSieve(ctx context.Context, script string) error {
	resp, err := c.DoJMAP(ctx, [][]any{{
		"Validate/sieve",
		map[string]any{"sieve": script},
		"0",
	}})
	if err != nil {
		return err
	}

	var out ValidateSieveResponse
	if err := decodeMethod(resp, 0, "Validate/sieve", &out); err != nil {
		return err
	}
	if !out.IsValid {
		msg := strings.TrimSpace(out.ErrorDescription)
		if msg == "" {
			msg = "unknown validation failure"
		}
		return fmt.Errorf("invalid sieve: %s", msg)
	}
	return nil
}

func (c *Client) UpdateSieve(ctx context.Context, id string, patch map[string]any) error {
	if id == "" {
		id = "singleton"
	}
	if len(patch) == 0 {
		return errors.New("sieve update payload is empty")
	}

	resp, err := c.DoJMAP(ctx, [][]any{{
		"SieveBlocks/set",
		map[string]any{
			"accountId": c.AccountID,
			"update":    map[string]any{id: patch},
		},
		"0",
	}})
	if err != nil {
		return err
	}

	var out SetResponse
	if err := decodeMethod(resp, 0, "SieveBlocks/set", &out); err != nil {
		return err
	}
	return firstSetError(out.NotUpdated)
}

// Assemble concatenates all non-empty sieve parts into a single script.
func (b SieveBlock) Assemble() string {
	parts := []string{
		b.SieveRequire,
		b.SieveAtStart,
		b.SieveForBlocked,
		b.SieveAtMiddle,
		b.SieveForRules,
		b.SieveAtEnd,
	}

	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimRight(part, "\n")
		if trimmed == "" {
			continue
		}
		clean = append(clean, trimmed)
	}
	return strings.Join(clean, "\n")
}

// ApplySievePatch applies a partial update map to a SieveBlock, returning
// the updated block and the cleaned patch suitable for the JMAP call.
func ApplySievePatch(current SieveBlock, patch map[string]any) (SieveBlock, map[string]any, error) {
	next := current
	cleanPatch := map[string]any{}

	for key, raw := range patch {
		if key == "id" {
			continue
		}
		if !isValidSieveField(key) {
			return current, nil, fmt.Errorf("unsupported sieve field: %s", key)
		}
		text, ok := raw.(string)
		if !ok {
			return current, nil, fmt.Errorf("%s must be a string", key)
		}
		setSieveField(&next, key, text)
		cleanPatch[key] = text
	}

	return next, cleanPatch, nil
}

func isValidSieveField(key string) bool {
	switch key {
	case "sieveRequire", "sieveAtStart", "sieveForBlocked", "sieveAtMiddle", "sieveForRules", "sieveAtEnd":
		return true
	default:
		return false
	}
}

func setSieveField(b *SieveBlock, key, value string) {
	switch key {
	case "sieveRequire":
		b.SieveRequire = value
	case "sieveAtStart":
		b.SieveAtStart = value
	case "sieveForBlocked":
		b.SieveForBlocked = value
	case "sieveAtMiddle":
		b.SieveAtMiddle = value
	case "sieveForRules":
		b.SieveForRules = value
	case "sieveAtEnd":
		b.SieveAtEnd = value
	}
}

// SieveFieldForPart maps a human-friendly part name to the JSON field name.
func SieveFieldForPart(part string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(part)) {
	case "require", "requirements", "sieve-require":
		return "sieveRequire", nil
	case "start", "at-start", "sieve-at-start":
		return "sieveAtStart", nil
	case "blocked", "for-blocked", "sieve-for-blocked":
		return "sieveForBlocked", nil
	case "middle", "at-middle", "sieve-at-middle":
		return "sieveAtMiddle", nil
	case "rules", "for-rules", "sieve-for-rules":
		return "sieveForRules", nil
	case "end", "at-end", "sieve-at-end":
		return "sieveAtEnd", nil
	default:
		return "", fmt.Errorf("unknown sieve part %q", part)
	}
}

// SievePartValue returns the value of a sieve block field by its JSON name.
func SievePartValue(block SieveBlock, field string) string {
	switch field {
	case "sieveRequire":
		return block.SieveRequire
	case "sieveAtStart":
		return block.SieveAtStart
	case "sieveForBlocked":
		return block.SieveForBlocked
	case "sieveAtMiddle":
		return block.SieveAtMiddle
	case "sieveForRules":
		return block.SieveForRules
	case "sieveAtEnd":
		return block.SieveAtEnd
	default:
		return ""
	}
}
