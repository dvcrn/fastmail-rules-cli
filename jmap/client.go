package jmap

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	Token        string
	Cookie       string
	ExtraHeaders map[string]string
	APIURL       string
	AccountID    string
	HTTP         *http.Client
}

func NewClient(ctx context.Context, token, cookie string, extraHeaders map[string]string) (*Client, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, SessionURL, nil)
	if err != nil {
		return nil, err
	}
	applyCommonHeaders(req, token, cookie, extraHeaders, false)

	httpClient := http.DefaultClient
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get session: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var session SessionResponse
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, err
	}

	accountID := FirstNonEmpty(
		session.PrimaryAccounts["https://www.fastmail.com/dev/rules"],
		session.PrimaryAccounts["urn:ietf:params:jmap:mail"],
		firstMapValue(session.PrimaryAccounts),
	)
	if accountID == "" {
		return nil, errors.New("no primary account found in JMAP session")
	}
	if session.APIURL == "" {
		return nil, errors.New("missing apiUrl in JMAP session")
	}

	return &Client{
		Token:        token,
		Cookie:       cookie,
		ExtraHeaders: CloneStringMap(extraHeaders),
		APIURL:       session.APIURL,
		AccountID:    accountID,
		HTTP:         httpClient,
	}, nil
}

func (c *Client) DoJMAP(ctx context.Context, methodCalls [][]any) (*Response, error) {
	body, err := json.Marshal(Request{
		Using:       Namespaces,
		MethodCalls: methodCalls,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.APIURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	applyCommonHeaders(req, c.Token, c.Cookie, c.ExtraHeaders, true)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("JMAP request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var out Response
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}
