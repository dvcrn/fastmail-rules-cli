package jmap

import (
	"context"
	"errors"
)

func (c *Client) ListRules(ctx context.Context) ([]Rule, error) {
	resp, err := c.DoJMAP(ctx, [][]any{{
		"Rule/get",
		map[string]any{"accountId": c.AccountID, "ids": nil},
		"0",
	}})
	if err != nil {
		return nil, err
	}

	var out RuleGetResponse
	if err := decodeMethod(resp, 0, "Rule/get", &out); err != nil {
		return nil, err
	}
	return out.List, nil
}

func (c *Client) AddRule(ctx context.Context, rule Rule) (string, error) {
	payload, err := rule.CreatePayload()
	if err != nil {
		return "", err
	}
	tempID := "create0"

	resp, err := c.DoJMAP(ctx, [][]any{{
		"Rule/set",
		map[string]any{
			"accountId": c.AccountID,
			"create":    map[string]any{tempID: payload},
		},
		"0",
	}})
	if err != nil {
		return "", err
	}

	var out SetResponse
	if err := decodeMethod(resp, 0, "Rule/set", &out); err != nil {
		return "", err
	}
	if err := firstSetError(out.NotCreated); err != nil {
		return "", err
	}
	created, ok := out.Created[tempID]
	if !ok {
		return "", errors.New("rule was not created")
	}
	id, _ := created["id"].(string)
	return id, nil
}

func (c *Client) UpdateRule(ctx context.Context, id string, patch RulePatch) error {
	payload, err := patch.Payload()
	if err != nil {
		return err
	}
	if len(payload) == 0 {
		return errors.New("rule update payload is empty")
	}

	resp, err := c.DoJMAP(ctx, [][]any{{
		"Rule/set",
		map[string]any{
			"accountId": c.AccountID,
			"update":    map[string]any{id: payload},
		},
		"0",
	}})
	if err != nil {
		return err
	}

	var out SetResponse
	if err := decodeMethod(resp, 0, "Rule/set", &out); err != nil {
		return err
	}
	return firstSetError(out.NotUpdated)
}

func (c *Client) DeleteRule(ctx context.Context, id string) error {
	resp, err := c.DoJMAP(ctx, [][]any{{
		"Rule/set",
		map[string]any{
			"accountId": c.AccountID,
			"destroy":   []string{id},
		},
		"0",
	}})
	if err != nil {
		return err
	}

	var out SetResponse
	if err := decodeMethod(resp, 0, "Rule/set", &out); err != nil {
		return err
	}
	return firstSetError(out.NotDestroyed)
}
