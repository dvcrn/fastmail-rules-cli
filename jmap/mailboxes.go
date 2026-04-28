package jmap

import "context"

func (c *Client) ListMailboxes(ctx context.Context) ([]Mailbox, error) {
	resp, err := c.DoJMAP(ctx, [][]any{{
		"Mailbox/get",
		map[string]any{"accountId": c.AccountID, "ids": nil},
		"0",
	}})
	if err != nil {
		return nil, err
	}

	var out MailboxGetResponse
	if err := decodeMethod(resp, 0, "Mailbox/get", &out); err != nil {
		return nil, err
	}
	return out.List, nil
}
